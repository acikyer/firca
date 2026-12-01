package main

import (
	"os"
	"os/exec"
	"runtime"

	"github.com/acikyer/firca/host/internal/browsers"
	"github.com/acikyer/firca/host/internal/herdr"
)

func goos() string { return runtime.GOOS }

func pathExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func hasHerdr() bool {
	_, err := exec.LookPath(herdr.Binary("hc"))
	return err == nil
}

func defaultBrowser() string {
	id, err := browsers.DefaultID(goos())
	if err != nil {
		return ""
	}
	return id
}
