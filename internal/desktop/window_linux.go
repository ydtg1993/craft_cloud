//go:build linux && !android && !gtk3 && !server

package desktop

import (
	"log"
	"sync"

	"github.com/ebitengine/purego"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// Only the main window gets the class. Leave native dialogs and snapped edges
// to GTK, and keep the existing system title bar and its window controls.
const windowCSS = `
window.csd.craftcloud:not(.maximized):not(.fullscreen):not(.tiled):not(.tiled-top):not(.tiled-right):not(.tiled-bottom):not(.tiled-left) {
	border-radius: 15px;
}
window.csd.craftcloud-dark headerbar.default-decoration {
	background: #414963;
	color: #faf8ff;
	border-color: #30374e;
}
window.csd.craftcloud-dark headerbar.default-decoration .title,
window.csd.craftcloud-dark headerbar.default-decoration windowcontrols button {
	color: #faf8ff;
	text-shadow: none;
}
window.csd.craftcloud-dark headerbar.default-decoration windowcontrols button > image {
	background: rgba(255,255,255,0.13);
	color: #faf8ff;
}
window.csd.craftcloud-dark headerbar.default-decoration windowcontrols button:hover > image {
	background: rgba(255,255,255,0.3);
}
window.csd.craftcloud-dark headerbar.default-decoration windowcontrols button.close:hover > image {
	background: #ffaca5;
	color: #202135;
}`

func ConfigureWindow(app *application.App, win *application.WebviewWindow) {
	// The initial theme event and WebKit's load notification can arrive in either order.
	var install sync.Once
	update := func(dark *bool) {
		application.InvokeSync(func() {
			window := uintptr(win.NativeWindow())
			if window == 0 {
				return
			}
			lib, err := purego.Dlopen("libgtk-4.so.1", purego.RTLD_LAZY|purego.RTLD_LOCAL)
			if err != nil {
				log.Print("window style: ", err)
				return
			}
			defer purego.Dlclose(lib)
			var add, remove func(uintptr, string)
			purego.RegisterLibFunc(&add, lib, "gtk_widget_add_css_class")
			purego.RegisterLibFunc(&remove, lib, "gtk_widget_remove_css_class")
			install.Do(func() {
				installWindowCSS(lib, window)
				add(window, "craftcloud")
			})
			if dark != nil {
				if *dark {
					add(window, "craftcloud-dark")
				} else {
					remove(window, "craftcloud-dark")
				}
			}
		})
	}
	win.OnWindowEvent(events.Linux.WindowLoadFinished, func(*application.WindowEvent) { update(nil) })
	app.Event.On("craftcloud:dark", func(event *application.CustomEvent) {
		if enabled, ok := event.Data.(bool); ok {
			update(&enabled)
		}
	})
}

func installWindowCSS(lib, window uintptr) {
	var display func(uintptr) uintptr
	var providerNew func() uintptr
	var loadCSS func(uintptr, string, int)
	var addProvider func(uintptr, uintptr, uint32)
	var unref func(uintptr)
	purego.RegisterLibFunc(&display, lib, "gtk_widget_get_display")
	purego.RegisterLibFunc(&providerNew, lib, "gtk_css_provider_new")
	purego.RegisterLibFunc(&loadCSS, lib, "gtk_css_provider_load_from_data")
	purego.RegisterLibFunc(&addProvider, lib, "gtk_style_context_add_provider_for_display")
	purego.RegisterLibFunc(&unref, lib, "g_object_unref")

	const applicationPriority = 600
	provider := providerNew()
	defer unref(provider)
	loadCSS(provider, windowCSS, len(windowCSS))
	addProvider(display(window), provider, applicationPriority)
}
