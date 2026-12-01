<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/firca-yatay-koyu.png">
  <img src="docs/assets/firca-yatay.png" alt="Firca" height="64">
</picture>

Mark an element on any web page, write a note, and send it to your coding agent.

<img src="docs/assets/onizleme.png" alt="Firca extension marking a button on a web page and sending a note to a coding agent" width="720">

# Firca

Firca lets you mark an element on any web page, write a note, and send the request to an AI coding agent.

> Status: early development. Interfaces and behavior will change.

## Install

**Windows:** download `firca-setup-windows-amd64.exe` (or `-arm64`) from [Releases](https://github.com/acikyer/firca/releases/latest) and run it. SmartScreen warns because the file is unsigned: choose **More info → Run anyway**. No administrator rights are needed. Then follow the three steps on screen.

**macOS / Linux:**

```sh
curl -fsSL https://github.com/acikyer/firca/releases/latest/download/install.sh | sh
```

The script downloads the right `firca-setup` for your CPU, checks it against `SHA256SUMS` and runs it. Downloading this way sets no quarantine flag, so Gatekeeper stays quiet. If you download the binary in a browser instead, run `xattr -d com.apple.quarantine firca-setup-macos-*` once.

`firca-setup` copies the local program and the extension into your user folder, registers the local program with every installed supported browser, opens the browser's extensions page and copies the extension folder path to your clipboard. Then you do the last step yourself:

1. Turn on **Developer mode** (top right).
2. Click **Load unpacked**.
3. Paste the folder path into the folder window:
   - **macOS:** press **Cmd+Shift+G**, paste (**Cmd+V**), press **Enter**, then click **Select**. The folder is under `Library`, which Finder hides, so this shortcut is the way in.
   - **Linux:** press **Ctrl+L**, paste (**Ctrl+V**), press **Enter**, then choose the folder.
   - **Windows:** paste (**Ctrl+V**) into the window's address bar and choose the folder.

Why by hand: Chrome does not let a program install an extension that is not in the Chrome Web Store, so Firca is distributed outside the store and Developer mode is required.

**Update:** run `firca-setup` again, then press ↻ on the Firca card in the extensions page.

**Uninstall:** run `firca-setup uninstall`, then remove the extension from the browser. Your saved requests stay on disk unless you add `--purge`.

**Supported browsers:** Google Chrome, Microsoft Edge, Brave and Chromium on Windows, macOS and Linux; Vivaldi and Chrome Beta on macOS and Linux; Chrome Canary on macOS. Choose a subset with `firca-setup --browser chrome,edge`. Other Chromium browsers (Opera, Arc) are not registered because their native messaging locations are not documented.

## How it works

Firca has two parts:

- A **browser extension** (`extension/`, Manifest V3, TypeScript).
- A **local program** (`host/`, Go) that the extension talks to through [native messaging](https://developer.chrome.com/docs/extensions/develop/concepts/native-messaging): length-prefixed JSON over stdin/stdout. There is no HTTP server, no port and no token.

Pick an element on a page (**Alt+Shift+F**, **Ctrl+Shift+F** on macOS, or the toolbar button), write a note and send it. With Herdr running, Firca lists your coding agents and sends the request to the one you choose. Without Herdr, Firca writes the full prompt, saves attachments to disk and copies the prompt to your clipboard so you can paste it into any agent.

## Privacy

Everything stays on your machine. Firca makes no network requests of its own. Requests and attachments are stored locally and deleted 24 hours after their last activity; a running job is never deleted. Screenshots of a finished job are deleted at once.

## Conflict with the old Firca

An older Firca extension with a different ID uses the same shortcut. Remove it from the extensions page; `firca-setup` warns when it finds one.

## Troubleshooting

- **"Local program not installed" in the popup:** run `firca-setup` again and reload the extension (↻).
- **Requests are copied instead of sent:** Herdr is not running or not installed.
- **The extensions page did not open:** open `chrome://extensions` (or `edge://extensions`, `brave://extensions`) yourself.

## Install for developers

Requirements: Go (version in `host/go.mod`), Node 22+. See [CONTRIBUTING.md](CONTRIBUTING.md) for checks.

```sh
npm ci
node scripts/build-setup.mjs --target windows/amd64   # or linux/amd64, darwin/arm64 ...
```

To work on the host directly: `cd host && go build -o dist/ ./cmd/firca-host`, load `extension/dist` unpacked, then run `host/dist/firca-host install --browser chrome,edge` (default `all` = installed browsers; `--extension-id <id>` for a build with another key). `firca-host uninstall` undoes it.

## Trademarks

Agent icons are used only to identify the matching tool; all trademarks belong to their owners. See [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).

## License

[MIT](LICENSE)
