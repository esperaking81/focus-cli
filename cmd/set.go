package cmd

import (
	"fmt"
	"focus/internal/db"

	"github.com/manifoldco/promptui"
	"github.com/spf13/cobra"
)

var setCmd = &cobra.Command{
	Use:   "set",
	Short: "Set focus",
	Run: func(cmd *cobra.Command, args []string) {
		database := loadDb()

		activeProjects := getActiveProjectsSlugs(database)

		prompt := promptui.Select{
			Label: "What do you want to focus on next?",
			Items: activeProjects,
		}
		_, choice, err := prompt.Run()
		if err != nil {
			fmt.Println("❌ Error getting project:", err)
			return
		}

		project := database.Projects[choice]
		if project.NextTask == "" {
			task, err := promptNextTask(choice)
			if err != nil {
				fmt.Println("❌ Error getting next task:", err)
				return
			}

			project.NextTask = task
		}

		database.Today = db.Today{ProjectId: choice, Task: project.NextTask}

		db.Save(database)
	},
}

func init() {
	rootCmd.AddCommand(setCmd)
}
