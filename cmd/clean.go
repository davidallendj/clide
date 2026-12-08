package cmd

import (
	"davidallendj/clide/internal/project"
	"fmt"

	"github.com/spf13/cobra"
)

func init() {
	var target string
	cmd := &cobra.Command{Use: "clean", Short: "Remove a build output without clearing the object cache", Args: cobra.NoArgs}
	cmd.Flags().StringVar(&target, "target", "", "remove only this named target's output")
	rootCmd.AddCommand(inProject(cmd, func(_ *cobra.Command, p *project.Project, _ []string) error {
		if target != "" {
			path, err := p.TargetOutput(target)
			if err != nil {
				return err
			}
			return project.RemoveOutput(path)
		}
		if len(p.Config.Targets) > 0 {
			return fmt.Errorf("specify an output with clide clean --target NAME")
		}
		return p.Clean()
	}))
}
