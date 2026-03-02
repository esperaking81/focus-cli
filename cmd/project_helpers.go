package cmd

import (
	"fmt"
	"focus/internal/db"
	"os"

	"github.com/iancoleman/strcase"
	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/manifoldco/promptui"
	"github.com/spf13/cobra"
)

// commands
func ProjectPriority(cmd *cobra.Command, args []string) error {
	slug := args[0]

	priority, err := cmd.Flags().GetInt("priority")
	if err != nil {
		return err
	}

	database := loadDb()

	project, ok := database.Projects[slug]
	if !ok {
		return fmt.Errorf("project not found: %s", slug)
	}

	project.Priority = priority
	database.Projects[slug] = project

	db.Save(database)

	fmt.Println("✔︎", slug, "→", priority)

	return nil
}

func ProjectAdd(cmd *cobra.Command, args []string) {
	projectName := args[0]
	if projectName == "" {
	}

	// load DB
	database, err := db.Load()
	if err != nil {
		fmt.Println("Failed to load DB", err)
		os.Exit(1)
	}

	// generate slug from project name
	slug := strcase.ToKebab(projectName)

	// check if project already exists
	_, ok := database.Projects[slug]
	if ok {
		fmt.Println("Project already exists.")
		os.Exit(1)
	}

	// create project with status active
	project := db.Project{Name: projectName, Slug: slug, NextTask: "", Status: db.ProjectStatusActive}

	// add to DB.projects[slug]
	database.Projects[slug] = project

	// save DB
	err = db.Save(database)
	if err != nil {
		fmt.Println("Failed to save DB", err)
		os.Exit(1)
	}

	fmt.Println("✔︎ Project added successfully: ", slug)
}

func ProjectList(cmd *cobra.Command, args []string) {
	// load DB
	database := loadDb()

	// show a table with slug, status, nextTask
	t := table.NewWriter()
	t.SetOutputMirror(os.Stdout)
	t.AppendHeader(table.Row{"SLUG", "PRIORITY", "NAME", "STATUS", "NEXT TASK"})
	for key, value := range database.Projects {
		slug, priority, name, status, nextTask := key, value.Priority, value.Name, value.Status, value.NextTask
		t.AppendRow(table.Row{slug, priority, name, status, nextTask})
	}
	t.Render()
}

func ProjectNext(cmd *cobra.Command, args []string) {
	// retrieve project slug and task
	projectSlug := args[0]

	var task string
	if len(args) > 1 {
		task = args[1]
	} else {
		prompt := promptui.Prompt{
			Label: fmt.Sprintf("What's next for %s?", projectSlug),
		}
		result, err := prompt.Run()
		if err != nil {
			fmt.Println("❌ Error gettting focus task:", err)
			return
		}

		task = result
	}

	// load DB
	database := loadDb()

	// find project in DB.projects
	project, ok := database.Projects[projectSlug]
	if !ok {
		fmt.Println("Project not found.")
		os.Exit(1)
	}

	// write task to project.nextTask
	project.NextTask = task
	database.Projects[projectSlug] = project

	// save DB
	err := db.Save(database)
	if err != nil {
		fmt.Println("Failed to save DB", err)
		os.Exit(1)
	}

	fmt.Println("✔︎", projectSlug, "→", task)
}

func ProjectPause(cmd *cobra.Command, args []string) {
	projectSlug := args[0]
	newStatus := db.ProjectStatusPaused

	err := updateProjectStatus(projectSlug, newStatus)
	if err != nil {
		fmt.Println("Failed to pause project:", err)
	}

	fmt.Println("✔︎", projectSlug, "→", newStatus)
}

func ProjectArchive(cmd *cobra.Command, args []string) {
	projectSlug := args[0]
	newStatus := db.ProjectStatusArchived

	err := updateProjectStatus(projectSlug, newStatus)
	if err != nil {
		fmt.Println("Failed to archive project:", err)
	}

	fmt.Println("✔︎", projectSlug, "→", newStatus)
}

func ProjectDelete(cmd *cobra.Command, args []string) {
	projectSlug := args[0]

	database := loadDb()

	_, ok := database.Projects[projectSlug]
	if !ok {
		fmt.Println("Project not found:", projectSlug)
		os.Exit(1)
	}

	delete(database.Projects, projectSlug)

	err := db.Save(database)
	if err != nil {
		fmt.Println("Failed to save DB", err)
		os.Exit(1)
	}

	fmt.Println("Project deleted:", projectSlug)
}

// end commands

// utility functions
func updateProjectStatus(slug string, status db.ProjectStatus) error {
	database := loadDb()
	project, ok := database.Projects[slug]
	if !ok {
		return fmt.Errorf("project not found: %s", slug)
	}
	project.Status = status
	database.Projects[slug] = project
	return db.Save(database)
}
