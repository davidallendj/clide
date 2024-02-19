package cmd

import (
	"davidallendj/clide/internal/path"
	"davidallendj/clide/internal/repository"
	"fmt"
	"path/filepath"

	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "initialize a new repository (similar to 'git init')",
	Run: func(cmd *cobra.Command, args []string) {
		// if no arguments, then use current directory as arg
		initPath := ""
		if len(args) <= 0 {
			p, err := path.GetCurrentWorkingDirectory()
			if err != nil {
				logrus.Errorf("could not get current directory: %v\n", err)
			} else {
				initPath = p
			}
		} else {
			initPath = args[0]
		}

		// make sure the directory exists
		if !path.Exists(initPath) {
			logrus.Errorf("path does not exists")
			return
		}

		// create new repository with path
		r := repository.New()
		r.Path = initPath
		err := r.Init()
		if err != nil {
			logrus.Errorf("could not initialized repository: %v\n", err)
			return
		}

		absPath, err := filepath.Abs(initPath)
		if err != nil {
			logrus.Errorf("could not get absolute path: %v\n", err)
			return
		}
		fmt.Printf("clide repository initialized: %s\n", absPath)
	},
}

func init() {
	rootCmd.AddCommand(initCmd)
}
