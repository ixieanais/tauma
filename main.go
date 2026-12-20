package main

import (
	"embed"
	"errors"
	"log"
	"os"
	"path/filepath"

	"tauma/backend/services/cloud"
	"tauma/backend/services/system"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	fileService := system.NewFileService()
	directoryService := system.NewDirectoryService()

	dir, err := os.UserConfigDir()
	if err != nil {
		panic(err)
	}

	taumaPath := filepath.Join(dir, "tauma")
	configPath := filepath.Join(taumaPath, "config.json")

	if err := directoryService.Make(taumaPath); err != nil {
		panic(err)
	}

	configService := system.NewConfigService(configPath, fileService)

	if err := configService.Create(); err != nil {
		if !errors.Is(err, os.ErrExist) {
			panic(err)
		}
	}

	vaultService := system.NewVaultService(configService)

	healthService := cloud.NewHealthService()
	noteService := cloud.NewNoteService()

	app := application.New(application.Options{
		Name:        "tauma",
		Description: "Note-Taking App",
		Services: []application.Service{
			application.NewService(vaultService),
			application.NewService(healthService),
			application.NewService(noteService),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:     "tauma",
		Width:     1280,
		Height:    720,
		MinWidth:  800,
		MinHeight: 600,
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 50,
			Backdrop:                application.MacBackdropTranslucent,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
		URL:                "/",
		ZoomControlEnabled: true,
	})

	err = app.Run()
	if err != nil {
		log.Fatal(err)
	}
}
