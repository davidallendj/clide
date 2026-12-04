package cmd

import (
	"davidallendj/clide/internal/project"

	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(inProject(&cobra.Command{
		Use: "clean", Short: "Remove the executable built by CLIDE", Args: cobra.NoArgs,
	}, func(_ *cobra.Command, p *project.Project, _ []string) error {
		return p.Clean()
	}))
}
