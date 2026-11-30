//go:build !windows

package install

func register(Location) error { return nil }

func unregister(Location) error { return nil }
