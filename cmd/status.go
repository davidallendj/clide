package cmd

import (
	"davidallendj/clide/internal/repository"
	"fmt"

	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(&cobra.Command{
		Use: "status", Short: "List projects in the workspace", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			dir, err := repository.FindWorkspace(".")
			if err != nil {
				return err
			}
			names, err := repository.Projects(dir)
			if err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), "Workspace:", dir)
			for _, name := range names {
				fmt.Fprintln(cmd.OutOrStdout(), " ", name)
			}
			return nil
		},
	})
}
