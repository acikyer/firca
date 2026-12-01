package browsers

import (
	"path/filepath"
	"testing"
)

func TestInstalledUsesUserDataDirectories(t *testing.T) {
	dirs := Dirs{Home: "h", LocalAppData: filepath.Join("h", "AppData", "Local"), ConfigDir: filepath.Join("h", ".config")}
	present := map[string]bool{
		filepath.Join(dirs.LocalAppData, "Google", "Chrome", "User Data"):               true,
		filepath.Join(dirs.LocalAppData, "BraveSoftware", "Brave-Browser", "User Data"): true,
	}
	got := Installed("windows", dirs, func(p string) bool { return present[p] })
	if len(got) != 2 || got[0].ID != "chrome" || got[1].ID != "brave" {
		t.Fatalf("installed = %+v", got)
	}
	linux := Installed("linux", dirs, func(p string) bool { return p == filepath.Join(dirs.ConfigDir, "vivaldi") })
	if len(linux) != 1 || linux[0].ID != "vivaldi" {
		t.Fatalf("linux installed = %+v", linux)
	}
	if len(Installed("windows", dirs, func(string) bool { return true })) != 4 {
		t.Fatal("Windows must offer exactly the browsers with a documented registry key")
	}
}

func TestSelect(t *testing.T) {
	installed := []Browser{{ID: "chrome"}}
	all, err := Select("all", installed)
	if err != nil || len(all) != 1 {
		t.Fatalf("all: %+v %v", all, err)
	}
	picked, err := Select("edge, brave", installed)
	if err != nil || len(picked) != 2 || picked[0].ID != "edge" || picked[1].ID != "brave" {
		t.Fatalf("list: %+v %v", picked, err)
	}
	if _, err := Select("netscape", installed); err == nil {
		t.Fatal("unknown browser accepted")
	}
}

func TestEveryBrowserHasAnExtensionsPage(t *testing.T) {
	for _, b := range All() {
		if b.ExtensionsURL == "" || b.Name == "" {
			t.Fatalf("incomplete browser %+v", b)
		}
	}
}

func TestDataHomeIgnoresRelativeXDG(t *testing.T) {
	home := filepath.Join(string(filepath.Separator), "home", "u")
	if got := dataHome("relative/share", home); got != filepath.Join(home, ".local", "share") {
		t.Fatalf("relative value used: %s", got)
	}
	abs := t.TempDir()
	if got := dataHome(abs, home); got != abs {
		t.Fatalf("absolute value dropped: %s", got)
	}
}
