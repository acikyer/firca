// Package browsers knows the Chromium browsers Firca can register its native host with.
package browsers

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Dirs are the user directories browser data locations derive from.
type Dirs struct {
	Home         string
	LocalAppData string
	// ConfigDir is os.UserConfigDir(); it only matters on Linux, where it honors XDG_CONFIG_HOME.
	ConfigDir string
	// DataHome is XDG_DATA_HOME or ~/.local/share; it only matters on Linux.
	DataHome string
}

// Browser describes one browser; an empty path field means the platform is not supported for it.
type Browser struct {
	ID            string
	Name          string
	ExtensionsURL string
	// WinRegistry is the HKCU key that lists native messaging hosts.
	WinRegistry string
	// WinData, MacData and LinuxData are user data directories relative to the platform base.
	WinData   string
	MacData   string
	LinuxData string
	// WinCommand, MacApp and LinuxBinary say how to launch the browser.
	WinCommand  string
	MacApp      string
	LinuxBinary string
	// WinProgID and LinuxDesktop identify the browser as the system default.
	WinProgID    string
	LinuxDesktop string
}

const hostsDir = "NativeMessagingHosts"

var known = []Browser{
	{
		ID: "chrome", Name: "Google Chrome", ExtensionsURL: "chrome://extensions",
		WinRegistry: `Software\Google\Chrome\` + hostsDir, WinData: `Google\Chrome\User Data`,
		MacData: "Google/Chrome", LinuxData: "google-chrome",
		WinCommand: "chrome", MacApp: "Google Chrome", LinuxBinary: "google-chrome",
		WinProgID: "ChromeHTML", LinuxDesktop: "google-chrome.desktop",
	},
	{
		ID: "chrome-beta", Name: "Google Chrome Beta", ExtensionsURL: "chrome://extensions",
		MacData: "Google/Chrome Beta", LinuxData: "google-chrome-beta",
		MacApp: "Google Chrome Beta", LinuxBinary: "google-chrome-beta", LinuxDesktop: "google-chrome-beta.desktop",
	},
	{
		ID: "chrome-canary", Name: "Google Chrome Canary", ExtensionsURL: "chrome://extensions",
		MacData: "Google/Chrome Canary", MacApp: "Google Chrome Canary",
	},
	{
		ID: "edge", Name: "Microsoft Edge", ExtensionsURL: "edge://extensions",
		WinRegistry: `Software\Microsoft\Edge\` + hostsDir, WinData: `Microsoft\Edge\User Data`,
		MacData: "Microsoft Edge", LinuxData: "microsoft-edge",
		WinCommand: "msedge", MacApp: "Microsoft Edge", LinuxBinary: "microsoft-edge",
		WinProgID: "MSEdgeHTM", LinuxDesktop: "microsoft-edge.desktop",
	},
	{
		ID: "brave", Name: "Brave", ExtensionsURL: "brave://extensions",
		WinRegistry: `Software\BraveSoftware\Brave-Browser\` + hostsDir, WinData: `BraveSoftware\Brave-Browser\User Data`,
		MacData: "BraveSoftware/Brave-Browser", LinuxData: "BraveSoftware/Brave-Browser",
		WinCommand: "brave", MacApp: "Brave Browser", LinuxBinary: "brave-browser",
		WinProgID: "BraveHTML", LinuxDesktop: "brave-browser.desktop",
	},
	{
		ID: "chromium", Name: "Chromium", ExtensionsURL: "chrome://extensions",
		WinRegistry: `Software\Chromium\` + hostsDir, WinData: `Chromium\User Data`,
		MacData: "Chromium", LinuxData: "chromium",
		MacApp: "Chromium", LinuxBinary: "chromium", LinuxDesktop: "chromium.desktop",
	},
	{
		ID: "vivaldi", Name: "Vivaldi", ExtensionsURL: "vivaldi://extensions",
		MacData: "Vivaldi", LinuxData: "vivaldi",
		MacApp: "Vivaldi", LinuxBinary: "vivaldi", LinuxDesktop: "vivaldi-stable.desktop",
	},
}

// All lists every known browser.
func All() []Browser { return append([]Browser(nil), known...) }

// Supports reports whether the browser has a native messaging location on goos.
func (b Browser) Supports(goos string) bool {
	switch goos {
	case "windows":
		return b.WinRegistry != ""
	case "darwin":
		return b.MacData != ""
	case "linux":
		return b.LinuxData != ""
	default:
		return false
	}
}

// UserDataDir is the browser's user data directory on goos, or "" when unsupported.
func (b Browser) UserDataDir(goos string, d Dirs) string {
	switch goos {
	case "windows":
		return joinIf(d.LocalAppData, strings.Split(b.WinData, `\`)...)
	case "darwin":
		return joinIf(d.Home, append([]string{"Library", "Application Support"}, strings.Split(b.MacData, "/")...)...)
	case "linux":
		return joinIf(d.ConfigDir, strings.Split(b.LinuxData, "/")...)
	default:
		return ""
	}
}

func joinIf(base string, parts ...string) string {
	if parts[len(parts)-1] == "" {
		return ""
	}
	if base == "" {
		return ""
	}
	return filepath.Join(append([]string{base}, parts...)...)
}

// Installed lists browsers that support goos and whose user data directory exists.
func Installed(goos string, d Dirs, exists func(path string) bool) []Browser {
	var found []Browser
	for _, b := range known {
		if dir := b.UserDataDir(goos, d); dir != "" && exists(dir) {
			found = append(found, b)
		}
	}
	return found
}

// Select resolves a --browser value: "all" means installed, otherwise a comma separated list of IDs.
func Select(spec string, installed []Browser) ([]Browser, error) {
	if spec == "" || spec == "all" {
		return installed, nil
	}
	var picked []Browser
	for _, id := range strings.Split(spec, ",") {
		b, ok := Find(strings.TrimSpace(id))
		if !ok {
			return nil, fmt.Errorf("unknown browser %q (known: %s)", id, strings.Join(IDs(), ", "))
		}
		picked = append(picked, b)
	}
	return picked, nil
}

// Find looks a browser up by ID.
func Find(id string) (Browser, bool) {
	for _, b := range known {
		if b.ID == id {
			return b, true
		}
	}
	return Browser{}, false
}

// IDs lists the known browser IDs.
func IDs() []string {
	ids := make([]string, len(known))
	for i, b := range known {
		ids[i] = b.ID
	}
	return ids
}

// CurrentDirs reads the directories of the running user.
func CurrentDirs() (Dirs, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Dirs{}, fmt.Errorf("find home directory: %w", err)
	}
	configDir, err := os.UserConfigDir()
	if err != nil {
		return Dirs{}, fmt.Errorf("find config directory: %w", err)
	}
	return Dirs{Home: home, LocalAppData: os.Getenv("LOCALAPPDATA"), ConfigDir: configDir, DataHome: dataHome(os.Getenv("XDG_DATA_HOME"), home)}, nil
}

// dataHome follows the XDG rule: a relative XDG_DATA_HOME is ignored.
func dataHome(xdg, home string) string {
	if filepath.IsAbs(xdg) {
		return xdg
	}
	return filepath.Join(home, ".local", "share")
}
