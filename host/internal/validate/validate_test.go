package validate

import (
	"bytes"
	"strings"
	"testing"

	"github.com/acikyer/firca/host/internal/protocol"
)

func goodSelector() protocol.Selector {
	return protocol.Selector{
		XPath: "//*[@id=\"a\"]", Tag: "button", Name: "Save", Path: []string{"Save"},
		Position: goodPosition(),
	}
}

func f64(v float64) *float64 { return &v }

func str(v string) *string { return &v }

func goodPosition() *protocol.Position {
	return &protocol.Position{
		X: f64(0), Y: f64(0), Width: f64(10), Height: f64(10), VisibleX: f64(0), VisibleY: f64(0),
		RatioX: f64(0.5), RatioY: f64(0.5), PageWidth: f64(1000), PageHeight: f64(2000),
		ViewportWidth: f64(1000), ViewportHeight: f64(800), DevicePixelRatio: f64(1),
	}
}

func goodMeta() protocol.RequestMeta {
	return protocol.RequestMeta{
		URL: "https://app.example.com/a?x=1#h", Title: "T", Note: "n", Selector: goodSelector(),
		Viewport: protocol.Viewport{
			Width: f64(1000), Height: f64(800), DevicePixelRatio: f64(1), ScrollX: f64(0), ScrollY: f64(0),
		},
	}
}

func png(n int) *protocol.File {
	return &protocol.File{Name: "a.png", Mime: "image/png", Data: bytes.Repeat([]byte{1}, n)}
}

func goodPayload() protocol.CreateRequestPayload {
	return protocol.CreateRequestPayload{Meta: goodMeta(), Screenshot: png(10), Crop: png(10)}
}

func wantCode(t *testing.T, err error, code string) {
	t.Helper()
	var verr *Error
	if code == "" {
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		return
	}
	if !asError(err, &verr) || verr.Code != code {
		t.Fatalf("error = %v, want code %q", err, code)
	}
}

func asError(err error, target **Error) bool {
	e, ok := err.(*Error) //nolint:errorlint // validate returns *Error directly
	if ok {
		*target = e
	}
	return ok
}

func TestMetaLimits(t *testing.T) {
	long := func(n int) string { return strings.Repeat("a", n) }
	tests := []struct {
		name   string
		mutate func(m *protocol.RequestMeta)
		code   string
	}{
		{"note at limit", func(m *protocol.RequestMeta) { m.Note = long(2000) }, ""},
		{"note over limit", func(m *protocol.RequestMeta) { m.Note = long(2001) }, "invalid"},
		{"note blank", func(m *protocol.RequestMeta) { m.Note = "   " }, "invalid"},
		{"title at limit", func(m *protocol.RequestMeta) { m.Title = long(300) }, ""},
		{"title over limit", func(m *protocol.RequestMeta) { m.Title = long(301) }, "invalid"},
		{"title empty", func(m *protocol.RequestMeta) { m.Title = "" }, "invalid"},
		{"url at limit", func(m *protocol.RequestMeta) { m.URL = "https://a.io/" + long(1987) }, ""},
		{"url over limit", func(m *protocol.RequestMeta) { m.URL = "https://a.io/" + long(1988) }, "invalid"},
		{"ftp url", func(m *protocol.RequestMeta) { m.URL = "ftp://a.io/" }, "invalid"},
		{"extra items at limit", func(m *protocol.RequestMeta) {
			m.ExtraItems = make([]protocol.ExtraItem, 10)
			for i := range m.ExtraItems {
				m.ExtraItems[i].Selector = goodSelector()
			}
		}, ""},
		{"extra items over limit", func(m *protocol.RequestMeta) { m.ExtraItems = make([]protocol.ExtraItem, 11) }, "invalid"},
		{"error lines at limit", func(m *protocol.RequestMeta) {
			m.Errors = make([]string, 20)
			for i := range m.Errors {
				m.Errors[i] = long(400)
			}
		}, ""},
		{"error line over limit", func(m *protocol.RequestMeta) { m.Errors = []string{long(401)} }, "invalid"},
		{"too many error lines", func(m *protocol.RequestMeta) { m.Errors = make([]string, 21) }, "invalid"},
		{"ratio over 1", func(m *protocol.RequestMeta) { m.Selector.Position.RatioX = f64(1.01) }, "invalid"},
		{"dpr at limit", func(m *protocol.RequestMeta) { m.Viewport.DevicePixelRatio = f64(16) }, ""},
		{"dpr over limit", func(m *protocol.RequestMeta) { m.Viewport.DevicePixelRatio = f64(16.1) }, "invalid"},
		{"viewport zero", func(m *protocol.RequestMeta) { m.Viewport.Width = f64(0) }, "invalid"},
		{"path five parts", func(m *protocol.RequestMeta) { m.Selector.Path = []string{"a", "b", "c", "d", "e"} }, "invalid"},
		{"path four parts", func(m *protocol.RequestMeta) { m.Selector.Path = []string{"a", "b", "c", "d"} }, ""},
		{"missing position", func(m *protocol.RequestMeta) { m.Selector.Position = nil }, "invalid"},
		{"text over limit", func(m *protocol.RequestMeta) { m.Selector.Text = str(long(81)) }, "invalid"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			m := goodMeta()
			tc.mutate(&m)
			_, err := Meta(m)
			wantCode(t, err, tc.code)
		})
	}
}

