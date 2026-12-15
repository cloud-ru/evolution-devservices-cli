package cmd

import (
	"bufio"
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/cloud-ru/evolution-devservices-cli/internal/auth"
	"github.com/cloud-ru/evolution-devservices-cli/internal/config"
)

// newCredentialCmd implements the git credential helper protocol used in
// token-auth mode. It is hidden from help: git invokes it in the background
// on clone/fetch/push, users never call it directly.
func newCredentialCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:    "credential <get|store|erase>",
		Short:  "Git credential helper (internal)",
		Hidden: true,
		Args:   cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			// Git calls store/erase for helpers that cache credentials. All
			// state lives in the eds config file, so only get needs work.
			if args[0] != "get" {
				return nil
			}

			attrs, err := readCredentialAttrs(cmd.InOrStdin())
			if err != nil {
				return err
			}

			cfg, err := config.Load()
			if err != nil {
				return fmt.Errorf("cannot load config: %w", err)
			}
			if cfg.AuthType != config.AuthTypeToken {
				return nil // key mode embeds the key in the remote URL
			}
			if host := attrs["host"]; host != "" && !hostMatchesGitHost(host, cfg.GitHost) {
				return nil // never hand our token to an unrelated host
			}

			token := cfg.AccessToken
			if cfg.TokenExpired(time.Now()) {
				if cfg.RefreshToken == "" {
					return fmt.Errorf(
						"bearer token is expired. Run `eds login --auth-type token` to sign in again")
				}
				tok, err := auth.Refresh(cmd.Context(), cfg.Issuer, cfg.RefreshToken)
				if err != nil {
					return fmt.Errorf("cannot refresh bearer token: %w", err)
				}
				token = tok.AccessToken
				cfg.AccessToken = token
				if tok.RefreshToken != "" {
					cfg.RefreshToken = tok.RefreshToken
				}
				cfg.ExpiresAt = tok.ExpiresAt()
				if err := config.SaveTokens(cfg.AccessToken, cfg.RefreshToken, cfg.ExpiresAt); err != nil {
					fmt.Fprintf(cmd.ErrOrStderr(), "warning: cannot save refreshed token: %v\n", err)
				}
			}
			if token == "" {
				return nil
			}

			fmt.Fprintf(cmd.OutOrStdout(), "username=%s\npassword=%s\n\n", "oauth2", token)
			return nil
		},
	}
	return cmd
}

// readCredentialAttrs reads the key=value lines git sends to a credential
// helper on stdin, stopping at the first blank line.
func readCredentialAttrs(r io.Reader) (map[string]string, error) {
	attrs := make(map[string]string)
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			break
		}
		if k, v, ok := strings.Cut(line, "="); ok {
			attrs[k] = v
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read git credential request: %w", err)
	}
	return attrs, nil
}

// hostMatchesGitHost guards against sending the token to a remote whose host
// is not the configured Repo git host (e.g. a malicious URL added later).
func hostMatchesGitHost(host, gitHost string) bool {
	if !strings.Contains(gitHost, "://") {
		gitHost = "https://" + gitHost
	}
	u, err := url.Parse(gitHost)
	if err != nil {
		return false
	}
	return strings.EqualFold(u.Hostname(), host) || strings.EqualFold(u.Host, host)
}
