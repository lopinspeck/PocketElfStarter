package main

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed all:frontend/dist
var assets embed.FS

func projectRoot() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	dir := filepath.Dir(exe)
	// Finder starts the executable inside the bundle, outside the project working directory.
	bundle := filepath.Dir(filepath.Dir(dir))
	if filepath.Ext(bundle) == ".app" && dir == filepath.Join(bundle, "Contents", "MacOS") {
		dir = filepath.Dir(bundle)
	}
	candidates := []string{dir}
	if filepath.Base(dir) == "bin" && filepath.Base(filepath.Dir(dir)) == "build" {
		candidates = append(candidates, filepath.Dir(filepath.Dir(dir)))
	}
	if wd, e := os.Getwd(); e == nil {
		candidates = append(candidates, wd)
	}
	for _, d := range candidates {
		if _, e := os.Stat(filepath.Join(d, "modules", "bank", "Panel.vue")); e == nil {
			return d, nil
		}
	}
	return "", fmt.Errorf("找不到專案，請先解壓縮整個 ZIP，在含 modules 資料夾的目錄啟動")
}

func main() {
	dir, err := projectRoot()
	if err != nil {
		log.Fatal(err)
	}
	if len(os.Args) == 2 && os.Args[1] == "--check" {
		for id := range stepLimits {
			if _, e := os.Stat(filepath.Join(dir, "modules", id, "Panel.vue")); e != nil {
				log.Fatal(e)
			}
			if _, e := inspectFolder(filepath.Join(dir, "materials", id), id); e != nil {
				log.Fatal(e)
			}
		}
		if _, e := assets.ReadFile("frontend/dist/index.html"); e != nil {
			log.Fatal(e)
		}
		return
	}
	app := &App{dir: dir}
	// A local launcher can hand over a single session through a pipe, never through argv.
	if len(os.Args) == 2 && os.Args[1] == "--line-stdin" {
		var credentials struct{ Token, User string }
		if err := json.NewDecoder(io.LimitReader(os.Stdin, 8192)).Decode(&credentials); err != nil {
			log.Fatal("無法讀取 Line@ 連線資料。")
		}
		if _, err := app.LineConnect(credentials.Token, credentials.User); err != nil {
			log.Fatal(err)
		}
	}
	err = wails.Run(&options.App{
		Title: "百寶袋小精靈　·　學員開發版", Width: 1420, Height: 935, MinWidth: 945, MinHeight: 650,
		BackgroundColour: options.NewRGB(247, 248, 253),
		Windows:          &windows.Options{Theme: windows.Light, IsZoomControlEnabled: true},
		AssetServer:      &assetserver.Options{Assets: assets},
		OnStartup:        func(c context.Context) { app.ctx = c; app.db, app.initErr = openDB(dir) },
		OnShutdown: func(context.Context) {
			if app.db != nil {
				app.db.Close()
			}
		},
		Bind: []interface{}{app},
	})
	if err != nil {
		log.Fatal(err)
	}
}

// The UI sends only a module ID. Paths come from the native chooser or the course directory.
func (a *App) PickFolder(id string) (*FolderPreview, error) {
	if !valid(id) {
		return nil, errModule
	}
	dir, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "選擇教材或模組資料夾", DefaultDirectory: filepath.Join(a.dir, "materials"),
	})
	if err != nil {
		return nil, err
	}
	if dir == "" {
		return nil, nil
	}
	f, err := inspectFolder(dir, id)
	return &f, err
}

func (a *App) UseKit(id string) (FolderPreview, error) {
	if !valid(id) {
		return FolderPreview{}, errModule
	}
	return inspectFolder(filepath.Join(a.dir, "materials", id), id)
}
func (a *App) Copy(text string) error {
	return runtime.ClipboardSetText(a.ctx, text)
}
