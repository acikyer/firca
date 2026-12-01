package setup

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/acikyer/firca/host/internal/browsers"
	"github.com/acikyer/firca/host/internal/install"
)

// Options are the command line choices of firca-setup.
type Options struct {
	// Browser is "all" (installed browsers) or a comma separated list of browser IDs.
	Browser string
	Purge   bool
}

// Install writes the host and the extension, registers every selected browser and guides the manual step.
func Install(env Env, opts Options) error {
	p := &printer{w: env.Out, lang: env.Lang}
	if env.Assets.Host == nil || env.Assets.Extension == nil {
		return errors.New(message(env.Lang, "no_assets"))
	}
	dir, err := InstallDir(env.GOOS, env.Dirs)
	if err != nil {
		return err
	}
	selected, err := selectBrowsers(env, opts.Browser)
	if err != nil {
		return err
	}
	hostPath := filepath.Join(dir, HostFileName(env.GOOS))
	if err := writeHost(hostPath, env.Assets.Host); err != nil {
		return err
	}
	p.say("host_written", hostPath)
	extPath := filepath.Join(dir, extensionDir)
	if err := writeExtension(extPath, env.Assets.Extension); err != nil {
		return err
	}
	p.say("ext_written", extPath)
	if err := register(env, p, dir, hostPath, selected); err != nil {
		return err
	}
	cleanLegacy(env, p)
	verify(env, p, hostPath)
	guide(env, p, extPath, selected)
	return p.err
}

func selectBrowsers(env Env, spec string) ([]browsers.Browser, error) {
	found := browsers.Installed(env.GOOS, env.Dirs, env.Exists)
	selected, err := browsers.Select(spec, found)
	if err != nil {
		return nil, err
	}
	if len(selected) == 0 {
		return nil, errors.New(message(env.Lang, "no_browser"))
	}
	return selected, nil
}

func register(env Env, p *printer, dir, hostPath string, selected []browsers.Browser) error {
	targets, err := install.PlanTargets(env.GOOS, env.Dirs, dir, selected)
	if err != nil {
		return err
	}
	if err := install.Apply(targets, hostPath, install.ExtensionID, env.Registry); err != nil {
		return fmt.Errorf("%s: %w", message(env.Lang, "register_failed", names(selected)), err)
	}
	for _, t := range targets {
		p.say("registered", t.Browser.Name)
	}
	return nil
}

func names(list []browsers.Browser) string {
	out := ""
	for i, b := range list {
		if i > 0 {
			out += ", "
		}
		out += b.Name
	}
	return out
}

// verify pings the installed host and reports Herdr; neither blocks the rest of the setup.
func verify(env Env, p *printer, hostPath string) {
	if version, err := env.Ping(hostPath); err != nil {
		p.line(message(env.Lang, "ping_failed") + ": " + err.Error())
	} else {
		p.say("ping_ok", version)
	}
	if !env.HasHerdr() {
		p.say("herdr_missing")
	}
}

// cleanLegacy removes files an older setup wrote straight into the install root; a locked one waits for the next run.
func cleanLegacy(env Env, p *printer) {
	root, err := InstallRoot(env.GOOS, env.Dirs)
	if err != nil {
		p.line(err.Error())
		return
	}
	if err := removeOwned(env.GOOS, root); err != nil {
		p.line(message(env.Lang, "legacy_left", root) + ": " + err.Error())
	}
}

// Uninstall removes registrations and what setup wrote; saved data goes only with Purge.
func Uninstall(env Env, opts Options) error {
	p := &printer{w: env.Out, lang: env.Lang}
	root, err := InstallRoot(env.GOOS, env.Dirs)
	if err != nil {
		return err
	}
	dir := filepath.Join(root, appDirName)
	targets, err := install.PlanTargets(env.GOOS, env.Dirs, dir, browsers.All())
	if err != nil {
		return err
	}
	if err := install.Remove(targets, env.Registry); err != nil {
		return fmt.Errorf("%s: %w", message(env.Lang, "uninstall_failed", "registrations"), err)
	}
	for _, folder := range []string{dir, root} {
		if err := removeOwned(env.GOOS, folder); err != nil {
			return uninstallError(env.Lang, folder, err)
		}
	}
	p.say("uninstalled", dir)
	store := filepath.Join(env.DataDir, "firca")
	if opts.Purge {
		if err := os.RemoveAll(store); err != nil {
			return fmt.Errorf("%s: %w", message(env.Lang, "uninstall_failed", store), err)
		}
		p.say("data_purged", store)
	} else if env.Exists(store) {
		p.say("data_kept", store)
	}
	p.say("remove_extension")
	return p.err
}

func uninstallError(lang, folder string, err error) error {
	if errors.Is(err, errLocked) {
		return fmt.Errorf("%s: %w", message(lang, "uninstall_locked"), err)
	}
	return fmt.Errorf("%s: %w", message(lang, "uninstall_failed", folder), err)
}
