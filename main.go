package main

import (
	"embed"
	"flag"
	"io/fs"
	"log"
	"path/filepath"

	"github.com/Revien/RevNotes-Desktop/notes"
	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:dist
var embedded embed.FS

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	directory := flag.String("notes-dir", "", "absolute path to an alternate notes directory for testing")
	flag.Parse()
	if *directory == "" {
		path, err := notes.DefaultPath()
		if err != nil {
			return err
		}
		*directory = path
	} else if !filepath.IsAbs(*directory) {
		return &fs.PathError{Op: "open notes directory (expected absolute path)", Path: *directory, Err: fs.ErrInvalid}
	}
	store, err := notes.NewStore(*directory)
	if err != nil {
		return err
	}
	defer notes.Close(store)
	assets, err := fs.Sub(embedded, "dist")
	if err != nil {
		return err
	}
	app := application.New(application.Options{
		Name:     "RevNotes",
		Assets:   application.AssetOptions{Handler: application.BundledAssetFileServer(assets)},
		Services: []application.Service{application.NewService(store)},
	})
	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: "RevNotes", Width: 1200, Height: 860, MinWidth: 550, MinHeight: 700,
	})
	return app.Run()
}
