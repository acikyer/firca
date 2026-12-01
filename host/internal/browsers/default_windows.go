//go:build windows

package browsers

import "golang.org/x/sys/windows/registry"

const userChoiceKey = `Software\Microsoft\Windows\Shell\Associations\UrlAssociations\https\UserChoice`

// DefaultID returns the ID of the system default browser, or "" when it is not a known one.
func DefaultID(string) (string, error) {
	key, err := registry.OpenKey(registry.CURRENT_USER, userChoiceKey, registry.QUERY_VALUE)
	if err != nil {
		return "", err
	}
	progID, _, err := key.GetStringValue("ProgId")
	if closeErr := key.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return "", err
	}
	for _, b := range known {
		if b.WinProgID != "" && b.WinProgID == progID {
			return b.ID, nil
		}
	}
	return "", nil
}
