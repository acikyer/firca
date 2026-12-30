<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/firca-yatay-koyu.png">
  <img src="docs/assets/firca-yatay.png" alt="Fırça" height="64">
</picture>

**Türkçe** | [English](README.en.md)

Herhangi bir web sayfasındaki öğeyi işaretle, notunu yaz ve **Herdr**'daki kodlama ajanına doğrudan gönder.

<img src="docs/assets/onizleme.png" alt="Fırça uzantısı bir web sayfasındaki öğeyi işaretleyip kodlama ajanına not gönderiyor" width="720">

# Fırça

Fırça, **Herdr (`herdr-app` / `herdr-core`)** üzerinde çalışan yapay zekâ kodlama ajanlarına (Claude Code, Codex, Antigravity vb.) günlük tarayıcından doğrudan görsel talimat göndermek için geliştirilmiş bir tarayıcı uzantısıdır.

> **Gereksinim:** Doğrudan ajana gönderim, ajan seçimi, site kuralları ve canlı durum takibi (sırada / çalışıyor / onay bekliyor / tamamlandı) **yalnızca Herdr (`herdr-app` + `hc`) ile çalışır**. Herdr kurulu veya açık değilse Fırça yine de tam talimatı hazırlayıp görselleri diske kaydeder ve istemi panona kopyalar.
>
> Durum: aktif geliştirme aşamasında. Arayüzler ve davranışlar değişebilir.

## Özellikler

- **Öğe ve alan seçimi:** Sayfada tek tıkla öğe seç veya **Alan seç** (`Shift + Sürükle`) ile dikdörtgen alan çiz.
- **Referans noktası seçimi:** Not kutusundan çıkmadan aynı sayfadan (**Referans seç**) veya başka bir Chrome sekmesinden (**Başka sekmeden**) canlı referans noktası seç; hedef ve referans ayrı başlıklar ve ayrı kırpılmış görsellerle ajana gider.
- **Çoklu seçim (`Shift + Tıkla`):** Birden fazla noktayı art arda seçip tek not kutusunda, her öğe için ayrı kırpılmış görselle tek mesajda gönder.
- **Sürüklenebilir kutu ve modal koruması:** Açılan not kutusunu üst çubuktan tutup ekranın istediğin yerine taşı; modal ve açılır menüler içindeki öğelere not yazarken menüler kapanmaz.
- **Dosya ekleme ve `Ctrl+V`:** Ataş ikonu, sürükle-bırak veya **`Ctrl+V`** ile panodaki ekran görüntülerini/dosyaları (`PNG, JPG, WebP, GIF, PDF, TXT, JSON`) nota ekle.
- **Ekran çözünürlüğü seçici:** Hem araç çubuğu popup'ından hem alt HUD çubuğundan mobil (`360×800`, `390×844`, `430×932` popup pencere), tablet (`768×1024`, `1024×768`) ve masaüstü (`1280×800`, `1440×900`, `1920×1080`) boyutlarına geçip tek tıkla sıfırla.
- **React bileşen ve kaynak dosya tespiti:** React uygulamalarında geçici ID'leri (`radix-`, `_r_` vb.) eler, bileşen yolunu ve geliştirme modunda kaynak dosya/satır numarasını doğrudan ajana iletir.
- **Canlı durum işaretleri:** Sırada, çalışıyor, onay bekliyor ve tamamlandı durumlarını ajan özetiyle birlikte sayfa üzerinde takip et.
- **Uzak makinedeki ajanlar:** Herdr’a ekli başka bir makinede (`hc machine ls`) çalışan ajanı listeden seç veya siteye sabitle. Görseller önce o makineye kopyalanır. Otomatik seçim, siteye sabitlemediğin sürece yalnız bu bilgisayardaki ajanlara gönderir.
- **Herdr olmadan da çalışır:** Herdr kapalıysa tam talimatı hazırlar, görselleri diske kaydeder ve istemi panona kopyalar.

## Kurulum

