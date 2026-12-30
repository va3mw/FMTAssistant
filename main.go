package main

import (
	"context"
	"embed"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"

	"github.com/va3mw/FMTAssistant/internal/logx"
	"github.com/va3mw/FMTAssistant/internal/wailssetup"
	"github.com/va3mw/FMTAssistant/internal/winsetup"
)

//go:embed all:frontend/dist
var assets embed.FS

const version = "0.3.9"

func main() {
	winsetup.Startup() // must be first: this may be the elevated installer
	l := logx.New(filepath.Join(appDataDir(), "logs"))
	l.Log(logx.Info, "app", "FMT Assistant %s starting", version)

	app := NewApp(l)
	setup := &wailssetup.Setup{
		Program: winsetup.Program{Name: "FMTAssistant", Desc: "ARRL Frequency Measuring Test helper"},
		Warning: "Don't do this during a run.",
		Log:     func(msg string) { l.Log(logx.Info, "app", "%s", msg) },
	}
	lock := &options.SingleInstanceLock{UniqueId: "va3mw-fmtassistant-1"}
	if os.Getenv("FMTASSISTANT_NO_LOCK") != "" { // development: run beside an installed copy
		lock = nil
	}
	err := wails.Run(&options.App{
		Title:     "FMT Assistant " + version,
		Width:     1280,
		Height:    900,
		MinWidth:  980,
		MinHeight: 640,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 245, G: 246, B: 248, A: 1},
		OnStartup: func(ctx context.Context) {
			setup.Ctx = ctx
			app.startup(ctx)
		},
		OnShutdown:         app.shutdown,
		Bind:               []interface{}{app, setup},
		SingleInstanceLock: lock,
		Windows:            &windows.Options{},
	})
	if err != nil {
		l.Log(logx.Error, "app", "wails: %v", err)
	}
}
