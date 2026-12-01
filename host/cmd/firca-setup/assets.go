package main

import (
	"embed"
	"errors"
	"io/fs"

	"github.com/acikyer/firca/host/internal/setup"
)

//go:embed all:assets
var embedded embed.FS

const hostAsset = "assets/firca-host.bin"

func loadAssets() (setup.Assets, error) {
	host, err := embedded.ReadFile(hostAsset)
	if errors.Is(err, fs.ErrNotExist) {
		return setup.Assets{}, nil
	}
	if err != nil {
		return setup.Assets{}, err
	}
	ext, err := fs.Sub(embedded, "assets/extension")
	if err != nil {
		return setup.Assets{}, err
	}
	return setup.Assets{Host: host, Extension: ext}, nil
}
