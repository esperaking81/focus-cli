package cmd

import (
	"github.com/spf13/cobra"
)

var weekCmd = &cobra.Command{
	Use:   "week",
	Short: "Setup your week",
	Run:   SetupWeek,
}

func init() {
	rootCmd.AddCommand(weekCmd)
}
