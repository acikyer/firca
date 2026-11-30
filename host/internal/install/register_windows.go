//go:build windows

package install

import (
	"errors"
	"fmt"

	"golang.org/x/sys/windows/registry"
)

func register(loc Location) error {
	if loc.RegistryKey == "" {
		return nil
	}
	key, _, err := registry.CreateKey(registry.CURRENT_USER, loc.RegistryKey, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("create registry key: %w", err)
	}
	if err := key.SetStringValue("", loc.ManifestPath); err != nil {
		return errors.Join(fmt.Errorf("set registry value: %w", err), key.Close())
	}
	if err := key.Close(); err != nil {
		return fmt.Errorf("close registry key: %w", err)
	}
	return nil
}

func unregister(loc Location) error {
	if loc.RegistryKey == "" {
		return nil
	}
	err := registry.DeleteKey(registry.CURRENT_USER, loc.RegistryKey)
	if err != nil && !errors.Is(err, registry.ErrNotExist) {
		return fmt.Errorf("delete registry key: %w", err)
	}
	return nil
}
