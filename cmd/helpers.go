package cmd

import (
	"fmt"
	"time"

	workflowclient "github.com/cloud-ru/evolution-devservices-cli/internal/workflow_client"
	"github.com/spf13/cobra"

	"github.com/cloud-ru/evolution-devservices-cli/internal/auth"
	"github.com/cloud-ru/evolution-devservices-cli/internal/config"
	"github.com/cloud-ru/evolution-devservices-cli/internal/output"
	"github.com/cloud-ru/evolution-devservices-cli/internal/repoapi"
)

// runtimeContext holds the resolved configuration, API clients and printer
// for a single command invocation.
type runtimeContext struct {
	Cfg            *config.Config
	API            *repoapi.Client
	Printer        *output.Printer
	ProjectID      string
	WorkflowClient *workflowclient.APIClient
}

func resolveContext(cmd *cobra.Command) (*runtimeContext, error) {
	rt, err := resolveNoAuthContext(cmd)
	if err != nil {
		return nil, err
	}

	if err := rt.ensureCredentials(cmd); err != nil {
		return nil, err
	}

	// Choose one credential and use it for both products: a bearer token
	// when `eds login --auth-type token` was used, otherwise the API key.
	repoAuth := repoapi.KeyAuth(rt.Cfg.APIKey)
	workflowClientCfg := workflowclient.NewConfiguration()
	if rt.Cfg.AuthType == config.AuthTypeToken {
		repoAuth = repoapi.BearerAuth(rt.Cfg.AccessToken)
		workflowClientCfg.AddDefaultHeader("Authorization", "Bearer "+rt.Cfg.AccessToken)
	} else {
		workflowClientCfg.AddDefaultHeader("X-API-KEY", rt.Cfg.APIKey)
	}
	workflowClientCfg.Servers[0].URL = rt.Cfg.WorkflowAPIURL

	return &runtimeContext{
		Cfg:            rt.Cfg,
		API:            repoapi.New(rt.Cfg.APIURL, rt.Cfg.ProjectID, repoAuth),
		ProjectID:      rt.Cfg.ProjectID,
		WorkflowClient: workflowclient.NewAPIClient(workflowClientCfg),
		Printer:        rt.Printer,
	}, nil
}

// ensureCredentials validates the active credential and, in token mode,
// refreshes an expired access token and persists the result. It is the single
// auth-check point for every API command.
func (r *runtimeContext) ensureCredentials(cmd *cobra.Command) error {
	switch r.Cfg.AuthType {
	case config.AuthTypeToken:
		if r.Cfg.AccessToken == "" && r.Cfg.RefreshToken == "" {
			return fmt.Errorf("bearer token is not set. Run `eds login --auth-type token` to sign in")
		}
		if !r.Cfg.TokenExpired(time.Now()) {
			return nil
		}
		if r.Cfg.RefreshToken == "" {
			return fmt.Errorf(
				"bearer token is expired and no refresh token is saved. Run `eds login --auth-type token` to sign in again")
		}

		tok, err := auth.Refresh(cmd.Context(), r.Cfg.Issuer, r.Cfg.RefreshToken)
		if err != nil {
			return fmt.Errorf(
				"cannot refresh bearer token: %w. Run `eds login --auth-type token` to sign in again", err)
		}

		r.Cfg.AccessToken = tok.AccessToken
		// The provider may rotate the refresh token or keep the old one
		// (empty in the response); preserve it in the latter case.
		if tok.RefreshToken != "" {
			r.Cfg.RefreshToken = tok.RefreshToken
		}
		r.Cfg.ExpiresAt = tok.ExpiresAt()
		// Only token fields may be written back: env vars and one-off flags
		// applied in resolveNoAuthContext are not persisted settings.
		if err := config.SaveTokens(r.Cfg.AccessToken, r.Cfg.RefreshToken, r.Cfg.ExpiresAt); err != nil {
			fmt.Fprintf(cmd.ErrOrStderr(), "warning: cannot save refreshed token: %v\n", err)
		}
	case config.AuthTypeKey:
		if r.Cfg.APIKey == "" {
			return fmt.Errorf("API key is not set. Run `eds login --api-key <KEY>` or set EDS_API_KEY")
		}
	default:
		return fmt.Errorf("unsupported auth type %q", r.Cfg.AuthType)
	}
	return nil
}

func resolveNoAuthContext(cmd *cobra.Command) (*runtimeContext, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("cannot load config: %w", err)
	}

	// Apply flag overrides on top of config (flags > env > file > defaults).
	if v, _ := cmd.Flags().GetString("project"); v != "" {
		cfg.ProjectID = v
	}
	if v, _ := cmd.Flags().GetString("repo-api-url"); v != "" {
		cfg.APIURL = v
	}
	if v, _ := cmd.Flags().GetString("api-key"); v != "" {
		cfg.APIKey = v
	}
	if v, _ := cmd.Flags().GetString("repo-git-host"); v != "" {
		cfg.GitHost = v
	}
	if v, _ := cmd.Flags().GetString("wf-api-url"); v != "" {
		cfg.WorkflowAPIURL = v
	}

	wantYaml, _ := cmd.Flags().GetBool("yaml")
	quiet, _ := cmd.Flags().GetBool("quiet")

	format := output.FormatJSON
	if wantYaml {
		format = output.FormatYAML
	}

	return &runtimeContext{
		Cfg:            cfg,
		API:            nil,
		Printer:        output.New(format, quiet),
		ProjectID:      cfg.ProjectID,
		WorkflowClient: nil,
	}, nil
}
