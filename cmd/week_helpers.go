package cmd

import (
	"fmt"
	"focus/internal/db"

	"github.com/manifoldco/promptui"
	"github.com/spf13/cobra"
)

func SetupWeek(cmd *cobra.Command, args []string) {
	// load DB
	database := loadDb()

	// retrieve slugs
	slugs := []string{}
	projects := database.Projects
	for slug, project := range projects {
		if project.Status == db.ProjectStatusActive {
			slugs = append(slugs, slug)
		}
	}
	slugs = append(slugs, "(none)")

	days := []string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday"}

	if database.Week == nil {
		database.Week = db.Week{}
	}

	for _, day := range days {
		prompt := promptui.Select{
			Label: fmt.Sprintf("What project for %s?", day),
			Items: slugs,
		}

		_, result, err := prompt.Run()
		if err != nil {
			fmt.Println("Failed to select project:", err)
			continue
		}

		if result != "(none)" {
			database.Week[day] = result
		}
	}

	err := db.Save(database)
	if err != nil {
		fmt.Println("Failed to save DB", err)
	}
}
