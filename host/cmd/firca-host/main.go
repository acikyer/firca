// Command firca-host is the native messaging host for the Firca extension.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/acikyer/firca/host/internal/browsers"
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
		return runUninstall(args[1:], stdout, stderr)
	default:
		return fmt.Errorf("unknown command %q (expected install, uninstall or version)", args[0])
	}
}

type installArgs struct {
	extensionID string
	browser     string
}

func parseInstallArgs(args []string, stderr io.Writer) (installArgs, error) {
	fs := flag.NewFlagSet("install", flag.ContinueOnError)
	fs.SetOutput(stderr)
	extensionID := fs.String("extension-id", install.ExtensionID, "Chrome extension ID allowed to connect (for development builds)")
	browser := fs.String("browser", "all", "browsers to register: all (installed ones) or a list of "+strings.Join(browsers.IDs(), ","))
	if err := fs.Parse(args); err != nil {
		return installArgs{}, err
	}
	return installArgs{extensionID: *extensionID, browser: *browser}, nil
}

// plan resolves the registration targets; "all" means the installed browsers, or every known one when forUninstall.
func plan(spec string, forUninstall bool) ([]install.Target, error) {
	dirs, err := browsers.CurrentDirs()
	if err != nil {
		return nil, err
	}
	list := browsers.All()
	if spec != "" && spec != "all" {
		if list, err = browsers.Select(spec, nil); err != nil {
			return nil, err
		}
	} else if !forUninstall {
		list = browsers.Installed(goos(), dirs, pathExists)
	}
	return install.PlanTargets(goos(), dirs, filepath.Join(dirs.ConfigDir, "firca"), list)
}

func pathExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func runInstall(args []string, stdout, stderr io.Writer) error {
	parsed, err := parseInstallArgs(args, stderr)
	if err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("find executable path: %w", err)
	}
	targets, err := plan(parsed.browser, false)
	if err != nil {
		return err
	}
	if len(targets) == 0 {
		return errors.New("no supported browser found; pass --browser to choose one")
	}
	if err := install.Apply(targets, exe, parsed.extensionID, install.SystemRegistry{}); err != nil {
		return err
	}
	for _, t := range targets {
		if _, err := fmt.Fprintf(stdout, "registered %s: %s\n", t.Browser.Name, t.ManifestPath); err != nil {
			return err
		}
	}
	return nil
}

func runUninstall(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("uninstall", flag.ContinueOnError)
	fs.SetOutput(stderr)
	spec := fs.String("browser", "all", "browsers to unregister: all (every known one) or a list of "+strings.Join(browsers.IDs(), ","))
	if err := fs.Parse(args); err != nil {
		return err
	}
	targets, err := plan(*spec, true)
	if err != nil {
		return err
	}
	if err := install.Remove(targets, install.SystemRegistry{}); err != nil {
		return err
	}
	for _, t := range targets {
		if _, err := fmt.Fprintf(stdout, "removed %s: %s\n", t.Browser.Name, t.ManifestPath); err != nil {
			return err
		}
	}
	return nil
}
