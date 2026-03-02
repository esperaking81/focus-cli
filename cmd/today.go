package cmd

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"
)

var todayCmd = &cobra.Command{
	Use:   "today",
	Short: "Check your focus for the day",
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
	},
}

func init() {
	rootCmd.AddCommand(todayCmd)
}
