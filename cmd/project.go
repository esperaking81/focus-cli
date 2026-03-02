package cmd

import (
	"github.com/spf13/cobra"
)

var projectCmd = &cobra.Command{
	Use:   "project",
	Short: "Manage projects",
}

var proejectAddCmd = &cobra.Command{
	Use:   "add [project_name]",
	Short: "Add a new project",
	Args:  cobra.ExactArgs(1),
	Run:   ProjectAdd,
}

var projectListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all projects",
	Run:   ProjectList,
}

var projectNextCmd = &cobra.Command{
	Use:   "next [project_slug] [task]",
	Short: "Set the next task for a project",
	Args:  cobra.ExactArgs(1),
	Run:   ProjectNext,
}

var projectPauseCmd = &cobra.Command{
	Use:   "pause [project_slug]",
	Short: "Pause a project",
	Args:  cobra.ExactArgs(1),
	Run:   ProjectPause,
}

var projectArchiveCmd = &cobra.Command{
	Use:   "archive [project_slug]",
	Short: "Archive a project",
	Args:  cobra.ExactArgs(1),
	Run:   ProjectArchive,
}

var projectDeleteCmd = &cobra.Command{
	Use:   "delete [project_slug]",
	Short: "Delete a project",
	Args:  cobra.ExactArgs(1),
	Run:   ProjectDelete,
}

var projectPriorityCmd = &cobra.Command{
	Use:   "priority [project_slug]",
	Short: "Manage project priorities",
	Args:  cobra.ExactArgs(1),
	RunE:  ProjectPriority,
}

func init() {
	rootCmd.AddCommand(projectCmd)

	projectPriorityCmd.Flags().IntP("priority", "p", 0, "Priority of the project")

	projectCmd.AddCommand(proejectAddCmd)
	projectCmd.AddCommand(projectListCmd)
	projectCmd.AddCommand(projectNextCmd)
	projectCmd.AddCommand(projectPauseCmd)
	projectCmd.AddCommand(projectDeleteCmd)
	projectCmd.AddCommand(projectArchiveCmd)
	projectCmd.AddCommand(projectPriorityCmd)
}
