//go:build !linux || android || gtk3 || server

package desktop

import "github.com/wailsapp/wails/v3/pkg/application"

// These platforms use the system window frame.
func ConfigureWindow(*application.App, *application.WebviewWindow) {}

func launchFromWindow(*application.App, string) <-chan bool { return nil }
