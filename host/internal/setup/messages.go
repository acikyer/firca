package setup

import (
	"fmt"
	"strings"
)

// Language codes of the console texts.
const (
	LangEN = "en"
	LangTR = "tr"
)

// LangFromLocale picks the console language: any locale starting with "tr" is Turkish, the rest English.
func LangFromLocale(locale string) string {
	if len(locale) >= 2 && strings.EqualFold(locale[:2], "tr") {
		return LangTR
	}
	return LangEN
}

var texts = map[string]map[string]string{
	LangEN: {
		"host_written":     "Installed the local program: %s",
		"ext_written":      "Wrote the extension: %s",
		"registered":       "Registered with %s",
		"register_failed":  "Could not register with %s",
		"no_browser":       "No supported browser found. Install Chrome, Edge or Brave, or pass --browser.",
		"ping_ok":          "Check passed: the local program answered (version %s).",
		"ping_failed":      "The local program did not answer",
		"herdr_missing":    "Herdr is not installed; prompts will be copied to the clipboard.",
		"step_title":       "Last step (browsers do not allow this to be automated):",
		"step_1":           "1) Turn on Developer mode (top right).",
		"step_2":           "2) Click \"Load unpacked\".",
		"step_3":           "3) Paste the folder path (Ctrl+V) into the address bar of the window that opens and choose the folder.",
		"step_3_darwin":    "3) In the window that opens press Cmd+Shift+G, paste the folder path (Cmd+V), press Enter, then click Select.",
		"step_3_linux":     "3) In the window that opens press Ctrl+L, paste the folder path (Ctrl+V), press Enter, then choose the folder.",
		"step_folder":      "The extension folder is on your clipboard: %s",
		"step_folder_copy": "Copy this extension folder path: %s",
		"step_open":        "Asked %s to open %s; if it shows another page, type that address yourself.",
		"step_open_failed": "Could not open the browser; open %s yourself.",
		"step_other":       "Same steps in %s: open %s",
		"step_reload":      "Firca is already loaded in %s. Open %s and press the \u21bb button on the Firca card.",
		"step_moved":       "Firca is loaded in %s from another folder (%s). Remove it there, then load the folder above.",
		"old_firca":        "An older Firca with a different ID is loaded in %s; both would claim the same shortcut. Remove the old one.",
		"clip_failed":      "Could not copy to the clipboard",
		"pause":            "Press Enter to close.",
		"uninstalled":      "Removed Firca registrations and the installed program: %s",
		"uninstall_failed": "Could not remove %s",
		"data_kept":        "Your saved requests were kept at %s (use --purge to delete them).",
		"data_purged":      "Deleted your saved requests at %s.",
		"remove_extension": "Last step: remove the Firca extension in your browser's extensions page.",
		"uninstall_locked": "Firca is still running (the browser holds the local program). Close the browser and run firca-setup uninstall again.",
		"legacy_left":      "Could not clean the old install in %s; it will be removed the next time you run firca-setup",
		"no_assets":        "this build has no embedded program; build it with scripts/build-setup.mjs",
	},
	LangTR: {
		"host_written":     "Yerel program kuruldu: %s",
		"ext_written":      "Eklenti yazıldı: %s",
		"registered":       "%s için kaydedildi",
		"register_failed":  "%s için kayıt yapılamadı",
		"no_browser":       "Desteklenen tarayıcı bulunamadı. Chrome, Edge ya da Brave kur veya --browser ver.",
		"ping_ok":          "Doğrulama geçti: yerel program yanıt verdi (sürüm %s).",
		"ping_failed":      "Yerel program yanıt vermedi",
		"herdr_missing":    "Herdr kurulu değil; istemler panoya kopyalanacak.",
		"step_title":       "Son adım (tarayıcı bunun otomatik yapılmasına izin vermez):",
		"step_1":           "1) Sağ üstte Geliştirici modunu aç.",
		"step_2":           "2) \"Paketlenmemiş öğe yükle\"ye bas.",
		"step_3":           "3) Açılan pencerenin adres çubuğuna klasör yolunu yapıştır (Ctrl+V) ve klasörü seç.",
		"step_3_darwin":    "3) Açılan pencerede Cmd+Shift+G'ye bas, klasör yolunu yapıştır (Cmd+V), Enter'a bas, sonra Seç'e tıkla.",
		"step_3_linux":     "3) Açılan pencerede Ctrl+L'ye bas, klasör yolunu yapıştır (Ctrl+V), Enter'a bas, sonra klasörü seç.",
		"step_folder":      "Eklenti klasörü panonda: %s",
		"step_folder_copy": "Bu eklenti klasörü yolunu kopyala: %s",
		"step_open":        "%s içinde %s sayfası açılıyor; başka bir sayfa açılırsa adresi kendin yaz.",
		"step_open_failed": "Tarayıcı açılamadı; %s adresini kendin aç.",
		"step_other":       "%s için aynı adımlar: %s adresini aç",
		"step_reload":      "Fırça %s içinde zaten yüklü. %s sayfasını aç ve Fırça kartındaki \u21bb düğmesine bas.",
		"step_moved":       "Fırça %s içinde başka bir klasörden yüklü (%s). Onu orada kaldır, sonra yukarıdaki klasörü yükle.",
		"old_firca":        "%s içinde farklı kimlikli eski bir Fırça yüklü; ikisi aynı kısayolu ister. Eskisini kaldır.",
		"clip_failed":      "Panoya kopyalanamadı",
		"pause":            "Kapatmak için Enter'a bas.",
		"uninstalled":      "Fırça kayıtları ve kurulu program kaldırıldı: %s",
		"uninstall_failed": "%s kaldırılamadı",
		"data_kept":        "Kayıtlı isteklerin %s konumunda duruyor (silmek için --purge).",
		"data_purged":      "Kayıtlı isteklerin silindi: %s.",
		"remove_extension": "Son adım: tarayıcının eklentiler sayfasında Fırça eklentisini kaldır.",
		"uninstall_locked": "Fırça hâlâ çalışıyor (tarayıcı yerel programı tutuyor). Tarayıcıyı kapatıp firca-setup uninstall'ı yeniden çalıştır.",
		"legacy_left":      "%s içindeki eski kurulum temizlenemedi; firca-setup'ı bir sonraki çalıştırışında kaldırılır",
		"no_assets":        "bu derlemede gömülü program yok; scripts/build-setup.mjs ile derle",
	},
}

// message formats the text for key in lang; an unknown key is reported instead of hidden.
func message(lang, key string, args ...any) string {
	table, ok := texts[lang]
	if !ok {
		table = texts[LangEN]
	}
	format, ok := table[key]
	if !ok {
		return fmt.Sprintf("missing text %q", key)
	}
	return fmt.Sprintf(format, args...)
}

// PauseText is the "press Enter" line shown before a double-clicked console closes.
func PauseText(lang string) string { return message(lang, "pause") }
