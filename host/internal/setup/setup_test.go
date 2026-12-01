package setup

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/acikyer/firca/host/internal/browsers"
	"github.com/acikyer/firca/host/internal/install"
)

type fakeRegistry struct{ keys map[string]string }

func (f *fakeRegistry) SetDefault(key, value string) error { f.keys[key] = value; return nil }
func (f *fakeRegistry) Delete(key string) error            { delete(f.keys, key); return nil }

type harness struct {
	env       Env
	out       *bytes.Buffer
	reg       *fakeRegistry
	clipboard string
	opened    []string
	pinged    string
}

func newHarness(t *testing.T, goos string) *harness {
	t.Helper()
	root := t.TempDir()
	h := &harness{out: &bytes.Buffer{}, reg: &fakeRegistry{keys: map[string]string{}}}
	dirs := browsers.Dirs{Home: filepath.Join(root, "home"), LocalAppData: filepath.Join(root, "local"), ConfigDir: filepath.Join(root, "config"), DataHome: filepath.Join(root, "data")}
	h.env = Env{
		GOOS: goos, Dirs: dirs, DataDir: dirs.ConfigDir, Lang: LangEN, Out: h.out,
		Assets:         Assets{Host: []byte("host-v1"), Extension: fstest.MapFS{"manifest.json": {Data: []byte(`{"version":"1"}`)}, "icons/a.png": {Data: []byte("png")}}},
		Registry:       h.reg,
		Exists:         func(p string) bool { _, err := os.Stat(p); return err == nil },
		DefaultBrowser: func() string { return "" },
		Clipboard:      func(text string) error { h.clipboard = text; return nil },
		OpenPage:       func(b browsers.Browser, url string) error { h.opened = append(h.opened, b.ID+" "+url); return nil },
		Ping:           func(path string) (string, error) { h.pinged = path; return "1.0.0", nil },
		HasHerdr:       func() bool { return true },
	}
	return h
}

func (h *harness) addBrowser(t *testing.T, id string) browsers.Browser {
	t.Helper()
	b, ok := browsers.Find(id)
	if !ok {
		t.Fatalf("unknown browser %s", id)
	}
	if err := os.MkdirAll(b.UserDataDir(h.env.GOOS, h.env.Dirs), 0o750); err != nil {
		t.Fatal(err)
	}
	return b
}

func TestInstallWritesFilesRegistersAndGuides(t *testing.T) {
	h := newHarness(t, "windows")
	h.addBrowser(t, "chrome")
	h.addBrowser(t, "edge")
	if err := Install(h.env, Options{Browser: "all"}); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(h.env.Dirs.LocalAppData, "Firca", "app")
	if got := readFile(t, filepath.Join(dir, "firca-host.exe")); got != "host-v1" {
		t.Fatalf("host = %q", got)
	}
	if _, err := os.Stat(filepath.Join(dir, "extension", "icons", "a.png")); err != nil {
		t.Fatal(err)
	}
	manifest := filepath.Join(dir, "dev.acikyer.firca.json")
	if h.reg.keys[`Software\Google\Chrome\NativeMessagingHosts\dev.acikyer.firca`] != manifest || len(h.reg.keys) != 2 {
		t.Fatalf("registry = %v", h.reg.keys)
	}
	if h.clipboard != filepath.Join(dir, "extension") || len(h.opened) != 1 || h.opened[0] != "chrome chrome://extensions" {
		t.Fatalf("clipboard %q opened %v", h.clipboard, h.opened)
	}
	if h.pinged != filepath.Join(dir, "firca-host.exe") {
		t.Fatalf("ping ran %q", h.pinged)
	}
	text := h.out.String()
	for _, want := range []string{"1) Turn on Developer mode", "3) Paste the folder path (Ctrl+V) into the address bar", "edge://extensions", "Check passed"} {
		if !strings.Contains(text, want) {
			t.Errorf("output lacks %q:\n%s", want, text)
		}
	}
}

