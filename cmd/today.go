package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var todayCmd = &cobra.Command{
	Use:   "today",
	Short: "Check your focus for the day",
	Run: func(cmd *cobra.Command, args []string) {
		// load DB
		database := loadDb()

		// Get today's focus
		today := database.Today

		if today.ProjectId == "" || today.Task == "" {
			fmt.Println("⚠️ Set today's focus.")
			return
		}

		fmt.Println("🎯 ", today.ProjectId, "⋅", today.Task)
	},
}

func init() {
	rootCmd.AddCommand(todayCmd)
}
