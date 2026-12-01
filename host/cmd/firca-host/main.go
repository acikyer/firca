// Command firca-host is the native messaging host for the Firca extension.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/acikyer/firca/host/internal/install"
)

var version = "dev"

func main() {
	dataDir, err := resolveDataDir(os.Getenv("FIRCA_DATA_DIR"), os.UserConfigDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "firca-host: find data directory:", err)
		os.Exit(1)
	}
	if err := run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, dataDir); err != nil {
		fmt.Fprintln(os.Stderr, "firca-host:", err)
		os.Exit(1)
	}
}

// resolveDataDir lets FIRCA_DATA_DIR keep test runs away from the user's real store.
func resolveDataDir(override string, configDir func() (string, error)) (string, error) {
	if override != "" {
		return override, nil
	}
	return configDir()
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer, dataDir string) error {
	if len(args) == 0 || strings.HasPrefix(args[0], "chrome-extension://") {
		return serve(stdin, stdout, stderr, dataDir)
	}
	switch args[0] {
	case "version":
		_, err := fmt.Fprintln(stdout, version)
		return err
	case "install":
		return runInstall(args[1:], stdout, stderr)
	case "uninstall":
		return runUninstall(stdout)
	default:
		return fmt.Errorf("unknown command %q (expected install, uninstall or version)", args[0])
	}
}

func currentLocation() (install.Location, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return install.Location{}, fmt.Errorf("find home directory: %w", err)
	}
	configDir, err := os.UserConfigDir()
	if err != nil {
		return install.Location{}, fmt.Errorf("find config directory: %w", err)
	}
	return install.LocationFor(goos(), home, configDir)
}

func parseInstallArgs(args []string, stderr io.Writer) (string, error) {
	fs := flag.NewFlagSet("install", flag.ContinueOnError)
	fs.SetOutput(stderr)
	extensionID := fs.String("extension-id", install.ExtensionID, "Chrome extension ID allowed to connect (for development builds)")
	if err := fs.Parse(args); err != nil {
		return "", err
	}
	return *extensionID, nil
}

func runInstall(args []string, stdout, stderr io.Writer) error {
	extensionID, err := parseInstallArgs(args, stderr)
	if err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("find executable path: %w", err)
	}
	loc, err := currentLocation()
	if err != nil {
		return err
	}
	if err := install.Install(loc, exe, extensionID); err != nil {
		return err
	}
	_, err = fmt.Fprintln(stdout, "installed manifest:", loc.ManifestPath)
	return err
}

func runUninstall(stdout io.Writer) error {
	loc, err := currentLocation()
	if err != nil {
		return err
	}
	if err := install.Uninstall(loc); err != nil {
		return err
	}
	_, err = fmt.Fprintln(stdout, "removed manifest:", loc.ManifestPath)
	return err
}
