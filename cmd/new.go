package cmd

import (
	"davidallendj/clide/internal/project"
	"davidallendj/clide/internal/repository"
	"fmt"

	"github.com/spf13/cobra"
)

func init() {
	cmd := &cobra.Command{Use: "new", Short: "Scaffold a project, header, source, or class"}
	cmd.AddCommand(&cobra.Command{
		Use: "project <name>", Short: "Create a C++ project in the workspace", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			dir, err := repository.FindWorkspace(".")
			if err != nil {
				return fmt.Errorf("%w; first run clide init", err)
			}
			p, err := project.New(args[0], dir)
			if err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), "Created:", p.Path)
			return nil
		},
	})
	for _, kind := range []string{"header", "source", "class"} {
		kind := kind
		cmd.AddCommand(inProject(&cobra.Command{
			Use: kind + " <name>", Short: "Create a C++ " + kind, Args: cobra.ExactArgs(1),
		}, func(cmd *cobra.Command, p *project.Project, args []string) error {
			return p.NewResource(kind, args[0])
		}))
	}
	rootCmd.AddCommand(cmd)
}
