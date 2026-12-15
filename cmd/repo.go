package cmd

import (
	"bufio"
	"context"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path"
	"strings"

	"github.com/google/uuid"
	"github.com/spf13/cobra"

	"github.com/cloud-ru/evolution-devservices-cli/internal/config"
	"github.com/cloud-ru/evolution-devservices-cli/internal/repoapi"
)

// newRepoCmd creates the parent `eds repo` command and all its subcommands.
func newRepoCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "repo",
		Short: "Manage git repositories",
	}
	cmd.AddCommand(newRepoListCmd())
	cmd.AddCommand(newRepoCreateCmd())
	cmd.AddCommand(newRepoShowCmd())
	cmd.AddCommand(newRepoDeleteCmd())
	cmd.AddCommand(newRepoCloneCmd())
	cmd.AddCommand(newRepoRemoteAddCmd())
	return cmd
}

func newRepoListCmd() *cobra.Command {
	var (
		search string
		sort   string
		limit  int
		offset int
	)

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List git repositories in the configured project",
		Example: `  eds repo list
  eds repo list --search demo
  eds repo list --sort updated_at_desc --limit 50
  eds repo list --json | jq '.repositories[].name'`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx, err := resolveContext(cmd)
			if err != nil {
				return err
			}

			opts := repoapi.ListOptions{
				Search: search,
				Sort:   repoapi.SortOrder(sort),
				Limit:  limit,
				Offset: offset,
			}
			// If the user did not provide --search, omit the parameter
			// entirely. Sending a single space is interpreted by the
			// server as a literal match and yields an empty list.
			if opts.Limit <= 0 {
				opts.Limit = 50
			}

			resp, err := ctx.API.ListRepositories(cmd.Context(), opts)
			if err != nil {
				return fmt.Errorf("api list repositories: %w", err)
			}

			return ctx.Printer.Print(resp)
		},
	}

	cmd.Flags().StringVar(&search, "search", "", "search term (default: all)")
	cmd.Flags().StringVar(&sort, "sort", "updated_at_desc",
		"sort order: name_asc, name_desc, updated_at_asc, updated_at_desc")
	cmd.Flags().IntVar(&limit, "limit", 50, "page size")
	cmd.Flags().IntVar(&offset, "offset", 0, "offset")
	return cmd
}

func newRepoCreateCmd() *cobra.Command {
	var (
		description string
		visibility  string
	)

	cmd := &cobra.Command{
		Use:   "create <name>",
		Short: "Create a new git repository",
		Args:  cobra.ExactArgs(1),
		Example: `  eds repo create demo-service --description "my new repo"
  eds repo create demo-service --visibility private`,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, err := resolveContext(cmd)
			if err != nil {
				return err
			}

			req := repoapi.CreateRepositoryRequest{
				Name:            args[0],
				Description:     description,
				Type:            string(repoapi.TypeGit),
				VisibilityLevel: visibility,
			}

			r, err := ctx.API.CreateRepository(cmd.Context(), req)
			if err != nil {
				return fmt.Errorf("api create repository: %w", err)
			}

			return ctx.Printer.Print(r)
		},
	}

	cmd.Flags().StringVar(&description, "description", "", "repository description")
	cmd.Flags().StringVar(&visibility, "visibility", "private",
		"visibility: private or shadow")
	return cmd
}

func newRepoShowCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "show <repository-id>",
		Short: "Show repository details",
		Args:  cobra.ExactArgs(1),
		Example: `  eds repo show 3232b2d0-1063-41e6-b2fa-13df767f4a0a
  eds repo show my-repo --json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, err := resolveContext(cmd)
			if err != nil {
				return err
			}

			id, err := resolveRepoID(cmd.Context(), ctx, args[0])
			if err != nil {
				return err
			}

			info, err := ctx.API.GetRepository(cmd.Context(), id)
			if err != nil {
				return fmt.Errorf("api get repository: %w", err)
			}

			return ctx.Printer.Print(info)
		},
	}
	return cmd
}

func newRepoDeleteCmd() *cobra.Command {
	var force bool

	cmd := &cobra.Command{
		Use:   "delete <repository-id>",
		Short: "Delete a repository (irreversible)",
		Args:  cobra.ExactArgs(1),
		Example: `  eds repo delete my-old-repo --force
  eds repo delete my-old-repo        # prompts for confirmation`,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, err := resolveContext(cmd)
			if err != nil {
				return err
			}

			id, err := resolveRepoID(cmd.Context(), ctx, args[0])
			if err != nil {
				return err
			}

			if !force {
				fmt.Fprintf(cmd.ErrOrStderr(),
					"Are you sure you want to delete repository %q? Type its name to confirm: ", args[0])
				reader := bufio.NewReader(os.Stdin)
				confirm, _ := reader.ReadString('\n')
				if strings.TrimSpace(confirm) != args[0] {
					return fmt.Errorf("confirmation failed; aborting")
				}
			}

			if err := ctx.API.DeleteRepository(cmd.Context(), id); err != nil {
				return fmt.Errorf("api delete repository: %w", err)
			}

			return ctx.Printer.Print("repository has been deleted")
		},
	}

	cmd.Flags().BoolVar(&force, "force", false, "skip confirmation prompt")
	return cmd
}

