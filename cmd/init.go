package cmd

import (
	"davidallendj/clide/internal/repository"
	"fmt"

	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(&cobra.Command{
		Use:   "init [directory]",
		Short: "Initialize a CLIDE workspace in an existing directory",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			dir := "."
			if len(args) == 1 {
				dir = args[0]
			}
			path, err := repository.Init(dir)
			if err != nil {
				return fmt.Errorf("initialize workspace: %w", err)
			}
			fmt.Fprintln(cmd.OutOrStdout(), "CLIDE workspace initialized:", path)
			return nil
		},
	})
}