func TestMetaCanonicalizesURLAndTrimsErrors(t *testing.T) {
	m := goodMeta()
	m.URL = "HTTPS://App.Example.com:443/a?x=1#h"
	m.Errors = []string{"  boom  "}
	got, err := Meta(m)
	if err != nil {
		t.Fatal(err)
	}
	if got.URL != "https://app.example.com/a" || got.Errors[0] != "boom" {
		t.Fatalf("got %q %q", got.URL, got.Errors)
	}
}

func TestCanonicalPageKeepsPort(t *testing.T) {
	got, err := CanonicalPage("http://localhost:3000/x/y?q#z")
	if err != nil || got != "http://localhost:3000/x/y" {
		t.Fatalf("got %q err %v", got, err)
	}
}

func TestRequestFileLimits(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(p *protocol.CreateRequestPayload)
		code   string
	}{
		{"image at limit", func(p *protocol.CreateRequestPayload) { p.Screenshot = png(8 << 20) }, ""},
		{"image over limit", func(p *protocol.CreateRequestPayload) { p.Screenshot = png(8<<20 + 1) }, "too_large"},
		{"crop missing", func(p *protocol.CreateRequestPayload) { p.Crop = nil }, "invalid"},
		{"screenshot empty", func(p *protocol.CreateRequestPayload) { p.Screenshot = png(0) }, "too_large"},
		{"screenshot not png", func(p *protocol.CreateRequestPayload) { p.Screenshot.Mime = "image/jpeg" }, "invalid"},
		{"attachment at limit", func(p *protocol.CreateRequestPayload) {
			p.Attachments = []protocol.File{{Name: "a", Mime: "application/pdf", Data: make([]byte, 4<<20)}}
		}, ""},
		{"attachment over limit", func(p *protocol.CreateRequestPayload) {
			p.Attachments = []protocol.File{{Name: "a", Mime: "application/pdf", Data: make([]byte, 4<<20+1)}}
		}, "too_large"},
		{"attachment bad type", func(p *protocol.CreateRequestPayload) {
			p.Attachments = []protocol.File{{Name: "a", Mime: "application/zip", Data: []byte{1}}}
		}, "invalid"},
		{"five attachments", func(p *protocol.CreateRequestPayload) {
			p.Attachments = attachments(5)
		}, ""},
		{"six attachments", func(p *protocol.CreateRequestPayload) {
			p.Attachments = attachments(6)
		}, "too_large"},
		{"body at 12 MB", func(p *protocol.CreateRequestPayload) {
			p.Screenshot, p.Crop = png(8<<20), png(4<<20)
		}, ""},
		{"body one byte over 12 MB", func(p *protocol.CreateRequestPayload) {
			p.Screenshot, p.Crop = png(8<<20), png(4<<20+1)
		}, "too_large"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p := goodPayload()
			tc.mutate(&p)
			_, _, err := Request(p)
			wantCode(t, err, tc.code)
		})
	}
}

func attachments(n int) []protocol.File {
	out := make([]protocol.File, n)
	for i := range out {
		out[i] = protocol.File{Name: "a", Mime: "text/plain", Data: []byte{1}}
	}
	return out
}

func TestExtraItemRoleValidation(t *testing.T) {
	for _, role := range []string{"", protocol.RoleTarget, protocol.RoleReference} {
		p := goodPayload()
		p.Meta.ExtraItems = []protocol.ExtraItem{{Role: role, Selector: p.Meta.Selector}}
		if _, _, err := Request(p); err != nil {
			t.Fatalf("role %q rejected: %v", role, err)
		}
	}
	p := goodPayload()
	p.Meta.ExtraItems = []protocol.ExtraItem{{Role: "other", Selector: p.Meta.Selector}}
	_, _, err := Request(p)
	wantCode(t, err, "invalid")
}

func TestRequestNormalizesFileNameAndMime(t *testing.T) {
	p := goodPayload()
	p.Attachments = []protocol.File{{Name: "../a<b>.TXT", Mime: "Text/Plain; charset=utf-8", Data: []byte{1}}}
	_, files, err := Request(p)
	if err != nil {
		t.Fatal(err)
	}
	if got := files.Attachments[0]; got.Name != "..ab.TXT" || got.Mime != "text/plain" {
		t.Fatalf("got %+v", got)
	}
}

