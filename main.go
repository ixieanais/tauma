package main

import (
	"embed"
	"log"

	"tauma/backend/services/cloud"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	url := "http://localhost:8924"
	folderService := cloud.NewFolderService(url)
	noteService := cloud.NewNoteService(url)

	app := application.New(application.Options{
		Name:        "tauma",
		Description: "Note-Taking App",
		Services: []application.Service{
			application.NewService(folderService),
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
		URL: "/",
	})

	err := app.Run()
	if err != nil {
		log.Fatal(err)
	}
}