func TestInstallPrefersDefaultBrowser(t *testing.T) {
	h := newHarness(t, "windows")
	h.addBrowser(t, "chrome")
	h.addBrowser(t, "edge")
	h.env.DefaultBrowser = func() string { return "edge" }
	if err := Install(h.env, Options{Browser: "all"}); err != nil {
		t.Fatal(err)
	}
	if len(h.opened) != 1 || h.opened[0] != "edge edge://extensions" {
		t.Fatalf("opened %v", h.opened)
	}
}

func TestPasteStepNamesEachSystemsDialogShortcut(t *testing.T) {
	cases := map[string]string{
		"darwin":  "press Cmd+Shift+G, paste the folder path (Cmd+V)",
		"linux":   "press Ctrl+L, paste the folder path (Ctrl+V)",
		"windows": "into the address bar of the window that opens",
	}
	for goos, want := range cases {
		h := newHarness(t, goos)
		h.addBrowser(t, "chrome")
		if err := Install(h.env, Options{Browser: "chrome"}); err != nil {
			t.Fatal(err)
		}
		text := h.out.String()
		if !strings.Contains(text, want) || strings.Count(text, "3) ") != 1 {
			t.Errorf("%s step 3:\n%s", goos, text)
		}
	}
}

func TestInstallTwiceUpdatesInPlace(t *testing.T) {
	h := newHarness(t, "linux")
	h.addBrowser(t, "chrome")
	if err := Install(h.env, Options{Browser: "all"}); err != nil {
		t.Fatal(err)
	}
	h.env.Assets.Host = []byte("host-v2")
	h.env.Assets.Extension = fstest.MapFS{"manifest.json": {Data: []byte(`{"version":"2"}`)}}
	if err := Install(h.env, Options{Browser: "all"}); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(h.env.Dirs.DataHome, "firca", "app")
	if host := readFile(t, filepath.Join(dir, "firca-host")); host != "host-v2" {
		t.Fatalf("host = %q", host)
	}
	if _, err := os.Stat(filepath.Join(dir, "extension", "icons")); err == nil {
		t.Fatal("files of the old extension survived the update")
	}
}

func TestInstallFailsClearlyWithoutBrowserOrAssets(t *testing.T) {
	h := newHarness(t, "linux")
	err := Install(h.env, Options{Browser: "all"})
	if err == nil || !strings.Contains(err.Error(), "No supported browser") {
		t.Fatalf("err = %v", err)
	}
	h.env.Assets = Assets{}
	if err := Install(h.env, Options{Browser: "all"}); err == nil || !strings.Contains(err.Error(), "no embedded program") {
		t.Fatalf("err = %v", err)
	}
	if err := Install(h.env, Options{Browser: "netscape"}); err == nil {
		t.Fatal("unknown browser accepted")
	}
}

func TestInstallReportsPingFailureButFinishes(t *testing.T) {
	h := newHarness(t, "linux")
	h.addBrowser(t, "chrome")
	h.env.Ping = func(string) (string, error) { return "", errors.New("exit status 2") }
	h.env.HasHerdr = func() bool { return false }
	if err := Install(h.env, Options{Browser: "all"}); err != nil {
		t.Fatal(err)
	}
	text := h.out.String()
	if !strings.Contains(text, "did not answer: exit status 2") || !strings.Contains(text, "Herdr is not installed") || h.clipboard == "" {
		t.Fatalf("output:\n%s", text)
	}
}

