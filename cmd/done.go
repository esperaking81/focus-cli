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

		// read current focus
		currentFocus := database.Today
		if currentFocus.Task == "" {
			fmt.Println("No focus defined for today.")
			return
		}

		fmt.Printf("Current: %s → %s", currentFocus.ProjectId, currentFocus.Task)

		// prompt focus status
		logEntry := db.ProjectLog{
			ProjectId: currentFocus.ProjectId,
			Task:      currentFocus.Task,
			Date:      time.Now().Format("2006-01-02"),
			Status:    "done",
		}
		prompt := promptui.Select{
			Label: "What's the status of your focus?",
			Items: []string{"done", "skipped", "blocked"},
		}

		_, status, err := prompt.Run()
		if err != nil {
			fmt.Println("❌ Error gettting focus status:", err)
			return
		}

		if status == "blocked" {
			// prompt for reason
			prompt := promptui.Prompt{
				Label: "Why?",
			}

			reason, err := prompt.Run()
			if err != nil {
				fmt.Println("❌ Error gettting focus reason:", err)
				return
			}

			logEntry.Reason = reason
		}

		logEntry.Status = status

		// log history
		database.History = append(database.History, logEntry)

		// lookup next most prioritized task
		nextProject, err := findNextMostImportantProject(database, currentFocus.ProjectId)

		if err != nil {
			slugs := getActiveProjectsSlugs(database)

			prompt := promptui.Select{
				Label: "What do you want to focus on next?",
				Items: slugs,
			}
			_, choice, err := prompt.Run()
			if err != nil {
				fmt.Println("❌ Error getting project:", err)
				return
			}

			project := database.Projects[choice]

			if project.NextTask == "" {
				task, err := promptNextTask(project.Slug)
				if err != nil {
					fmt.Println("❌ Error getting next task:", err)
					return
				}

				project.NextTask = task
			}

			database.Today = db.Today{ProjectId: project.Slug, Task: project.NextTask}
		} else {
			if nextProject.NextTask == "" {
				task, err := promptNextTask(nextProject.Slug)

				if err != nil {
					fmt.Println("❌ Error getting next task:", err)
					return
				}

				database.Today = db.Today{ProjectId: nextProject.Slug, Task: task}
			} else {
				database.Today = db.Today{ProjectId: nextProject.Slug, Task: nextProject.NextTask}
			}
		}

		// commit changes to DB
		db.Save(database)
	},
}

func init() {
	rootCmd.AddCommand(doneCmd)
}
