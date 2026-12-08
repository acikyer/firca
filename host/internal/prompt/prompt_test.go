package prompt

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/acikyer/firca/host/internal/protocol"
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

func TestBuildLabelsTargetAndReferenceItems(t *testing.T) {
	w, h, dpr := 1200.0, 800.0, 1.0
	targetText, refText := "Gönder", "İptal"
	in := Input{
		ID: "abcd1234-ef56",
		Meta: protocol.RequestMeta{
			URL:      "https://example.com",
			Title:    "Test",
			Note:     "Hedefi referans gibi yap",
			Viewport: protocol.Viewport{Width: &w, Height: &h, DevicePixelRatio: &dpr},
			Selector: protocol.Selector{Tag: "button", Name: "send", XPath: "//button[1]", Path: []string{"form", "button"}, Text: &targetText},
			ExtraItems: []protocol.ExtraItem{
				{Role: protocol.RoleReference, URL: "https://other.example/design", Selector: protocol.Selector{Tag: "button", Name: "cancel", XPath: "//button[2]", Path: []string{"form", "button.cancel"}, Text: &refText}},
			},
		},
		Files: []File{
			{Kind: "crop", Name: "crop.png", Mime: "image/png", Path: "/tmp/crop.png"},
			{Kind: "attachment", Name: "referans.png", Mime: "image/png", Path: "/tmp/referans.png"},
		},
	}
	got := Build(in)
	for _, want := range []string{
		"Hedef öğe (değişecek):",
		"Referans öğe (örnek / hizalama / konum):",
		"- Referans öğe kırpılmış görüntüsü (referans.png): /tmp/referans.png",
		"Referans öğe kaynak URL: https://other.example/design",
		"Referans öğe metni: İptal",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("expected prompt to contain %q\n--- got ---\n%s", want, got)
		}
	}
}

func TestBuildCompactAndReactMetadata(t *testing.T) {
	w, h, dpr := 1200.0, 800.0, 1.0
	comp, src := "KasaPage › AmountCell", "src/pages/KasaPage.tsx:42"
	in := Input{
		ID:      "abcd1234-ef56",
		Compact: true,
		Meta: protocol.RequestMeta{
			URL:      "https://example.com/kasa",
			Title:    "Kasa",
			Note:     "Rengi koyulaştır",
			Viewport: protocol.Viewport{Width: &w, Height: &h, DevicePixelRatio: &dpr},
			Selector: protocol.Selector{
				Tag: "span", Name: "tutar", XPath: "//span[1]", Path: []string{"main", "tutar"},
				Component: &comp, Source: &src,
			},
		},
	}
	got := Build(in)
	if strings.Contains(got, "Kapsam ve kesinlik:") {
		t.Fatalf("compact prompt should omit boilerplate scope rules:\n%s", got)
	}
	for _, want := range []string{
		"[Fırça] Yeni not:",
		"- React bileşeni: KasaPage › AmountCell",
		"- Kaynak dosya: src/pages/KasaPage.tsx:42",
		"Son satır: Fırça özeti abcd1234: <tek cümle>",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("expected compact prompt to contain %q\n--- got ---\n%s", want, got)
		}
	}
}