func TestInstallToldWhenExtensionAlreadyLoaded(t *testing.T) {
	h := newHarness(t, "linux")
	b := h.addBrowser(t, "chrome")
	extDir := filepath.Join(h.env.Dirs.DataHome, "firca", "app", "extension")
	prefs := `{"extensions":{"settings":{"` + install.ExtensionID + `":{"path":` + quote(extDir) + `,"location":4}}}}`
	profile := filepath.Join(b.UserDataDir("linux", h.env.Dirs), "Default")
	if err := os.MkdirAll(profile, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(profile, "Secure Preferences"), []byte(prefs), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Install(h.env, Options{Browser: "all"}); err != nil {
		t.Fatal(err)
	}
	text := h.out.String()
	if !strings.Contains(text, "press the \u21bb button") || strings.Contains(text, "Developer mode") || h.clipboard != "" {
		t.Fatalf("output:\n%s", text)
	}
}

func TestInstallWarnsAboutOldFircaWithOtherID(t *testing.T) {
	h := newHarness(t, "linux")
	b := h.addBrowser(t, "chrome")
	old := filepath.Join(t.TempDir(), "old-firca")
	if err := os.MkdirAll(old, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(old, "manifest.json"), []byte(`{"name":"Fırça"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	prefs := `{"extensions":{"settings":{"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa":{"path":` + quote(old) + `,"location":4}}}}`
	profile := filepath.Join(b.UserDataDir("linux", h.env.Dirs), "Default")
	if err := os.MkdirAll(profile, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(profile, "Preferences"), []byte(prefs), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Install(h.env, Options{Browser: "all"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(h.out.String(), "older Firca with a different ID") {
		t.Fatalf("output:\n%s", h.out.String())
	}
}

func TestInstallToldWhenExtensionLoadedFromAnotherFolder(t *testing.T) {
	h := newHarness(t, "linux")
	b := h.addBrowser(t, "chrome")
	prefs := `{"extensions":{"settings":{"` + install.ExtensionID + `":{"path":"/elsewhere/dist","location":4}}}}`
	profile := filepath.Join(b.UserDataDir("linux", h.env.Dirs), "Default")
	if err := os.MkdirAll(profile, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(profile, "Secure Preferences"), []byte(prefs), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Install(h.env, Options{Browser: "all"}); err != nil {
		t.Fatal(err)
	}
	text := h.out.String()
	if !strings.Contains(text, "from another folder (/elsewhere/dist)") || h.clipboard == "" || strings.Contains(text, "press the \u21bb button") {
		t.Fatalf("output:\n%s", text)
	}
}

func quote(s string) string { return `"` + strings.ReplaceAll(s, `\`, `\\`) + `"` }

func TestUninstallKeepsDataUnlessPurged(t *testing.T) {
	h := newHarness(t, "windows")
	h.addBrowser(t, "chrome")
	if err := Install(h.env, Options{Browser: "all"}); err != nil {
		t.Fatal(err)
	}
	store := filepath.Join(h.env.DataDir, "firca")
	if err := os.MkdirAll(filepath.Join(store, "files"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(store, "store.json"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	h.out.Reset()
	if err := Uninstall(h.env, Options{}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(h.env.Dirs.LocalAppData, "Firca")); !errors.Is(err, os.ErrNotExist) || len(h.reg.keys) != 0 {
		t.Fatalf("install left behind: %v %v", err, h.reg.keys)
	}
	if _, err := os.Stat(filepath.Join(store, "store.json")); err != nil {
		t.Fatalf("data deleted without --purge: %v", err)
	}
	if !strings.Contains(h.out.String(), "--purge") || !strings.Contains(h.out.String(), "remove the Firca extension") {
		t.Fatalf("output:\n%s", h.out.String())
	}
	if err := Uninstall(h.env, Options{Purge: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(store); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("--purge kept data: %v", err)
	}
}

func TestUninstallRemovesRegistrationsOfBrowsersThatAreGone(t *testing.T) {
	h := newHarness(t, "windows")
	b := h.addBrowser(t, "edge")
	if err := Install(h.env, Options{Browser: "all"}); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(b.UserDataDir("windows", h.env.Dirs)); err != nil {
		t.Fatal(err)
	}
	if err := Uninstall(h.env, Options{}); err != nil {
		t.Fatal(err)
	}
	if len(h.reg.keys) != 0 {
		t.Fatalf("registry keys left for a removed browser: %v", h.reg.keys)
	}
}

func TestUninstallKeepsDataWhenFoldersDifferOnlyInCase(t *testing.T) {
	// darwin shares the folder only on case-insensitive disks (NTFS here); linux shares it exactly.
	for _, goos := range []string{"darwin", "linux"} {
		t.Run(goos, func(t *testing.T) {
			h := newHarness(t, goos)
			h.addBrowser(t, "chrome")
			support := filepath.Join(h.env.Dirs.Home, "Library", "Application Support")
			h.env.Dirs.DataHome = support
			h.env.DataDir = support
			store := filepath.Join(support, "firca")
			if err := os.MkdirAll(filepath.Join(store, "files"), 0o750); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(store, "store.json"), []byte("{}"), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := Install(h.env, Options{Browser: "all"}); err != nil {
				t.Fatal(err)
			}
			if err := Uninstall(h.env, Options{}); err != nil {
				t.Fatal(err)
			}
			if readFile(t, filepath.Join(store, "store.json")) != "{}" {
				t.Fatal("store.json changed")
			}
			if _, err := os.Stat(filepath.Join(store, "files")); err != nil {
				t.Fatalf("files folder lost: %v", err)
			}
		})
	}
}

func TestUninstallLeavesUnknownFilesInTheInstallFolder(t *testing.T) {
	h := newHarness(t, "linux")
	h.addBrowser(t, "chrome")
	if err := Install(h.env, Options{Browser: "all"}); err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(h.env.Dirs.DataHome, "firca")
	note := filepath.Join(root, "app", "mine.txt")
	if err := os.WriteFile(note, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Uninstall(h.env, Options{}); err != nil {
		t.Fatal(err)
	}
	if readFile(t, note) != "keep" {
		t.Fatal("unknown file was touched")
	}
	if _, err := os.Stat(filepath.Join(root, "app", "firca-host")); err == nil {
		t.Fatal("host was not removed")
	}
}

func TestInstallMovesAnOldRootInstallIntoApp(t *testing.T) {
	h := newHarness(t, "windows")
	h.addBrowser(t, "chrome")
	root := filepath.Join(h.env.Dirs.LocalAppData, "Firca")
	for _, name := range []string{"firca-host.exe", "dev.acikyer.firca.json"} {
		if err := os.MkdirAll(filepath.Join(root, "extension"), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, name), []byte("old"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "extension", "manifest.json"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Install(h.env, Options{Browser: "all"}); err != nil {
		t.Fatal(err)
	}
	for _, old := range []string{"firca-host.exe", "dev.acikyer.firca.json", "extension"} {
		if _, err := os.Stat(filepath.Join(root, old)); err == nil {
			t.Fatalf("old %s left in the root", old)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "app", "firca-host.exe")); err != nil {
		t.Fatal(err)
	}
}

func TestInstallDirRejectsRelativeRoot(t *testing.T) {
	if _, err := InstallDir("linux", browsers.Dirs{DataHome: "relative"}); err == nil {
		t.Fatal("relative install folder accepted")
	}
	if _, err := InstallDir("windows", browsers.Dirs{}); err == nil {
		t.Fatal("missing LOCALAPPDATA accepted")
	}
}

func TestLangFromLocale(t *testing.T) {
	for locale, want := range map[string]string{"tr-TR": LangTR, "tr_TR.UTF-8": LangTR, "TR": LangTR, "en-US": LangEN, "": LangEN, "de-DE": LangEN} {
		if got := LangFromLocale(locale); got != want {
			t.Errorf("LangFromLocale(%q) = %s, want %s", locale, got, want)
		}
	}
}

func TestEveryTextExistsInBothLanguages(t *testing.T) {
	for key := range texts[LangEN] {
		if _, ok := texts[LangTR][key]; !ok {
			t.Errorf("Turkish text %q is missing", key)
		}
	}
	for key := range texts[LangTR] {
		if _, ok := texts[LangEN][key]; !ok {
			t.Errorf("English text %q is missing", key)
		}
	}
	if !strings.Contains(message(LangTR, "step_1"), "Geliştirici modunu") {
		t.Fatal("Turkish text not selected")
	}
}
