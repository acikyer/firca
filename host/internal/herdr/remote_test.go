package herdr

import (
	"slices"
	"strings"
	"testing"
)

func TestDeleteCommandFollowsTheRemotePathStyle(t *testing.T) {
	if got := deleteCommand([]string{"/a b/x.png", "/y.png"}); !slices.Equal(got, []string{"rm", "-f", "--", "/a b/x.png", "/y.png"}) {
		t.Fatalf("unix = %q", got)
	}
	got := deleteCommand([]string{`C:\Users\O'Neil\x.png`, `C:\y.png`})
	if got[0] != "powershell" || !strings.Contains(got[len(got)-1], `@('C:\Users\O''Neil\x.png','C:\y.png')`) {
		t.Fatalf("windows = %q", got)
	}
}
