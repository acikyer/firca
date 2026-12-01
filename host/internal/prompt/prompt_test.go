package prompt

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuildMatchesLegacyOutput(t *testing.T) {
	inputs, err := filepath.Glob(filepath.Join("testdata", "*.input.json"))
	if err != nil || len(inputs) == 0 {
		t.Fatalf("no golden inputs: %v", err)
	}
	for _, path := range inputs {
		name := strings.TrimSuffix(filepath.Base(path), ".input.json")
		t.Run(name, func(t *testing.T) {
			raw, err := os.ReadFile(path) // #nosec G304 -- fixed testdata paths
			if err != nil {
				t.Fatal(err)
			}
			var in Input
			if err := json.Unmarshal(raw, &in); err != nil {
				t.Fatal(err)
			}
			want, err := os.ReadFile(filepath.Join("testdata", name+".golden")) // #nosec G304 -- fixed testdata paths
			if err != nil {
				t.Fatal(err)
			}
			if got := Build(in); got != string(want) {
				t.Fatalf("prompt differs from golden\n--- got ---\n%s\n--- want ---\n%s", got, want)
			}
		})
	}
}

func TestFenceGrowsPastBackticksInContent(t *testing.T) {
	tests := map[string]string{"none": "```", "inline": "```", "four": "````", "five": "``````"}
	bodies := map[string]string{"none": "abc", "inline": "a``b", "four": "```x", "five": "`````y"}
	for name, want := range tests {
		if got := fence(bodies[name]); got != want {
			t.Fatalf("%s: fence = %q, want %q", name, got, want)
		}
	}
}
