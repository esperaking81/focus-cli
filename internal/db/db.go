package db

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
)

const (
	DB_FILE_NAME = "db.json"
)

const (
	ProjectStatusActive   ProjectStatus = "active"
	ProjectStatusArchived ProjectStatus = "archived"
	ProjectStatusPaused   ProjectStatus = "paused"
)

type ProjectStatus string

type Project struct {
	Name     string        `json:"name"`
	Slug     string        `json:"slug"`
	NextTask string        `json:"nextTask"`
	Status   ProjectStatus `json:"status"`
	Priority int           `json:"priority"`
}

type Today struct {
	ProjectId string `json:"projectId"`
	Task      string `json:"task"`
}

type ProjectLog struct {
	ProjectId string `json:"projectId"`
	Task      string `json:"task"`
	Date      string `json:"date"`
	Status    string `json:"status"` // "done" or "skipped"
	Reason    string `json:"reason"`
}

type DB struct {
	Projects map[string]Project `json:"projects"`
	Today    Today              `json:"today"`
	History  []ProjectLog       `json:"history"`
}

func FilePath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(homeDir, ".focus", DB_FILE_NAME), nil
}

func Load() (DB, error) {
	filePath, err := FilePath()
	if err != nil {
		return DB{}, err
	}

	byteValue, err := os.ReadFile(filePath)
	if err != nil {
		return DB{Projects: map[string]Project{}, History: []ProjectLog{}}, nil
	}

	var db DB
	err = json.Unmarshal(byteValue, &db)
	if err != nil {
		return DB{}, err
	}

	return db, nil
}

func Save(db DB) error {
	filePath, err := FilePath()
	if err != nil {
		return err
	}

	jsonData, err := json.MarshalIndent(db, "", "  ")
	if err != nil {
		return err
	}

	err = os.MkdirAll(filepath.Dir(filePath), 0755)
	if err != nil {
		return err
	}

	f, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer f.Close()

	w := bufio.NewWriter(f)
	w.Write(jsonData)
	w.Flush()

	return nil
}
