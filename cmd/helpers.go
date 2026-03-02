package cmd

import (
	"fmt"
	"focus/internal/db"
	"math"
	"os"

	"github.com/manifoldco/promptui"
)

func loadDb() db.DB {
	database, err := db.Load()
	if err != nil {
		fmt.Println("Failed to load DB", err)
		os.Exit(1)
	}

	return database
}

func getActiveProjectsSlugs(database db.DB) []string {
	slugs := []string{}

	for slug, project := range database.Projects {
		if project.Status == db.ProjectStatusActive {
			slugs = append(slugs, slug)
		}
	}

	return slugs
}

func promptNextTask(projectSlug string) (string, error) {
	prompt := promptui.Prompt{
		Label: "What's the next task for " + projectSlug + "?",
	}

	task, err := prompt.Run()
	if err != nil {
		return "", err
	}

	return task, nil
}

func findNextMostImportantProject(database db.DB, currentFocusSlug string) (db.Project, error) {
	// lookup next most prioritized task
	var nextProjectSlug string = ""
	var lowestPriority int = math.MaxInt

	for _, project := range database.Projects {
		if project.Slug == currentFocusSlug {
			continue
		}

		if project.Status == db.ProjectStatusActive && project.Priority < lowestPriority {
			lowestPriority = project.Priority
			nextProjectSlug = project.Slug
		}
	}

	if nextProjectSlug == "" {
		return db.Project{}, fmt.Errorf("No next project found.")
	}

	return database.Projects[nextProjectSlug], nil
}
