package cmd

import (
	"davidallendj/clide/internal/repository"

	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "see information about clide repository",
	Run: func(cmd *cobra.Command, args []string) {
		// check if arg passed, if not, use current directory
		repoPath := ""
		if len(args) <= 0 {

		}
		repo, err := repository.Load(repoPath)
		if err != nil {

		}

	},
}

func init() {

}