func TestRule(t *testing.T) {
	tests := []struct {
		name string
		in   protocol.RuleInput
		code string
	}{
		{"agent only", protocol.RuleInput{Pattern: "https://a.io/*", Agent: "x"}, ""},
		{"no target", protocol.RuleInput{Pattern: "https://a.io/*"}, "invalid"},
		{"blank target", protocol.RuleInput{Pattern: "p", Agent: "  "}, "invalid"},
		{"no pattern", protocol.RuleInput{Agent: "x"}, "invalid"},
		{"pattern at limit", protocol.RuleInput{Pattern: strings.Repeat("a", 500), Agent: "x"}, ""},
		{"pattern over limit", protocol.RuleInput{Pattern: strings.Repeat("a", 501), Agent: "x"}, "invalid"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Rule(tc.in)
			wantCode(t, err, tc.code)
		})
	}
}

func TestRuleTrimsAndClips(t *testing.T) {
	got, err := Rule(protocol.RuleInput{
		Pattern: "  https://a.io/*  ", Agent: strings.Repeat("a", 121), Space: strings.Repeat("s", 121), Folder: strings.Repeat("f", 301),
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Pattern != "https://a.io/*" || got.Agent != strings.Repeat("a", 120) ||
		got.Space != strings.Repeat("s", 120) || got.Folder != strings.Repeat("f", 300) {
		t.Fatalf("got %+v", got)
	}
}

func TestNumericBoundsAcceptTheEdgeAndRejectJustBeyond(t *testing.T) {
	setters := map[string]func(m *protocol.RequestMeta, v *float64){
		"position.x":               func(m *protocol.RequestMeta, v *float64) { m.Selector.Position.X = v },
		"position.y":               func(m *protocol.RequestMeta, v *float64) { m.Selector.Position.Y = v },
		"position.height":          func(m *protocol.RequestMeta, v *float64) { m.Selector.Position.Height = v },
		"position.visible_y":       func(m *protocol.RequestMeta, v *float64) { m.Selector.Position.VisibleY = v },
		"position.page_height":     func(m *protocol.RequestMeta, v *float64) { m.Selector.Position.PageHeight = v },
		"position.viewport_height": func(m *protocol.RequestMeta, v *float64) { m.Selector.Position.ViewportHeight = v },
		"position.width":           func(m *protocol.RequestMeta, v *float64) { m.Selector.Position.Width = v },
		"position.visible_x":       func(m *protocol.RequestMeta, v *float64) { m.Selector.Position.VisibleX = v },
		"position.page_width":      func(m *protocol.RequestMeta, v *float64) { m.Selector.Position.PageWidth = v },
		"position.viewport_width":  func(m *protocol.RequestMeta, v *float64) { m.Selector.Position.ViewportWidth = v },
		"position.ratio_y":         func(m *protocol.RequestMeta, v *float64) { m.Selector.Position.RatioY = v },
		"position.dpr":             func(m *protocol.RequestMeta, v *float64) { m.Selector.Position.DevicePixelRatio = v },
		"viewport.width":           func(m *protocol.RequestMeta, v *float64) { m.Viewport.Width = v },
		"viewport.dpr":             func(m *protocol.RequestMeta, v *float64) { m.Viewport.DevicePixelRatio = v },
		"viewport.scroll_x":        func(m *protocol.RequestMeta, v *float64) { m.Viewport.ScrollX = v },
		"viewport.scroll_y":        func(m *protocol.RequestMeta, v *float64) { m.Viewport.ScrollY = v },
	}
	bounds := []struct {
		field                string
		lo, hi, below, above float64
	}{
		{"position.x", -100_000, 100_000, -100_000.5, 100_000.5},
		{"position.y", -100_000, 100_000, -100_000.5, 100_000.5},
		{"position.width", 0, 100_000, -0.01, 100_000.5},
		{"position.height", 0, 100_000, -0.01, 100_000.5},
		{"position.visible_y", -100_000, 100_000, -100_000.5, 100_000.5},
		{"position.page_height", -100_000, 100_000, -100_000.5, 100_000.5},
		{"position.viewport_height", -100_000, 100_000, -100_000.5, 100_000.5},
		{"position.visible_x", -100_000, 100_000, -100_000.5, 100_000.5},
		{"position.page_width", -100_000, 100_000, -100_000.5, 100_000.5},
		{"position.viewport_width", -100_000, 100_000, -100_000.5, 100_000.5},
		{"position.ratio_y", 0, 1, -0.01, 1.01},
		{"position.dpr", 0, 16, -0.01, 16.1},
		{"viewport.width", 1, 100_000, 0.5, 100_000.5},
		{"viewport.dpr", 0.1, 16, 0.09, 16.1},
		{"viewport.scroll_x", -1_000_000, 1_000_000, -1_000_000.5, 1_000_000.5},
		{"viewport.scroll_y", -1_000_000, 1_000_000, -1_000_000.5, 1_000_000.5},
	}
	for _, b := range bounds {
		for _, v := range []float64{b.lo, b.hi} {
			m := goodMeta()
			setters[b.field](&m, f64(v))
			if _, err := Meta(m); err != nil {
				t.Errorf("%s at edge %v: %v", b.field, v, err)
			}
		}
		for _, v := range []float64{b.below, b.above} {
			m := goodMeta()
			setters[b.field](&m, f64(v))
			_, err := Meta(m)
			if verr, ok := err.(*Error); !ok || verr.Code != "invalid" { //nolint:errorlint // validate returns *Error directly
				t.Errorf("%s beyond edge %v: err = %v", b.field, v, err)
			}
		}
	}
}

func TestTextBoundsAcceptTheEdgeAndRejectJustBeyond(t *testing.T) {
	long := func(n int) string { return strings.Repeat("a", n) }
	tests := []struct {
		name   string
		mutate func(m *protocol.RequestMeta, n int)
		max    int
	}{
		{"selector tag", func(m *protocol.RequestMeta, n int) { m.Selector.Tag = long(n) }, 40},
		{"selector name", func(m *protocol.RequestMeta, n int) { m.Selector.Name = long(n) }, 120},
		{"selector xpath", func(m *protocol.RequestMeta, n int) { m.Selector.XPath = long(n) }, 2000},
		{"selector css", func(m *protocol.RequestMeta, n int) { m.Selector.CSS = str(long(n)) }, 500},
		{"selector text", func(m *protocol.RequestMeta, n int) { m.Selector.Text = str(long(n)) }, 80},
		{"path part", func(m *protocol.RequestMeta, n int) { m.Selector.Path = []string{long(n)} }, 80},
		{"target agent", func(m *protocol.RequestMeta, n int) { m.TargetAgent = str(long(n)) }, 120},
		{"extra item note", func(m *protocol.RequestMeta, n int) {
			m.ExtraItems = []protocol.ExtraItem{{Note: long(n), Selector: goodSelector()}}
		}, 2000},
		{"extra item selector tag", func(m *protocol.RequestMeta, n int) {
			item := protocol.ExtraItem{Selector: goodSelector()}
			item.Selector.Tag = long(n)
			m.ExtraItems = []protocol.ExtraItem{item}
		}, 40},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			at, over := goodMeta(), goodMeta()
			tc.mutate(&at, tc.max)
			tc.mutate(&over, tc.max+1)
			_, err := Meta(at)
			wantCode(t, err, "")
			_, err = Meta(over)
			wantCode(t, err, "invalid")
		})
	}
}

