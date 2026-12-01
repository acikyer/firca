//go:build windows

package install

import (
	"errors"
	"fmt"

	"golang.org/x/sys/windows/registry"
)

// SystemRegistry writes under HKEY_CURRENT_USER.
type SystemRegistry struct{}

// SetDefault creates the key and sets its default value.
func (SystemRegistry) SetDefault(path, value string) error {
	key, _, err := registry.CreateKey(registry.CURRENT_USER, path, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("create registry key: %w", err)
	}
	if err := key.SetStringValue("", value); err != nil {
		return errors.Join(fmt.Errorf("set registry value: %w", err), key.Close())
	}
	if err := key.Close(); err != nil {
		return fmt.Errorf("close registry key: %w", err)
	}
	return nil
}

// Delete removes the key; a missing key is not an error.
func (SystemRegistry) Delete(path string) error {
	err := registry.DeleteKey(registry.CURRENT_USER, path)
	if err != nil && !errors.Is(err, registry.ErrNotExist) {
		return fmt.Errorf("delete registry key: %w", err)
	}
	return nil
}
