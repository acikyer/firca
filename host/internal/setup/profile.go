package setup

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// locationUnpacked is how Chromium marks an extension loaded from a folder.
const locationUnpacked = 4

var fircaNames = regexp.MustCompile(`(?i)^(f[ıi]rça|firca)$`)

// extState says what a browser already has of Firca.
type extState struct {
	LoadedPath string
	Loaded     bool
	OldFirca   bool
}

type prefsFile struct {
	Extensions struct {
		Settings map[string]struct {
			Path     string `json:"path"`
			Location int    `json:"location"`
		} `json:"settings"`
	} `json:"extensions"`
}

// readExtState scans every profile of a user data directory for Firca.
func readExtState(userDataDir, extensionID string) extState {
	var state extState
	profiles, err := filepath.Glob(filepath.Join(userDataDir, "*", "Secure Preferences"))
	if err != nil {
		return state
	}
	more, err := filepath.Glob(filepath.Join(userDataDir, "*", "Preferences"))
	if err != nil {
		return state
	}
	for _, file := range append(profiles, more...) {
		mergeState(&state, file, extensionID)
	}
	return state
}

func mergeState(state *extState, file, extensionID string) {
	raw, err := os.ReadFile(file) //nolint:gosec // a browser profile file found by glob under the user data directory
	if err != nil {
		return
	}
	var prefs prefsFile
	if json.Unmarshal(raw, &prefs) != nil {
		return
	}
	for id, entry := range prefs.Extensions.Settings {
		switch {
		case id == extensionID:
			state.Loaded = true
			state.LoadedPath = entry.Path
		case entry.Location == locationUnpacked && isFircaFolder(entry.Path):
			state.OldFirca = true
		}
	}
}

// isFircaFolder reports whether an unpacked extension folder holds a manifest named Firca.
func isFircaFolder(dir string) bool {
	if dir == "" {
		return false
	}
	raw, err := os.ReadFile(filepath.Join(dir, "manifest.json")) //nolint:gosec // folder comes from the browser's own profile
	if err != nil {
		return false
	}
	var manifest struct {
		Name          string `json:"name"`
		DefaultLocale string `json:"default_locale"`
	}
	if json.Unmarshal(raw, &manifest) != nil {
		return false
	}
	name := manifest.Name
	if key, ok := strings.CutPrefix(name, "__MSG_"); ok {
		name = localizedName(dir, manifest.DefaultLocale, strings.TrimSuffix(key, "__"))
	}
	return fircaNames.MatchString(name)
}

func localizedName(dir, locale, key string) string {
	raw, err := os.ReadFile(filepath.Join(dir, "_locales", locale, "messages.json")) //nolint:gosec // same extension folder
	if err != nil {
		return ""
	}
	var messages map[string]struct {
		Message string `json:"message"`
	}
	if json.Unmarshal(raw, &messages) != nil {
		return ""
	}
	return messages[key].Message
}
