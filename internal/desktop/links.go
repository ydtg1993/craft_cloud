package desktop

import (
	"errors"
	"os/exec"
	"runtime"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// OpenURL receives only targets constructed by the bridge.
func OpenURL(app *application.App, target string) error {
	if runtime.GOOS != "linux" {
		return app.Browser.OpenURL(target)
	}
	if done := launchFromWindow(app, target); done != nil {
		// Wait off the GTK thread. Respect a dismissed system dialog.
		if !<-done {
			return errors.New("未能打开浏览器")
		}
		return nil
	}
	return openWithCommands(target)
}

func openWithCommands(target string) error {
	// Wails returns as soon as xdg-open starts, even when it then exits
	// without launching a browser. Try GIO if the first launcher fails.
	if err := launch("xdg-open", target); err != nil {
		if fallback := launch("gio", "open", target); fallback != nil {
			return errors.Join(err, fallback)
		}
	}
	return nil
}

func launch(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	if err := cmd.Start(); err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		return err
	case <-time.After(4 * time.Second):
		// Some launchers stay alive for the whole browser session. Avoid
		// opening another tab or terminating a running browser.
		return nil
	}
}
