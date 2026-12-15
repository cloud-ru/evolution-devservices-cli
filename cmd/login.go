package cmd

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/cloud-ru/evolution-devservices-cli/internal/auth"
	"github.com/cloud-ru/evolution-devservices-cli/internal/config"
)

// newLoginCmd creates the `eds login` command.
func newLoginCmd() *cobra.Command {
	var (
		apiKey      string
		repoAPIURL  string
		project     string
		repoGitHost string
		wfAPIURL    string
		fromStdin   bool
		authType    string
		issuer      string
	)

	cmd := &cobra.Command{
		Use:   "login",
		Short: "Save credentials to the local config",
		Long: `login stores credentials and (optionally) API URLs, project id
and git host in the user's local config (~/.config/eds/config.json
by default, configurable via EDS_CONFIG or XDG_CONFIG_HOME).

Two auth types are supported. The default, --auth-type key, saves a static
API key (X-API-KEY). --auth-type token runs a browser OAuth sign-in and saves
a bearer access token instead; commands then send Authorization: Bearer and
automatically refresh the token with the saved refresh token when it expires.

It is safe to call this from a script: the file is written with 0600
permissions.`,
		Example: `  # interactive (you'll be prompted for the key)
  eds login --project 3232b2d0-1063-41e6-b2fa-13df767f4a0a

  # non-interactive (preferred for automation / agents)
  eds login --api-key $EDS_API_KEY --project <project-id>

  # browser OAuth sign-in (saves a bearer token)
  eds login --auth-type token --project <project-id>
  eds login --auth-type token --issuer https://id.cloud.ru/auth/system

  # dev environment
  eds login --repo-api-url https://devtools.api.cloud.ru/repo/api/v1 \
             --api-key <KEY> --project <project-id>`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := config.Load()
			if err != nil {
				return fmt.Errorf("cannot load config: %w", err)
			}

			if authType != config.AuthTypeKey && authType != config.AuthTypeToken {
				return fmt.Errorf("--auth-type must be %q or %q", config.AuthTypeKey, config.AuthTypeToken)
			}

			// Read from stdin if requested (API-key mode only).
			if fromStdin && authType == config.AuthTypeToken {
				return fmt.Errorf("--stdin cannot be used with --auth-type token")
			}
			if fromStdin {
				if _, err := fmt.Scanln(&apiKey); err != nil {
					return fmt.Errorf("read api key from stdin: %w", err)
				}
			}

			switch authType {
			case config.AuthTypeToken:
				if apiKey != "" {
					return fmt.Errorf("--api-key cannot be used with --auth-type token")
				}
				if issuer == "" {
					issuer = cfg.Issuer
				}
				issuer = config.NormalizeIssuer(issuer)
				tok, err := auth.Login(cmd.Context(), issuer, cmd.ErrOrStderr())
				if err != nil {
					return fmt.Errorf("browser login: %w", err)
				}
				cfg.AuthType = config.AuthTypeToken
				cfg.AccessToken = tok.AccessToken
				cfg.RefreshToken = tok.RefreshToken
				cfg.ExpiresAt = tok.ExpiresAt()
				cfg.Issuer = issuer
				// Don't leave the previous credential's secret on disk.
				cfg.APIKey = ""
			default:
				if apiKey == "" {
					return fmt.Errorf("--api-key or --stdin is required")
				}
				cfg.APIKey = apiKey
				cfg.AuthType = config.AuthTypeKey
				// Don't leave the previous credential's secrets on disk.
				cfg.AccessToken = ""
				cfg.RefreshToken = ""
				cfg.ExpiresAt = time.Time{}
			}

			if repoAPIURL != "" {
				cfg.APIURL = repoAPIURL
			}
			if project != "" {
				cfg.ProjectID = project
			}
			if repoGitHost != "" {
				cfg.GitHost = repoGitHost
			}
			if wfAPIURL != "" {
				cfg.WorkflowAPIURL = wfAPIURL
			}

			if err := cfg.Save(); err != nil {
				return fmt.Errorf("save config: %w", err)
			}
			fmt.Fprintln(cmd.OutOrStdout(), "Credentials saved.")
			return nil
		},
	}

	cmd.Flags().StringVar(&apiKey, "api-key", "", "API key (shared across products)")
	cmd.Flags().
		StringVar(&authType, "auth-type", config.AuthTypeKey, "auth type: key (X-API-KEY, default) or token (browser OAuth)")
	cmd.Flags().StringVar(&issuer, "issuer", "", "IAM issuer base URL for token login (env EDS_IAM_URL)")
	cmd.Flags().StringVar(&repoAPIURL, "repo-api-url", "", "Repo product API base URL")
	cmd.Flags().StringVar(&project, "project", "", "default project id (shared across products)")
	cmd.Flags().StringVar(&repoGitHost, "repo-git-host", "", "Repo product git smart-HTTP host")
	cmd.Flags().StringVar(&wfAPIURL, "wf-api-url", "", "Workflow Studio product API base URL")
	cmd.Flags().BoolVar(&fromStdin, "stdin", false, "read the API key from stdin")

	return cmd
}
