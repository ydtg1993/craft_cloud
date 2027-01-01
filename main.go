package main

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"log"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"craftcloud/internal/desktop"
	"craftcloud/internal/drive"
	"craftcloud/internal/ffmpeg"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed frontend/public/cc.png
var icon []byte

type dailyLog struct {
	dir string
	mu  sync.Mutex
	day string
}

func (l *dailyLog) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	t := time.Now()
	day := t.Format("2006-01-02")
	if l.day != day {
		files, _ := filepath.Glob(filepath.Join(l.dir, "????-??-??.log"))
		for _, file := range files {
			if filepath.Base(file) < t.AddDate(0, 0, -6).Format("2006-01-02")+".log" {
				os.Remove(file)
			}
		}
		l.day = day
	}
	f, e := os.OpenFile(filepath.Join(l.dir, day+".log"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if e != nil {
		return 0, e
	}
	defer f.Close()
	return f.Write(p)
}

var version = "dev"

func profileDir(config string) string {
	if override := os.Getenv("CRAFTCLOUD_HOME"); override != "" {
		return override
	}
	// Existing Go preview installs keep the same index, pending transfers and vault.
	legacy := filepath.Join(config, "CraftCloud-v2")
	if _, err := os.Stat(filepath.Join(legacy, "accounts.json")); err == nil {
		return legacy
	}
	return filepath.Join(config, "CraftCloud-v3")
}

func main() {
	if len(os.Args) == 2 {
		switch os.Args[1] {
		case "--version":
			fmt.Println("CraftCloud", version)
			return
		case "--check-ffmpeg":
			if !ffmpeg.Available() {
				os.Exit(1)
			}
			return
		case "--install-ffmpeg":
			if err := ffmpeg.Install(context.Background()); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			return
		}
	}
	base, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}
	base = profileDir(base)
	if err = os.MkdirAll(filepath.Join(base, "logs"), 0700); err != nil {
		log.Fatal(err)
	}
	log.SetOutput(&dailyLog{dir: filepath.Join(base, "logs")})
	b := newBridge(base)
	static, _ := fs.Sub(assets, "frontend/dist")
	var win *application.WebviewWindow
	show := func() {
		if win != nil {
			b.hide(false)
			win.Show()
			win.UnMinimise()
			win.Focus()
		}
	}
	app := application.New(application.Options{
		Name: "CraftCloud", Icon: icon, LogLevel: slog.LevelError,
		Linux: application.LinuxOptions{ApplicationID: "cc.craftcloud.desktop.v3"},
		// Preserve the single-instance lock across upgrades when both versions use the same data.
		SingleInstance: &application.SingleInstanceOptions{UniqueID: "cc.craftcloud.desktop.v2", OnSecondInstanceLaunch: func(application.SecondInstanceData) { show() }},
		Services:       []application.Service{application.NewService(b)},
		Assets: application.AssetOptions{Handler: application.BundledAssetFileServer(static), DisableLogging: true, Middleware: func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/media" {
					b.media(w, r)
					return
				}
				next.ServeHTTP(w, r)
			})
		}},
		OnShutdown: func() { b.switchMu.Lock(); defer b.switchMu.Unlock(); b.stop(); log.Print("shutdown") },
	})
	b.app = app
	win = app.Window.NewWithOptions(application.WebviewWindowOptions{Title: "CraftCloud", Width: 1200, Height: 800, MinWidth: 860, MinHeight: 620, URL: "/", EnableFileDrop: true, BackgroundColour: application.NewRGB(250, 248, 241)})
	desktop.ConfigureWindow(app, win)
	tray := app.SystemTray.New()
	tray.SetIcon(icon).SetTooltip("CraftCloud")
	menu := app.NewMenu()
	menu.Add("CraftCloud").OnClick(func(*application.Context) { show() })
	menu.AddSeparator()
	menu.Add("退出 / Quit").OnClick(func(*application.Context) { app.Quit() })
	tray.SetMenu(menu)
	tray.OnDoubleClick(show)
	win.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) { e.Cancel(); b.hide(true); win.Hide() })
	win.OnWindowEvent(events.Common.WindowFilesDropped, func(e *application.WindowEvent) { app.Event.Emit("files-dropped", e.Context().DroppedFiles()) })
	if id := b.accounts.Active; id != "" {
		_ = b.change("switch", drive.Request{ID: id})
	}
	log.Print("desktop started")
	if err = app.Run(); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}
