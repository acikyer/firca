// Command firca-host is the native messaging host for the Firca extension.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/acikyer/firca/host/internal/install"
	"github.com/acikyer/firca/host/internal/protocol"
)

var version = "dev"

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "firca-host:", err)
		os.Exit(1)
	}
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	if len(args) == 0 || strings.HasPrefix(args[0], "chrome-extension://") {
		return protocol.Serve(stdin, stdout, version)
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
