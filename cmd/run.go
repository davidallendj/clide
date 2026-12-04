package cmd

import (
	"davidallendj/clide/internal/project"
	"fmt"

	"github.com/spf13/cobra"
)

func init() {
	var noBuild bool
	cmd := &cobra.Command{Use: "run [-- application-args...]", Short: "Build and run the project"}
	cmd.Flags().BoolVar(&noBuild, "no-build", false, "run the existing executable without building")
	rootCmd.AddCommand(inProject(cmd, func(cmd *cobra.Command, p *project.Project, args []string) error {
		if !noBuild {
			if _, err := p.Build(cmd.Context(), cmd.OutOrStdout(), cmd.ErrOrStderr()); err != nil {
				return err
			}
		}
		if err := p.Run(cmd.Context(), args, cmd.InOrStdin(), cmd.OutOrStdout(), cmd.ErrOrStderr()); err != nil {
			return fmt.Errorf("run %s: %w", p.Config.Name, err)
		}
		return nil
	}))
}
