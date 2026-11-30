package cmd

import (
	"fmt"

	workflowclient "github.com/cloud-ru/evolution-devservices-cli/internal/workflow_client"
	"github.com/spf13/cobra"
)

type (
	dbCreateRequest = workflowclient.GitSbercloudTechDsworksServicesPipelineSrcInternalApplicationRequestApplicationdbCreate
	dbBindRequest   = workflowclient.GitSbercloudTechDsworksServicesPipelineSrcInternalApplicationRequestApplicationdbUpdate
)

// newDBCmd creates the parent `eds wf db` command. A database belongs to an
// application space: creating, binding (moving) it to a space, and reading its
// DSN are enough for an agent to wire a service to a managed database.
func newDBCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "db",
		Short: "Manage Workflow Studio application databases",
		Long: `Manage DBaaS databases attached to Workflow Studio application spaces.

A database lives in an application space (Default if none is given). "Bind"
moves an existing database to another space, so the applications in that space
can use it. The DSN contains the database user password: treat it as a secret.`,
	}
	cmd.AddCommand(newDBListCmd())
	cmd.AddCommand(newDBCreateCmd())
	cmd.AddCommand(newDBShowCmd())
	cmd.AddCommand(newDBBindCmd())
	cmd.AddCommand(newDBResetPasswordCmd())
	cmd.AddCommand(newDBDSNCmd())
	cmd.AddCommand(newDBDeleteCmd())
	return cmd
}

func newDBListCmd() *cobra.Command {
	var spaceID, search, sort string
	var limit, offset int

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List databases in an application space",
		Example: `  eds wf db list
  eds wf db list --space-id 6f1c2a0e-3b7d-4c5e-9a8f-1d2e3f4a5b6c --search ord --limit 20`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx, err := resolveContext(cmd)
			if err != nil {
				return err
			}
			if err := ctx.ensureWorkflowAuth(cmd.Context()); err != nil {
				return err
			}

			req := ctx.WorkflowClient.DatabasesAPI.ListApplicationDatabases(cmd.Context(), ctx.ProjectID)
			if cmd.Flags().Changed("space-id") {
				req = req.SpaceId(spaceID)
			}
			if cmd.Flags().Changed("search") {
				req = req.Search(search)
			}
			if cmd.Flags().Changed("sort") {
				req = req.Sort(sort)
			}
			if cmd.Flags().Changed("limit") {
				req = req.Limit(limit)
			}
			if cmd.Flags().Changed("offset") {
				req = req.Offset(offset)
			}

			resp, _, err := req.Execute()
			if err != nil {
				return fmt.Errorf("workflow client database list: %w", err)
			}

			return ctx.Printer.Print(resp)
		},
	}

	cmd.Flags().StringVar(&spaceID, "space-id", "", "space ID (default: Default space)")
	cmd.Flags().StringVar(&search, "search", "", "search by database name")
	cmd.Flags().StringVar(&sort, "sort", "created_at_desc", "sort order: created_at_asc or created_at_desc")
	cmd.Flags().IntVar(&limit, "limit", 10, "page size (0-100)")
	cmd.Flags().IntVar(&offset, "offset", 0, "page offset")
	return cmd
}

func newDBCreateCmd() *cobra.Command {
	var spaceID string

	cmd := &cobra.Command{
		Use:     "create <name>",
		Short:   "Create a database in an application space",
		Args:    cobra.ExactArgs(1),
		Example: `  eds wf db create orders --space-id 6f1c2a0e-3b7d-4c5e-9a8f-1d2e3f4a5b6c`,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, err := resolveContext(cmd)
			if err != nil {
				return err
			}
			if err := ctx.ensureWorkflowAuth(cmd.Context()); err != nil {
				return err
			}

			req := dbCreateRequest{Name: args[0]}
			if spaceID != "" {
				req.SpaceId = &spaceID
			}

			resp, _, err := ctx.WorkflowClient.DatabasesAPI.CreateApplicationDatabase(cmd.Context(), ctx.ProjectID).
				Request(req).
				Execute()
			if err != nil {
				return fmt.Errorf("workflow client database create: %w", err)
			}

			return ctx.Printer.Print(resp)
		},
	}

	cmd.Flags().StringVar(&spaceID, "space-id", "", "space ID (default: Default space)")
	return cmd
}

func newDBShowCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "show <db-id>",
		Short:   "Show a database",
		Args:    cobra.ExactArgs(1),
		Example: `  eds wf db show 6f1c2a0e-3b7d-4c5e-9a8f-1d2e3f4a5b6c`,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, err := resolveContext(cmd)
			if err != nil {
				return err
			}
			if err := ctx.ensureWorkflowAuth(cmd.Context()); err != nil {
				return err
			}

			resp, _, err := ctx.WorkflowClient.DatabasesAPI.GetApplicationDatabase(cmd.Context(), ctx.ProjectID, args[0]).
				Execute()
			if err != nil {
				return fmt.Errorf("workflow client database get: %w", err)
			}

			return ctx.Printer.Print(resp)
		},
	}

	return cmd
}

func newDBBindCmd() *cobra.Command {
	var spaceID string

	cmd := &cobra.Command{
		Use:     "bind <db-id>",
		Short:   "Bind a database to an application space (move it there)",
		Args:    cobra.ExactArgs(1),
		Example: `  eds wf db bind 6f1c2a0e-3b7d-4c5e-9a8f-1d2e3f4a5b6c --space-id 1d2e3f4a-5b6c-4c5e-9a8f-6f1c2a0e3b7d`,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, err := resolveContext(cmd)
			if err != nil {
				return err
			}
			if err := ctx.ensureWorkflowAuth(cmd.Context()); err != nil {
				return err
			}
			if spaceID == "" {
				return fmt.Errorf("--space-id is required")
			}

			resp, _, err := ctx.WorkflowClient.DatabasesAPI.BindApplicationDatabase(cmd.Context(), ctx.ProjectID, args[0]).
				Request(dbBindRequest{SpaceId: spaceID}).
				Execute()
			if err != nil {
				return fmt.Errorf("workflow client database bind: %w", err)
			}

			return ctx.Printer.Print(resp)
		},
	}

	cmd.Flags().StringVar(&spaceID, "space-id", "", "target space ID (required)")
	return cmd
}

func newDBResetPasswordCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "reset-password <db-id>",
		Short:   "Reset the database user password",
		Args:    cobra.ExactArgs(1),
		Example: `  eds wf db reset-password 6f1c2a0e-3b7d-4c5e-9a8f-1d2e3f4a5b6c`,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, err := resolveContext(cmd)
			if err != nil {
				return err
			}
			if err := ctx.ensureWorkflowAuth(cmd.Context()); err != nil {
				return err
			}

			_, err = ctx.WorkflowClient.DatabasesAPI.ResetApplicationDatabasePassword(cmd.Context(), ctx.ProjectID, args[0]).
				Execute()
			if err != nil {
				return fmt.Errorf("workflow client database reset password: %w", err)
			}

			return nil
		},
	}

	return cmd
}

func newDBDSNCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "dsn <db-id>",
		Short:   "Get the database connection string with its password (secret)",
		Args:    cobra.ExactArgs(1),
		Example: `  eds wf db dsn 6f1c2a0e-3b7d-4c5e-9a8f-1d2e3f4a5b6c`,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, err := resolveContext(cmd)
			if err != nil {
				return err
			}
			if err := ctx.ensureWorkflowAuth(cmd.Context()); err != nil {
				return err
			}

			resp, _, err := ctx.WorkflowClient.DatabasesAPI.GetApplicationDatabaseDSN(cmd.Context(), ctx.ProjectID, args[0]).
				Execute()
			if err != nil {
				return fmt.Errorf("workflow client database dsn: %w", err)
			}

			return ctx.Printer.Print(resp)
		},
	}

	return cmd
}

func newDBDeleteCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "delete <db-id>",
		Short:   "Delete a database, its user and password",
		Args:    cobra.ExactArgs(1),
		Example: `  eds wf db delete 6f1c2a0e-3b7d-4c5e-9a8f-1d2e3f4a5b6c`,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, err := resolveContext(cmd)
			if err != nil {
				return err
			}
			if err := ctx.ensureWorkflowAuth(cmd.Context()); err != nil {
				return err
			}

			_, err = ctx.WorkflowClient.DatabasesAPI.DeleteApplicationDatabase(cmd.Context(), ctx.ProjectID, args[0]).
				Execute()
			if err != nil {
				return fmt.Errorf("workflow client database delete: %w", err)
			}

			return nil
		},
	}

	return cmd
}
