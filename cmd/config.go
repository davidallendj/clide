package cmd

import (
	"davidallendj/clide/internal/project"
	"fmt"

	"github.com/spf13/cobra"
	"gopkg.in/yaml.v2"
)

func init() {
	var compiler, standard, registry, abi, kind string
	var compileFlags, linkFlags []string
	cmd := &cobra.Command{
		Use: "configure", Aliases: []string{"config"}, Short: "Show or update the project build settings", Args: cobra.NoArgs,
	}
	flags := cmd.Flags()
	flags.StringVar(&compiler, "compiler", "", "compiler executable (empty uses CXX or c++)")
	flags.StringVar(&standard, "std", "", "C++ standard, for example c++20")
	flags.StringVar(&kind, "kind", "", "project output: executable or shared-library (Linux)")
	flags.StringVar(&registry, "registry", "", "dependency registry base URL")
	flags.StringVar(&abi, "abi", "", "prebuilt dependency ABI label (empty uses default)")
	flags.StringArrayVar(&compileFlags, "compile-flag", nil, "compiler argument (repeatable; replaces the saved list)")
	flags.StringArrayVar(&linkFlags, "link-flag", nil, "linker argument (repeatable; replaces the saved list)")
	rootCmd.AddCommand(inProject(cmd, func(cmd *cobra.Command, p *project.Project, _ []string) error {
		switchFlags := []string{"compiler", "std", "kind", "compile-flag", "link-flag", "registry", "abi"}
		if flags.Changed("kind") {
			p.Config.Kind = kind
		}
		if flags.Changed("compiler") {
			p.Config.Compiler = compiler
		}
		if flags.Changed("std") {
			p.Config.Standard = standard
		}
		if flags.Changed("compile-flag") {
			p.Config.CompileFlags = nonempty(compileFlags)
		}
		if flags.Changed("link-flag") {
			p.Config.LinkFlags = nonempty(linkFlags)
		}
		if flags.Changed("registry") {
			p.Config.Registry = registry
		}
		if flags.Changed("abi") {
			p.Config.ABI = abi
		}
		for _, name := range switchFlags {
			if flags.Changed(name) {
				if err := p.Save(); err != nil {
					return fmt.Errorf("save project configuration: %w", err)
				}
				break
			}
		}
		data, err := yaml.Marshal(p.Config)
		if err != nil {
			return err
		}
		_, err = cmd.OutOrStdout().Write(data)
		return err
	}))
}

func nonempty(values []string) []string {
	var result []string
	for _, value := range values {
		if value != "" {
			result = append(result, value)
		}
	}
	return result
}
