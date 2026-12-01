// Command firca-setup installs Firca for the current user without administrator rights.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/acikyer/firca/host/internal/browsers"
	"github.com/acikyer/firca/host/internal/install"
	"github.com/acikyer/firca/host/internal/setup"
)

var version = "dev"

func main() {
	env, err := newEnv(os.Stdout)
	if err != nil {
		fmt.Fprintln(os.Stderr, "firca-setup:", err)
		os.Exit(1)
	}
	err = run(os.Args[1:], env, os.Stderr)
	if err != nil {
		fmt.Fprintln(os.Stderr, "firca-setup:", err)
	}
	if len(os.Args) < 2 || os.Args[1] != "version" {
		pauseIfOwnConsole(env.Lang)
	}
	if err != nil {
		os.Exit(1)
	}
}

func run(args []string, env setup.Env, stderr io.Writer) error {
	command := "install"
	if len(args) > 0 && len(args[0]) > 0 && args[0][0] != '-' {
		command, args = args[0], args[1:]
	}
	switch command {
	case "install", "uninstall":
		return runSetup(command, args, env, stderr)
	case "version":
		_, err := fmt.Fprintln(env.Out, version)
		return err
	default:
		return fmt.Errorf("unknown command %q (expected install, uninstall or version)", command)
	}
}

func runSetup(command string, args []string, env setup.Env, stderr io.Writer) error {
	fs := flag.NewFlagSet(command, flag.ContinueOnError)
	fs.SetOutput(stderr)
	browser := fs.String("browser", "all", "browsers to register: all or a list of "+joinIDs())
	purge := fs.Bool("purge", false, "uninstall only: also delete saved requests and files")
	if err := fs.Parse(args); err != nil {
		return err
	}
	opts := setup.Options{Browser: *browser, Purge: *purge}
	if command == "uninstall" {
		if browserSet(fs) {
			return errors.New("uninstall removes every browser registration; --browser applies to install only")
		}
		return setup.Uninstall(env, opts)
	}
	if *purge {
		return fmt.Errorf("--purge applies to uninstall only")
	}
	return setup.Install(env, opts)
}

func browserSet(fs *flag.FlagSet) bool {
	set := false
	fs.Visit(func(f *flag.Flag) { set = set || f.Name == "browser" })
	return set
}

func joinIDs() string {
	out := ""
	for i, id := range browsers.IDs() {
		if i > 0 {
			out += ","
		}
		out += id
	}
	return out
}

func newEnv(out io.Writer) (setup.Env, error) {
	dirs, err := browsers.CurrentDirs()
	if err != nil {
		return setup.Env{}, err
	}
	assets, err := loadAssets()
	if err != nil {
		return setup.Env{}, fmt.Errorf("read embedded assets: %w", err)
	}
	dataDir := os.Getenv("FIRCA_DATA_DIR")
	if dataDir == "" {
		dataDir = dirs.ConfigDir
	}
	return setup.Env{
		GOOS: goos(), Dirs: dirs, DataDir: dataDir, Lang: setup.LangFromLocale(userLocale()),
		Out: out, Assets: assets, Registry: install.SystemRegistry{},
		Exists:         pathExists,
		DefaultBrowser: defaultBrowser,
		Clipboard:      copyToClipboard,
		OpenPage:       openPage,
		Ping:           setup.PingHost,
		HasHerdr:       hasHerdr,
	}, nil
}
