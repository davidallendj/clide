package cmd

import (
	"davidallendj/clide/internal/project"
	"davidallendj/clide/internal/repository"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/spf13/cobra"
)

func inProject(cmd *cobra.Command, action func(*cobra.Command, *project.Project, []string) error) *cobra.Command {
	var name string
	cmd.Flags().StringVarP(&name, "project", "p", "", "select a project by directory name from the workspace")
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		p, err := selectProject(name)
		if err != nil {
			return err
		}
		return action(cmd, p, args)
	}
	return cmd
}

func selectProject(name string) (*project.Project, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	if name == "" {
		dir, err := repository.FindProject(cwd)
		if err != nil {
			return nil, fmt.Errorf("%w; enter a project directory or pass --project", err)
		}
		return project.Load(dir)
	}
	workspace, err := repository.FindWorkspace(cwd)
	if err != nil {
		return nil, err
	}
	names, err := repository.Projects(workspace)
	if err != nil {
		return nil, err
	}
	if !slices.Contains(names, name) {
		return nil, fmt.Errorf("project %q not found in %s", name, workspace)
	}
	return project.Load(filepath.Join(workspace, name))
}

func build(cmd *cobra.Command, p *project.Project, _ []string) error {
	target, err := cmd.Flags().GetString("target")
	if err != nil {
		return err
	}
	if target != "" || len(p.Config.Targets) > 0 {
		return p.BuildTargets(cmd.Context(), target, cmd.OutOrStdout(), cmd.ErrOrStderr())
	}
	linked, err := p.Build(cmd.Context(), cmd.OutOrStdout(), cmd.ErrOrStderr())
	if err != nil {
		return err
	}
	status := "Up to date:"
	if linked {
		status = "Built:"
	}
	fmt.Fprintln(cmd.OutOrStdout(), status, p.OutputPath())
	return nil
}

func init() {
	cmd := &cobra.Command{
		Use: "build", Short: "Compile and link the project", Args: cobra.NoArgs,
	}
	cmd.Flags().String("target", "", "build only this declared target and its dependencies")
	rootCmd.AddCommand(inProject(cmd, build))
}
