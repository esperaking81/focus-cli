package cmd

import (
	"fmt"
	"focus/internal/db"
	"time"

	"github.com/manifoldco/promptui"
	"github.com/spf13/cobra"
)

var doneCmd = &cobra.Command{
	Use:   "done",
	Short: "Finish your focus task",
	Run: func(cmd *cobra.Command, args []string) {
		// load DB
		database := loadDb()

		// read current day in english
		day := time.Now().Weekday().String()

		// find in database.week[day] project slug
		projectSlug, ok := database.Week[day]
		if !ok {
			fmt.Println("No project for today.")
			return
		}

		// display project and next task
		project, ok := database.Projects[projectSlug]
		if !ok {
			fmt.Println("Project not found.")
			return
		}

		fmt.Println("📅", day)
		fmt.Println("🎯 ", projectSlug, "→", project.NextTask)

		prompt := promptui.Select{
			Label: "Is is done?",
			Items: []string{"done", "skipped"},
		}

		_, result, err := prompt.Run()
		if err != nil {
			fmt.Println("Failed to determine status:", err)
		}

		// archive task
		database.History = append(database.History, db.ProjectLog{
			ProjectId: projectSlug,
			Task:      project.NextTask,
			Date:      time.Now().Format("2006-01-02"),
			Status:    result,
		})

		if result == "done" {
			prompt := promptui.Prompt{
				Label: "What is the next task?",
			}

			result, err := prompt.Run()
			if err != nil {
				fmt.Println("Failed to determine next task:", err)
				return
			}

			project.NextTask = result
			database.Projects[projectSlug] = project
		}

		err = db.Save(database)
		if err != nil {
			fmt.Println("Failed to save database:", err)
		}

		fmt.Println("Done.")
	},
}

func init() {
	rootCmd.AddCommand(doneCmd)
}
