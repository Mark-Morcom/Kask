package main

import (
	"embed"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"thoughtcompass/internal/db"
	"thoughtcompass/internal/tasks"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed VERSION
var version string

// Version returns the application version (embedded at build time).
func (s *TaskService) Version() string { return strings.TrimSpace(version) }

// dataDir resolves the per-OS application data directory.
func dataDir() (string, error) {
	var base string
	switch runtime.GOOS {
	case "windows":
		base = os.Getenv("APPDATA")
	case "darwin":
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		base = filepath.Join(home, "Library", "Application Support")
	default:
		base = os.Getenv("XDG_DATA_HOME")
		if base == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", err
			}
			base = filepath.Join(home, ".local", "share")
		}
	}
	name := "TaskManager"
	if runtime.GOOS == "linux" {
		name = "taskmanager"
	}
	return filepath.Join(base, name), nil
}

func main() {
	dir, err := dataDir()
	if err != nil {
		log.Fatal(err)
	}
	database, err := db.Open(filepath.Join(dir, "tasks.db"))
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer database.Close()

	svc := tasks.NewService(database)
	taskSvc := NewTaskService(svc)

	app := application.New(application.Options{
		Name:        "ThoughtCompass",
		Description: "Hierarchical task manager",
		Services: []application.Service{
			application.NewService(taskSvc),
			application.NewService(notifications.New()),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
		Linux: application.LinuxOptions{
			// Must match the flatpak app-id so WebKit's sandboxed web
			// process may own its a11y bus name.
			ApplicationID: "com.guavatree.thoughtcompass",
		},
	})

	// Backup service needs the app handle for dialogs.
	app.RegisterService(application.NewService(NewBackupService(database, app)))

	win := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:         "ThoughtCompass",
		Width:         1100,
		Height:        720,
		MinWidth:      640,
		MinHeight:     480,
		URL:           "/",
		BackgroundColour: application.NewRGB(250, 250, 248),
	})
	taskSvc.window = win

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