**Windows:** [Releases](https://github.com/acikyer/firca/releases/latest) sayfasından `firca-setup-windows-amd64.exe` (veya `-arm64`) dosyasını indirip çalıştır. Dosya imzasız olduğu için SmartScreen uyarı verebilir: **Ek bilgi → Yine de çalıştır** seçeneğini seç. Yönetici yetkisi gerekmez; ekrandaki üç adımı izle.

**macOS / Linux:**

```sh
curl -fsSL https://github.com/acikyer/firca/releases/latest/download/install.sh | sh
```

Betik işlemcine uygun `firca-setup` dosyasını indirir, `SHA256SUMS` ile doğrular ve çalıştırır. Bu yöntem karantina bayrağı eklemediği için Gatekeeper sessiz kalır. İkiliyi tarayıcıdan indirdiysen bir kez `xattr -d com.apple.quarantine firca-setup-macos-*` çalıştır.

`firca-setup` yerel programı ve uzantıyı kullanıcı klasörüne kopyalar, desteklenen tüm yüklü tarayıcılara kaydeder, uzantılar sayfasını açar ve uzantı klasör yolunu panona kopyalar. Son adımı sen yaparsın:

1. Sağ üstten **Geliştirici modu (Developer mode)** seçeneğini aç.
2. **Paketlenmemiş öğe yükle (Load unpacked)** butonuna tıkla.
3. Panodaki klasör yolunu açılan pencereye yapıştır:
   - **macOS:** **Cmd+Shift+G** yap, yapıştır (**Cmd+V**), **Enter**'a bas ve **Seç**'e tıkla (`Library` gizli olduğu için bu kısayol gerekir).
   - **Linux:** **Ctrl+L** yap, yapıştır (**Ctrl+V**), **Enter**'a bas ve klasörü seç.
   - **Windows:** Adres çubuğuna yapıştır (**Ctrl+V**) ve klasörü seç.

Neden elle yükleniyor: Chrome, Chrome Web Store dışındaki bir uzantıyı dış programların otomatik yüklemesine izin vermez; bu yüzden Geliştirici modu gerekir.

**Güncelleme:** `firca-setup` programını yeniden çalıştır, ardından uzantılar sayfasında Fırça kartındaki **↻** (yenile) düğmesine bas.

**Kaldırma:** `firca-setup uninstall` çalıştır ve uzantıyı tarayıcıdan kaldır. `--purge` eklemediğin sürece kayıtlı isteklerin diskte kalır.

**Desteklenen tarayıcılar:** Windows, macOS ve Linux'ta Google Chrome, Microsoft Edge, Brave ve Chromium; macOS ve Linux'ta Vivaldi ve Chrome Beta; macOS'ta Chrome Canary. Belirli tarayıcıları seçmek için `firca-setup --browser chrome,edge` kullanabilirsin.

## Nasıl çalışır?

Fırça iki parçadan oluşur:

- **Tarayıcı uzantısı** (`extension/`, Manifest V3, TypeScript).
- **Yerel program** (`host/`, Go): Uzantıyla [native messaging](https://developer.chrome.com/docs/extensions/develop/concepts/native-messaging) (stdin/stdout üzerinden uzunluk önekli JSON) aracılığıyla konuşur. HTTP sunucusu, açık port veya token yoktur.

Sayfada **Alt+Shift+F** (macOS'ta **Ctrl+Shift+F**) ya da araç çubuğu ikonuyla seçim modunu aç, öğeyi işaretle, notunu yaz ve gönder. Herdr açıksa çalışan ajanların listelenir ve seçtiğin ajana doğrudan iletilir.

## Gizlilik

Her şey kendi bilgisayarında kalır. Fırça kendi başına hiçbir ağ isteği yapmaz; uzak makinedeki bir ajan seçersen istem ve görseller Herdr üzerinden o makineye kopyalanır, kopyalar da aynı süre sonunda silinir (Unix makinelerde, makine erişilebilir olduğunda). İstekler ve görseller yerel diskte tutulur ve son hareketten **72 saat** sonra otomatik silinir; çalışan bir iş asla silinmez.

## Eski Fırça ile çakışma

Farklı kimliğe sahip eski Fırça uzantısı aynı kısayolu kullanır. Uzantılar sayfasından eski sürümü kaldır; `firca-setup` bulduğunda uyarı verir.

## Sorun giderme

- **Açılır pencerede "Yerel program kurulu değil":** `firca-setup`'ı tekrar çalıştır ve uzantıyı yenile (↻).
- **İstekler gönderilmek yerine panoya kopyalanıyor:** Herdr açık veya kurulu değildir.
- **Windows'ta Herdr açık ama "Herdr köprüsüne bağlanılamıyor" hatası:** `herdr-core` yönetici (elevated) terminalden veya SSH oturumundan başlatılmış olabilir. Yönetici terminalinde `hc server stop` çalıştırıp Herdr'ı normal (yönetici olmadan) aç. Detaylar `%APPDATA%\firca\host.log` dosyasındadır.
- **Uzantılar sayfası açılmadı:** `chrome://extensions` (veya `edge://extensions`, `brave://extensions`) adresini elle aç.

## Geliştiriciler için kurulum

Gereksinimler: Go (`host/go.mod` sürümü), Node 22+. Denetimler için [CONTRIBUTING.md](CONTRIBUTING.md) dosyasına bak.

```sh
npm ci
node scripts/build-setup.mjs --target windows/amd64   # veya linux/amd64, darwin/arm64 ...
```

Host üzerinde doğrudan çalışmak için: `cd host && go build -o dist/ ./cmd/firca-host`, `extension/dist` klasörünü paketlenmemiş olarak yükle ve `host/dist/firca-host install --browser chrome,edge` çalıştır (varsayılan `all`; farklı anahtar için `--extension-id <id>`). Kaldırmak için `firca-host uninstall`.

## Ticari markalar

Ajan ikonları yalnızca ilgili aracı tanımlamak için kullanılır; tüm ticari markalar kendi sahiplerine aittir. Ayrıntılar: [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).

## Lisans

[MIT](LICENSE)
