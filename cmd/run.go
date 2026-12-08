package cmd

import (
	"davidallendj/clide/internal/project"
	"fmt"

	"github.com/spf13/cobra"
)

func init() {
	var noBuild bool
	var target string
	cmd := &cobra.Command{Use: "run [-- application-args...]", Short: "Build and run the project"}
	cmd.Flags().BoolVar(&noBuild, "no-build", false, "run the existing executable without building")
	cmd.Flags().StringVar(&target, "target", "", "run a named executable target")
	rootCmd.AddCommand(inProject(cmd, func(cmd *cobra.Command, p *project.Project, args []string) error {
		if target != "" {
			path, err := p.TargetOutput(target)
			if err != nil {
				return err
			}
			if p.Config.Targets[target].Kind != "executable" {
				return fmt.Errorf("target %s is not an executable", target)
			}
			if !noBuild {
				if err := p.BuildTargets(cmd.Context(), target, cmd.ErrOrStderr(), cmd.ErrOrStderr()); err != nil {
					return err
				}
			}
			return p.RunOutput(cmd.Context(), path, args, cmd.InOrStdin(), cmd.OutOrStdout(), cmd.ErrOrStderr())
		}
		if len(p.Config.Targets) > 0 {
			return fmt.Errorf("specify an executable with clide run --target NAME")
		}
		if p.IsSharedLibrary() {
			return fmt.Errorf("cannot run a shared library; load it from a host executable")
		}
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