func TestMissingOrEmptyFieldsAreRejected(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(m *protocol.RequestMeta)
	}{
		{"scroll_x missing", func(m *protocol.RequestMeta) { m.Viewport.ScrollX = nil }},
		{"scroll_y missing", func(m *protocol.RequestMeta) { m.Viewport.ScrollY = nil }},
		{"viewport width missing", func(m *protocol.RequestMeta) { m.Viewport.Width = nil }},
		{"position empty", func(m *protocol.RequestMeta) { m.Selector.Position = &protocol.Position{} }},
		{"position x missing", func(m *protocol.RequestMeta) { m.Selector.Position.X = nil }},
		{"position ratio missing", func(m *protocol.RequestMeta) { m.Selector.Position.RatioX = nil }},
		{"position dpr missing", func(m *protocol.RequestMeta) { m.Selector.Position.DevicePixelRatio = nil }},
		{"css defined but empty", func(m *protocol.RequestMeta) { m.Selector.CSS = str("") }},
		{"text defined but empty", func(m *protocol.RequestMeta) { m.Selector.Text = str("") }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			m := goodMeta()
			tc.mutate(&m)
			_, err := Meta(m)
			wantCode(t, err, "invalid")
		})
	}
	m := goodMeta()
	m.Selector.CSS, m.Selector.Text = nil, nil
	if _, err := Meta(m); err != nil {
		t.Fatalf("absent css/text rejected: %v", err)
	}
}

func TestAttachmentNameThatSanitizesToNothingFallsBackToEk(t *testing.T) {
	p := goodPayload()
	p.Attachments = []protocol.File{{Name: "ö", Mime: "text/plain", Data: []byte{1}}}
	_, files, err := Request(p)
	if err != nil {
		t.Fatal(err)
	}
	if got := files.Attachments[0].Name; got != "ek" {
		t.Fatalf("attachment name = %q, want ek", got)
	}
	if files.Screenshot.Name != "a.png" {
		t.Fatalf("screenshot name = %q", files.Screenshot.Name)
	}
}
