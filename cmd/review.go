package cmd

import (
	"os"

	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/spf13/cobra"
)

var reviewCmd = &cobra.Command{
	Use:   "review",
	Short: "Review your focus tasks",
	Run: func(cmd *cobra.Command, args []string) {
		database := loadDb()

		t := table.NewWriter()
		t.SetOutputMirror(os.Stdout)
		t.AppendHeader(table.Row{"DATE", "PROJECT", "TASK", "STATUS"})

		for _, log := range database.History {
			t.AppendRow(table.Row{log.Date, log.ProjectId, log.Task, log.Status})
		}

		t.Render()
	},
}

func init() {
	rootCmd.AddCommand(reviewCmd)
}
