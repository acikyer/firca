package setup

import (
	"errors"
	"fmt"
	"path/filepath"

	"github.com/acikyer/firca/host/internal/browsers"
)

const (
	hostBaseName = "firca-host"
	extensionDir = "extension"
	staleSuffix  = ".old"
	newSuffix    = ".new"
	appDirName   = "app"
)

// InstallRoot is the per-user folder that holds the install directory; older versions installed straight into it.
func InstallRoot(goos string, d browsers.Dirs) (string, error) {
	var root string
	switch goos {
	case "windows":
		if d.LocalAppData == "" {
			return "", errors.New("LOCALAPPDATA is not set")
		}
		root = filepath.Join(d.LocalAppData, "Firca")
	case "darwin":
		root = filepath.Join(d.Home, "Library", "Application Support", "Firca")
	case "linux":
		root = filepath.Join(d.DataHome, "firca")
	default:
		return "", fmt.Errorf("unsupported platform %q", goos)
	}
	if !filepath.IsAbs(root) {
		return "", fmt.Errorf("install folder %q is not absolute", root)
	}
	return root, nil
}

// InstallDir is where firca-host and the extension live; "app" keeps it apart from saved requests on case-insensitive disks.
func InstallDir(goos string, d browsers.Dirs) (string, error) {
	root, err := InstallRoot(goos, d)
	if err != nil {
		return "", err
	}
	return filepath.Join(root, appDirName), nil
}

// HostFileName is the installed host binary name.
func HostFileName(goos string) string {
	if goos == "windows" {
		return hostBaseName + ".exe"
	}
	return hostBaseName
}
