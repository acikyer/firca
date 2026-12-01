// Package setup installs, updates and removes Firca for the current user.
package setup

import (
	"io"
	"io/fs"

	"github.com/acikyer/firca/host/internal/browsers"
	"github.com/acikyer/firca/host/internal/install"
)

// Assets are the files firca-setup carries inside its binary.
type Assets struct {
	Host      []byte
	Extension fs.FS
}

// Env holds every outside dependency of setup so tests can replace it.
type Env struct {
	GOOS     string
	Dirs     browsers.Dirs
	DataDir  string
	Lang     string
	Out      io.Writer
	Assets   Assets
	Registry install.Registry
	// Exists reports whether a path exists.
	Exists func(path string) bool
	// DefaultBrowser returns the ID of the system default browser or "".
	DefaultBrowser func() string
	// Clipboard puts text on the system clipboard.
	Clipboard func(text string) error
	// OpenPage opens url in the browser.
	OpenPage func(b browsers.Browser, url string) error
	// Ping starts the installed host once and returns its reported version.
	Ping func(hostPath string) (string, error)
	// HasHerdr reports whether hc is on PATH.
	HasHerdr func() bool
}