func newRepoCloneCmd() *cobra.Command {
	var (
		target string
		ssh    bool
	)

	cmd := &cobra.Command{
		Use:   "clone <repository-id-or-name> [directory]",
		Short: "Clone a repository using the local git CLI",
		Long: `clone looks up the repository via the API and then runs
"git clone" against the smart-HTTP (or SSH) URL it returns.

This command does not upload files - use git add/commit/push after
the clone, as you would with any other git server.`,
		Args: cobra.RangeArgs(1, 2),
		Example: `  eds repo clone my-repo
  eds repo clone my-repo ./work/my-repo
  eds repo clone my-repo --ssh`,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, err := resolveContext(cmd)
			if err != nil {
				return err
			}

			// Try to resolve the argument as either an id or a name.
			id, err := resolveRepoID(cmd.Context(), ctx, args[0])
			if err != nil {
				return err
			}

			info, err := ctx.API.GetRepository(cmd.Context(), id)
			if err != nil {
				return fmt.Errorf("api get repository: %w", err)
			}

			useSSH := ssh && info.Clone.SSH != ""
			cloneURL := info.Clone.HTTPS
			if useSSH {
				cloneURL = info.Clone.SSH
			}
			if cloneURL == "" {
				return fmt.Errorf("repository has no clone url")
			}

			// Key mode: embed the static key in the URL so clone/push work
			// without a credential helper or ~/.netrc (agents/CI have neither).
			// Token mode: the access token expires, so git must ask eds for a
			// fresh one via a local credential helper instead.
			tokenMode := !useSSH && ctx.Cfg.AuthType == config.AuthTypeToken
			if !useSSH && !tokenMode {
				cloneURL = withBasicAuth(cloneURL, ctx.Cfg.APIKey)
			}

			dst := target
			if dst == "" && len(args) == 2 {
				dst = args[1]
			}

			var gitArgs []string
			if tokenMode {
				helper, err := gitCredentialHelper()
				if err != nil {
					return err
				}
				gitArgs = append(gitArgs, "-c", "credential.helper="+helper)
			}
			gitArgs = append(gitArgs, "clone", cloneURL)
			if dst != "" {
				gitArgs = append(gitArgs, dst)
			}

			c := exec.CommandContext(cmd.Context(), "git", gitArgs...)
			c.Stdout = cmd.OutOrStdout()
			c.Stderr = cmd.ErrOrStderr()
			c.Stdin = os.Stdin
			if err := c.Run(); err != nil {
				return err
			}
			if tokenMode {
				// Persist the helper so later `git push` calls refresh too.
				dir := dst
				if dir == "" {
					if u, err := url.Parse(cloneURL); err == nil {
						dir = strings.TrimSuffix(path.Base(u.Path), ".git")
					}
				}
				return configureGitCredentialHelper(cmd, dir)
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&target, "target", "", "target directory (defaults to repo name)")
	cmd.Flags().BoolVar(&ssh, "ssh", false, "clone via SSH instead of HTTPS")
	return cmd
}

func newRepoRemoteAddCmd() *cobra.Command {
	var (
		remoteName string
		ssh        bool
	)

	cmd := &cobra.Command{
		Use:   "remote-add <repository-id-or-name>",
		Short: "Wire an existing local git checkout to a Repo-product remote",
		Long: `remote-add looks up the repository via the API and runs
"git remote add" in the current directory against its smart-HTTP (or SSH)
URL. In key mode the API key is embedded as HTTP Basic Auth credentials;
in token mode a local git credential helper asks eds for a fresh token.
Same authentication "eds repo clone" sets up, just for a local checkout that
already exists (e.g. code was scaffolded locally, then "eds repo create"
made the remote). If you don't have a local checkout yet, use
"eds repo clone" instead.`,
		Args: cobra.ExactArgs(1),
		Example: `  eds repo remote-add my-repo
  eds repo remote-add my-repo --name upstream
  eds repo remote-add my-repo --ssh`,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, err := resolveContext(cmd)
			if err != nil {
				return err
			}

			// Try to resolve the argument as either an id or a name.
			id, err := resolveRepoID(cmd.Context(), ctx, args[0])
			if err != nil {
				return err
			}

			info, err := ctx.API.GetRepository(cmd.Context(), id)
			if err != nil {
				return fmt.Errorf("api get repository: %w", err)
			}

			useSSH := ssh && info.Clone.SSH != ""
			remoteURL := info.Clone.HTTPS
			if useSSH {
				remoteURL = info.Clone.SSH
			}
			if remoteURL == "" {
				return fmt.Errorf("repository has no clone url")
			}

			tokenMode := !useSSH && ctx.Cfg.AuthType == config.AuthTypeToken
			if !useSSH && !tokenMode {
				remoteURL = withBasicAuth(remoteURL, ctx.Cfg.APIKey)
			}

			c := exec.CommandContext(cmd.Context(), "git", "remote", "add", remoteName, remoteURL)
			c.Stdout = cmd.OutOrStdout()
			c.Stderr = cmd.ErrOrStderr()
			c.Stdin = os.Stdin
			if err := c.Run(); err != nil {
				return err
			}
			if tokenMode {
				return configureGitCredentialHelper(cmd, "")
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&remoteName, "name", "origin", "git remote name to create")
	cmd.Flags().BoolVar(&ssh, "ssh", false, "use the SSH remote instead of HTTPS")
	return cmd
}

// withBasicAuth embeds apiKey as the password of an HTTP Basic Auth userinfo
// component in rawURL (username is arbitrary; the server only checks the
// password). Returns rawURL unchanged if it doesn't parse as a URL.
func withBasicAuth(rawURL, apiKey string) string {
	u, err := url.Parse(rawURL)
	if err != nil || apiKey == "" {
		return rawURL
	}
	u.User = url.UserPassword("eds", apiKey)
	return u.String()
}

// gitCredentialHelper returns the git credential.helper value that asks eds
// for a fresh access token. Git executes values starting with "!" via the
// shell, so the binary path is quoted.
func gitCredentialHelper() (string, error) {
	bin, err := exec.LookPath("eds")
	if err != nil {
		bin, err = os.Executable()
		if err != nil {
			return "", fmt.Errorf("locate eds executable: %w", err)
		}
	}
	return fmt.Sprintf("!%s credential get", shellQuote(bin)), nil
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'"
}

// configureGitCredentialHelper writes the helper into the repository's local
// git config so future git operations also get a fresh token. dir is empty
// when the current directory is already the repository.
func configureGitCredentialHelper(cmd *cobra.Command, dir string) error {
	helper, err := gitCredentialHelper()
	if err != nil {
		return err
	}
	args := []string{"config", "--local", "credential.helper", helper}
	if dir != "" {
		args = append([]string{"-C", dir}, args...)
	}
	c := exec.CommandContext(cmd.Context(), "git", args...)
	c.Stdout = cmd.OutOrStdout()
	c.Stderr = cmd.ErrOrStderr()
	return c.Run()
}

// resolveRepoID accepts either a raw repository id (UUID) or a repository
// name and returns the id. Names are resolved against the configured
// project's listing.
func resolveRepoID(ctx context.Context, r *runtimeContext, ref string) (string, error) {
	// Cheap heuristic: ids are typically long UUIDs. The API accepts names
	// in some endpoints, but to be safe we always resolve by listing when
	// the value does not look like a UUID.
	if looksLikeUUID(ref) {
		return ref, nil
	}

	resp, err := r.API.ListRepositories(ctx, repoapi.ListOptions{
		Search: ref,
		Sort:   repoapi.SortNameAsc,
		Limit:  10,
	})
	if err != nil {
		return "", fmt.Errorf("api list repositories: %w", err)
	}
	for _, repo := range resp.Repositories {
		if strings.EqualFold(repo.Name, ref) {
			return repo.ID, nil
		}
	}
	return "", fmt.Errorf("repository %q not found in project %s", ref, r.Cfg.ProjectID)
}

func looksLikeUUID(s string) bool {
	_, err := uuid.Parse(s)
	return err == nil
}
