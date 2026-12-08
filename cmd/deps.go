package cmd

import (
	"fmt"

	"davidallendj/clide/internal/deps"
	"davidallendj/clide/internal/project"
	"github.com/spf13/cobra"
)

func init() {
	cmd := &cobra.Command{Use: "deps", Short: "Manage project dependencies"}
	cmd.AddCommand(
		inProject(&cobra.Command{
			Use: "add <name[@version]> [name[@version]...]", Short: "Download and pin one or more dependencies", Args: cobra.MinimumNArgs(1),
		}, func(cmd *cobra.Command, p *project.Project, args []string) error {
			return p.AddDependencies(cmd.Context(), args)
		}),
		inProject(&cobra.Command{
			Use: "remove <name>", Short: "Remove a project dependency", Args: cobra.ExactArgs(1),
		}, func(cmd *cobra.Command, p *project.Project, args []string) error {
			return p.RemoveDependency(cmd.Context(), args[0])
		}),
		inProject(&cobra.Command{
			Use: "update [name]", Short: "Resolve newer versions within the requested ranges", Args: cobra.MaximumNArgs(1),
		}, func(cmd *cobra.Command, p *project.Project, args []string) error {
			var name string
			if len(args) == 1 {
				name = args[0]
			}
			return p.UpdateDependencies(cmd.Context(), name)
		}),
		inProject(&cobra.Command{
			Use: "list", Short: "Show dependencies and their pinned versions", Args: cobra.NoArgs,
		}, func(cmd *cobra.Command, p *project.Project, _ []string) error {
			lock, err := p.LockedDependencies()
			if err != nil {
				return err
			}
			for _, name := range deps.Names(lock.Packages) {
				pin := lock.Packages[name]
				scope := "transitive"
				if requested, direct := p.Config.Dependencies[name]; direct {
					scope = "requested " + requested
				}
				fmt.Fprintf(cmd.OutOrStdout(), "%s@%s (%s; %s, %s)\n", name, pin.Version, pin.Kind, pin.Mode, scope)
			}
			return nil
		}),
		inProject(&cobra.Command{
			Use: "exec <name> [-- args...]", Short: "Run a locked executable dependency", Args: cobra.MinimumNArgs(1),
		}, func(cmd *cobra.Command, p *project.Project, args []string) error {
			return p.ExecDependency(cmd.Context(), args[0], args[1:], cmd.InOrStdin(), cmd.OutOrStdout(), cmd.ErrOrStderr())
		}),
	)
	rootCmd.AddCommand(cmd)
}
