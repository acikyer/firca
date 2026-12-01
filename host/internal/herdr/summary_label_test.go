package herdr

import (
	"context"
	"os"
	"strconv"
	"strings"
	"testing"
)

const testLabel = "Fırça özeti aaaaaaaa:"

func summaryOf(t *testing.T, text, label string) string {
	t.Helper()
	f := newFake()
	f.ReadText = text
	return f.client().Summary(context.Background(), "t5", label)
}

func TestSummaryLabelMatching(t *testing.T) {
	tests := []struct {
		name string
		text string
		want string
	}{
		{"omp format no prefix", "iş\nbitti\nFırça özeti aaaaaaaa: Düğme düzeltildi.", "Düğme düzeltildi."},
		{"claude bullet prefix", "❯ istem\n● 1\n  2\n  Fırça özeti aaaaaaaa: Sayıları yazdım.", "Sayıları yazdım."},
		{"bullet before label itself", "● Fırça özeti aaaaaaaa: Tek satır.", "Tek satır."},
		{"wrapped over two lines", "● Fırça özeti aaaaaaaa: Düğmenin rengini ve\n  yazısını düzelttim.", "Düğmenin rengini ve yazısını düzelttim."},
		{"wrapped over three lines", "● Fırça özeti aaaaaaaa: Birinci parça,\n  ikinci parça ve\n  üçüncü parça.\n\n  başka satır", "Birinci parça, ikinci parça ve üçüncü parça."},
		{"wrapped stops at bullet", "Fırça özeti aaaaaaaa: Cümle burada bitti.\n● Yeni madde", "Cümle burada bitti."},
		{"wrapped stops at decoration", "Fırça özeti aaaaaaaa: Bitti.\n────────\nbaşka", "Bitti."},
		{"prompt echo placeholder last is skipped", "Fırça özeti aaaaaaaa: Gerçek cümle.\n❯ istem Fırça özeti aaaaaaaa: <ne yaptığını anlatan tek cümle>", "Gerçek cümle."},
		{"echo wrapped to line start is skipped", "Fırça özeti aaaaaaaa: Gerçek.\nFırça özeti aaaaaaaa: <ne yaptığını\nanlatan tek cümle></hc>", "Gerçek."},
		{"bold label", "● **Fırça özeti aaaaaaaa:** Kalın etiket.", "Kalın etiket."},
		{"bold whole line", "**Fırça özeti aaaaaaaa: Kalın satır.**", "Kalın satır."},
		{"italic pair", "_Fırça özeti aaaaaaaa: Eğik cümle._", "Eğik cümle."},
		{"backtick wrapped label", "`Fırça özeti aaaaaaaa:` Etiket kodlanmış.", "Etiket kodlanmış."},
		{"inline code kept", "Fırça özeti aaaaaaaa: `main.go` düzeldi.", "`main.go` düzeldi."},
		{"trailing inline code kept", "Fırça özeti aaaaaaaa: Hata `main.go`", "Hata `main.go`"},
		{"leading underscore name kept", "Fırça özeti aaaaaaaa: _config.yml dosyasını düzelttim.", "_config.yml dosyasını düzelttim."},
		{"two bold spans are not one pair", "Fırça özeti aaaaaaaa: **a** ve **b**", "**a** ve **b**"},
		{"bold label then trailing inline code", "● **Fırça özeti aaaaaaaa:** Hata `main.go`", "Hata `main.go`"},
		{"closed bold label keeps sentence bold", "● **Fırça özeti aaaaaaaa:** Hata **kritik**", "Hata **kritik**"},
		{"closed backtick label keeps sentence code", "`Fırça özeti aaaaaaaa:` Hata `main.go`", "Hata `main.go`"},
		{"closed underscore label keeps sentence emphasis", "_Fırça özeti aaaaaaaa:_ Dosya _config_", "Dosya _config_"},
		{"whole line bold with period", "**Fırça özeti aaaaaaaa: Cümle.**", "Cümle."},
		{"sentence only bold", "Fırça özeti aaaaaaaa: **Tamamını kalın yazdım.**", "Tamamını kalın yazdım."},
		{"sentence only italic", "Fırça özeti aaaaaaaa: _Eğik yazdım._", "Eğik yazdım."},
		{"sentence only double underscore", "Fırça özeti aaaaaaaa: __Altı çizili.__", "Altı çizili."},
		{"stops at table row", "Fırça özeti aaaaaaaa: Düğmeyi düzelttim.\n| Dosya | Değişiklik |\n|---|---|\n| a.css | renk |", "Düğmeyi düzelttim."},
		{"stops at code fence", "Fırça özeti aaaaaaaa: Düğmeyi düzelttim.\n```diff\n- eski", "Düğmeyi düzelttim."},
		{"stops at numbered dot", "Fırça özeti aaaaaaaa: Düğmeyi düzelttim.\n1. birinci\n2. ikinci", "Düğmeyi düzelttim."},
		{"stops at numbered paren", "Fırça özeti aaaaaaaa: Düğmeyi düzelttim.\n1) birinci", "Düğmeyi düzelttim."},
		{"stops at plus bullet", "Fırça özeti aaaaaaaa: Düğmeyi düzelttim.\n+ eklenen", "Düğmeyi düzelttim."},
		{"stops at claude tool result", "Fırça özeti aaaaaaaa: Düğmeyi düzelttim.\n⎿  Read 3 files", "Düğmeyi düzelttim."},
		{"stops at claude footer", "Fırça özeti aaaaaaaa: Düğmeyi düzelttim.\n✻ Brewed for 3s · done 16:30", "Düğmeyi düzelttim."},
		{"stops at omp footer top", "Fırça özeti aaaaaaaa: Düğmeyi düzelttim.\n╭── π > Grok > $0.00 ▶───4%───╮", "Düğmeyi düzelttim."},
		{"stops at omp footer bottom", "Fırça özeti aaaaaaaa: Düğmeyi düzelttim.\n╰─   ─╯", "Düğmeyi düzelttim."},
		{"stops at next prompt echo", "Fırça özeti aaaaaaaa: Düğmeyi düzelttim.\n<hc from=\"t1 agent\">[Fırça] sonraki", "Düğmeyi düzelttim."},
		{"number without marker continues", "Fırça özeti aaaaaaaa: Toplam\n12 dosya değişti.", "Toplam 12 dosya değişti."},
		{"unpaired star kept", "Fırça özeti aaaaaaaa: *önemli not", "*önemli not"},
		{"gemini bullet", "✦ Fırça özeti aaaaaaaa: Düğmeyi düzelttim.", "Düğmeyi düzelttim."},
		{"codex bullet", "• Fırça özeti aaaaaaaa: Codex bitti.", "Codex bitti."},
		{"wrap starts with backtick", "● Fırça özeti aaaaaaaa: Kaydet düğmesinin rengini\n  `src/ui/button.css` dosyasında düzelttim.", "Kaydet düğmesinin rengini `src/ui/button.css` dosyasında düzelttim."},
		{"wrap starts with slash", "Fırça özeti aaaaaaaa: Rengi\n/src/ui altında düzelttim.", "Rengi /src/ui altında düzelttim."},
		{"wrap starts with dot", "Fırça özeti aaaaaaaa: Ayarı ekledim:\n.env.example güncellendi.", "Ayarı ekledim: .env.example güncellendi."},
		{"wrap starts with curly quote", "Fırça özeti aaaaaaaa: Düğme metnini\n“Kaydet” olarak değiştirdim.", "Düğme metnini “Kaydet” olarak değiştirdim."},
		{"wrap starts with bracket", "Fırça özeti aaaaaaaa: Düğmeyi düzelttim, ayrıntı\n[README] içinde.", "Düğmeyi düzelttim, ayrıntı [README] içinde."},
		{"wrap stops at dash bullet", "Fırça özeti aaaaaaaa: Bitti.\n- sonraki madde", "Bitti."},
		{"wrap stops at gemini bullet", "Fırça özeti aaaaaaaa: Bitti.\n✦ yeni yanıt", "Bitti."},
		{"dash without space continues", "Fırça özeti aaaaaaaa: Aralık 1\n-2 arası.", "Aralık 1 -2 arası."},
		{"label mid line does not match", "ben Fırça özeti aaaaaaaa: Ortada geçiyor\nikinci\nüçüncü\ndördüncü\nbeşinci\naltıncı", "ikinci\nüçüncü\ndördüncü\nbeşinci\naltıncı"},
		{"two ids picks own", "Fırça özeti aaaaaaaa: birinci.\nFırça özeti bbbbbbbb: ikinci.\nbaşka satır", "birinci."},
		{"latest of same id", "Fırça özeti aaaaaaaa: eski.\naraya\nFırça özeti aaaaaaaa: yeni.", "yeni."},
		{"inside ansi", "x\n\x1b[1m\x1b[32mFırça özeti aaaaaaaa:\x1b[0m renkli.\x1b[0m", "renkli."},
		{"no label falls back", "bir\niki\nüç\ndört\nbeş\naltı\nFırça özeti bbbbbbbb: başkasının", "üç\ndört\nbeş\naltı\nFırça özeti bbbbbbbb: başkasının"},
		{"label without sentence falls back", "bir\nFırça özeti aaaaaaaa:", "bir\nFırça özeti aaaaaaaa:"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := summaryOf(t, tc.text, testLabel); got != tc.want {
				t.Fatalf("summary = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSummaryClipsLongSentence(t *testing.T) {
	got := summaryOf(t, "Fırça özeti aaaaaaaa: "+strings.Repeat("x", 600), testLabel)
	if len(got) != summaryMaxUnits {
		t.Fatalf("length = %d", len(got))
	}
}

func TestLabelSearchReadsDeepHistoryAndTailReadsOld18Lines(t *testing.T) {
	f := newFake()
	f.ReadText = "Fırça özeti aaaaaaaa: derin."
	f.client().Summary(context.Background(), "t5", testLabel)
	if got := f.ReadArgs; len(got) != 4 || got[3] != "400" {
		t.Fatalf("label read args = %v", got)
	}
	f.ReadText = "etiketsiz"
	f.client().Summary(context.Background(), "t5", testLabel)
	if got := f.ReadArgs; len(got) != 4 || got[3] != "18" {
		t.Fatalf("tail read args = %v", got)
	}
}

func TestUnlabeledTailUsesOnlyTheLast18Lines(t *testing.T) {
	var lines []string
	for i := 1; i <= 100; i++ {
		lines = append(lines, "eski istek cevabi "+strconv.Itoa(i))
	}
	text := strings.Join(lines, "\n") + "\n" + strings.Repeat("────\n", 17) + "son satir"
	if got := summaryOf(t, text, testLabel); got != "son satir" {
		t.Fatalf("summary = %q", got)
	}
	if got := f2Tail(t, text); got != "son satir" {
		t.Fatalf("tail = %q", got)
	}
}

func f2Tail(t *testing.T, text string) string {
	t.Helper()
	f := newFake()
	f.ReadText = text
	return f.client().Tail(context.Background(), "t5")
}

func TestSummaryOnRealTerminalReads(t *testing.T) {
	for _, file := range []string{"real_cc.txt", "real_omp.txt"} {
		raw, err := os.ReadFile("testdata/" + file) // #nosec G304 -- fixed testdata paths
		if err != nil {
			t.Fatal(err)
		}
		first := summaryOf(t, string(raw), "Fırça özeti aaaaaaaa:")
		second := summaryOf(t, string(raw), "Fırça özeti bbbbbbbb:")
		if !strings.HasPrefix(first, "1'den 12'ye kadar sayıları") || strings.Contains(first, "<") || strings.Contains(first, "Fırça özeti") {
			t.Fatalf("%s first = %q", file, first)
		}
		if !strings.HasPrefix(second, "Türkiye'nin başkentini") || strings.Contains(second, "<") || strings.Contains(second, "Fırça özeti") {
			t.Fatalf("%s second = %q", file, second)
		}
	}
}
