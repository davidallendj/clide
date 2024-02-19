package cmd

import (
	"davidallendj/clide/internal/config"
	"davidallendj/clide/internal/path"

	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

var buildCmd = &cobra.Command{
	Use:   "build",
	Short: "build executable or libraries",
	Run: func(cmd *cobra.Command, args []string) {

		var projectPath string
		if len(args) > 0 {
			// set args[0] as project path
			projectPath = args[0]
		} else {
			// get current directory path instead
			cwd, err := path.GetCurrentWorkingDirectory()
			if err != nil {
				logrus.Errorf("could not set project path: %v\n", err)
			}
			projectPath = cwd
		}

		// verify that the path is valid
		isValid := path.IsValid(projectPath)
		if !isValid {

		}

		// TODO: read fields from configuration file
		config.Load(projectPath + "")
	},
}

func init() {
	rootCmd.AddCommand(buildCmd)
}
