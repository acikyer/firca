package setup

import (
	"path/filepath"

	"github.com/acikyer/firca/host/internal/browsers"
	"github.com/acikyer/firca/host/internal/install"
)

// guide runs the manual step Chrome cannot skip: clipboard, browser page and the short instructions.
func guide(env Env, p *printer, extPath string, selected []browsers.Browser) {
	primary := pickPrimary(env.DefaultBrowser(), selected)
	state := readExtState(primary.UserDataDir(env.GOOS, env.Dirs), install.ExtensionID)
	for _, b := range selected {
		if readExtState(b.UserDataDir(env.GOOS, env.Dirs), install.ExtensionID).OldFirca {
			p.say("old_firca", b.Name)
		}
	}
	switch {
	case state.Loaded && sameDir(state.LoadedPath, extPath):
		p.say("step_reload", primary.Name, primary.ExtensionsURL)
	case state.Loaded:
		p.say("step_moved", primary.Name, state.LoadedPath)
		copyPath(env, p, extPath)
	default:
		p.say("step_title")
		p.say("step_1")
		p.say("step_2")
		p.say(pasteStep(env.GOOS))
		copyPath(env, p, extPath)
	}
	if err := env.OpenPage(primary, primary.ExtensionsURL); err != nil {
		p.say("step_open_failed", primary.ExtensionsURL)
		p.line(err.Error())
	} else {
		p.say("step_open", primary.Name, primary.ExtensionsURL)
	}
	for _, b := range selected {
		if b.ID != primary.ID {
			p.say("step_other", b.Name, b.ExtensionsURL)
		}
	}
}

func copyPath(env Env, p *printer, extPath string) {
	if err := env.Clipboard(extPath); err != nil {
		p.say("step_folder_copy", extPath)
		p.line(message(env.Lang, "clip_failed") + ": " + err.Error())
		return
	}
	p.say("step_folder", extPath)
}

// pickPrimary prefers the system default browser, then Chrome, then the first selected one.
func pickPrimary(defaultID string, selected []browsers.Browser) browsers.Browser {
	for _, id := range []string{defaultID, "chrome"} {
		for _, b := range selected {
			if b.ID == id {
				return b
			}
		}
	}
	return selected[0]
}

func sameDir(a, b string) bool { return a != "" && filepath.Clean(a) == filepath.Clean(b) }

// pasteStep names the file dialog's own way to type a path: macOS and GTK hide it behind a shortcut.
func pasteStep(goos string) string {
	switch goos {
	case "darwin", "linux":
		return "step_3_" + goos
	}
	return "step_3"
}
