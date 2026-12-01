package setup

import (
	"os"
	"testing"
)

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path) //nolint:gosec // path is built from a test temp dir
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
