package cmd

import (
	"fmt"
	"focus/internal/db"
	"os"

	"github.com/iancoleman/strcase"
	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/spf13/cobra"
)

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

	fmt.Println("Project added successfully: ", slug)
}

func loadDb() db.DB {
	database, err := db.Load()
	if err != nil {
		fmt.Println("Failed to load DB", err)
		os.Exit(1)
	}

	return database
}

func ProjectList(cmd *cobra.Command, args []string) {
	// load DB
	database := loadDb()

	// show a table with slug, status, nextTask
	t := table.NewWriter()
	t.SetOutputMirror(os.Stdout)
	t.AppendHeader(table.Row{"SLUG", "NAME", "STATUS", "NEXT TASK"})
	for key, value := range database.Projects {
		Slug, Name, Status, NextTask := key, value.Name, value.Status, value.NextTask
		t.AppendRow(table.Row{Slug, Name, Status, NextTask})
	}
	t.Render()
}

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

func ProjectNext(cmd *cobra.Command, args []string) {
	// retrieve project slug and task
	projectSlug, task := args[0], args[1]

	// load DB
	database := loadDb()

	// find proejct in DB.projects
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
