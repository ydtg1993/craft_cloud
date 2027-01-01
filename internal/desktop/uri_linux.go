//go:build linux && !android && !gtk3 && !server

package desktop

import (
	"sync"
	"sync/atomic"

	"github.com/ebitengine/purego"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// GtkUriLauncher (GTK 4.10+) passes the originating window to the desktop.
// Use one callback for the lifetime of the process, not one per click.
var gtkURL = sync.OnceValue(func() func(uintptr, string) <-chan bool {
	lib, err := purego.Dlopen("libgtk-4.so.1", purego.RTLD_LAZY|purego.RTLD_LOCAL)
	if err != nil {
		return nil
	}
	if _, err := purego.Dlsym(lib, "gtk_uri_launcher_new"); err != nil {
		purego.Dlclose(lib)
		return nil
	}
	var create func(string) uintptr
	var launchURI func(uintptr, uintptr, uintptr, uintptr, uintptr)
	var finish func(uintptr, uintptr, uintptr) int32
	var unref func(uintptr)
	purego.RegisterLibFunc(&create, lib, "gtk_uri_launcher_new")
	purego.RegisterLibFunc(&launchURI, lib, "gtk_uri_launcher_launch")
	purego.RegisterLibFunc(&finish, lib, "gtk_uri_launcher_launch_finish")
	purego.RegisterLibFunc(&unref, lib, "g_object_unref")

	var sequence atomic.Uintptr
	var pending sync.Map
	callback := purego.NewCallback(func(source, result, id uintptr) uintptr {
		ok := finish(source, result, 0) != 0
		if ch, found := pending.LoadAndDelete(id); found {
			ch.(chan bool) <- ok
		}
		return 0
	})
	return func(parent uintptr, target string) <-chan bool {
		uri := create(target)
		defer unref(uri)
		id := sequence.Add(1)
		done := make(chan bool, 1)
		pending.Store(id, done)
		launchURI(uri, parent, 0, callback, id)
		return done
	}
})

func launchFromWindow(app *application.App, target string) <-chan bool {
	return application.InvokeSyncWithResult(func() <-chan bool {
		win := app.Window.Current()
		launchURI := gtkURL()
		if win == nil || launchURI == nil {
			return nil
		}
		if parent := win.NativeWindow(); parent != nil {
			return launchURI(uintptr(parent), target)
		}
		return nil
	})
}
