//go:build !windows

package install

import "errors"

// SystemRegistry has no registry to write outside Windows.
type SystemRegistry struct{}

var errNoRegistry = errors.New("the registry exists only on Windows")

// SetDefault always fails; no target outside Windows carries a registry key.
func (SystemRegistry) SetDefault(string, string) error { return errNoRegistry }

// Delete always fails; no target outside Windows carries a registry key.
func (SystemRegistry) Delete(string) error { return errNoRegistry }
