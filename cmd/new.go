package cmd

import (
	"davidallendj/clide/internal/path"
	"davidallendj/clide/internal/repository"

	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

var (
	newType = ""
)

var newCmd = &cobra.Command{
	Use:   "new",
	Short: "Create a new file and track in project",
	Run: func(cmd *cobra.Command, args []string) {

		// if no args provided, use current directory
		repoPath := ""
		if len(args) <= 0 {
			cwd, err := path.GetCurrentWorkingDirectory()
			if err != nil {
				logrus.Errorf("failed to get current directory: %v\n", err)
				return
			}
			repoPath = cwd
		} else {
			repoPath = args[0]
		}

		// load repository information as instance
		repo, err := repository.Load(repoPath)
		if err != nil {
			logrus.Errorf("failed to load repository: %v\n", err)
			return
		}

		// make sure the repository is initialized first
		isInitialized := repo.IsInitialized()
		if !isInitialized {
			logrus.Errorf("repository is not initialized: %s\n", repo.Path)
			return
		}

		if newType == "" || newType == "project" {
			// make new project at repository path and save
			_, err = repo.NewProject("NewProject")
			if err != nil {
				logrus.Errorf("failed to create new repository project: %v\n", err)
				return
			}
		} else if newType == "header" || newType == "hpp" {

		} else if newType == "source" || newType == "cpp" {

		} else {
			logrus.Errorf("invalid option")
		}

		// save repository contents at with same repository path
		err = repository.Save(repoPath, repo)
		if err != nil {
			logrus.Errorf("failed to save repository: %v\n", err)
			return
		}

	},
}

func init() {
	newCmd.Flags().StringVar(&newType, "type", "", "set the type of resource to create")
	rootCmd.AddCommand(newCmd)
}
