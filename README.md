<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/firca-yatay-koyu.png">
  <img src="docs/assets/firca-yatay.png" alt="Firca" height="64">
</picture>

Mark an element on any web page, write a note, and send it to your coding agent.

<img src="docs/assets/onizleme.png" alt="Firca extension marking a button on a web page and sending a note to a coding agent" width="720">

# Firca

Firca lets you mark an element on any web page, write a note, and send the request to an AI coding agent.

> Status: early development. Interfaces and behavior will change.

## How it works

Firca has two parts:

- A **Chrome extension** (`extension/`, Manifest V3, TypeScript) that runs in the browser.
- A **local program** (`host/`, Go) that the extension talks to through Chrome [native messaging](https://developer.chrome.com/docs/extensions/develop/concepts/native-messaging). There is no HTTP server, no port and no token.

The extension starts the local program on demand and exchanges length-prefixed JSON messages over stdin/stdout. Today the pair only completes a `ping`/`pong` handshake; marking elements and delivery to agents are not implemented yet.

## Install (for developers)

Requirements: Go (version in `host/go.mod`), Node 22+, Google Chrome. Only Google Chrome is supported for now; other Chromium-based browsers are planned (a `--browser` option).

```sh
cd host
go build -o dist/ ./cmd/firca-host
```

Go adds the platform suffix itself, so this produces `dist/firca-host.exe` on Windows. Build the extension from the repository root:

```sh
npm ci
npm run build --workspace extension
```

Open `chrome://extensions`, enable Developer mode, choose **Load unpacked**, and select `extension/dist`. The extension ID is fixed, so register the host directly (from the repository root; use `firca-host.exe` on Windows):

```sh
host/dist/firca-host install
```

Run `host/dist/firca-host uninstall` to undo the registration. For a build signed with a different key, pass `--extension-id <id>`.

## Privacy

Everything stays on your machine, and Firca makes no network requests of its own. Today it stores nothing: the extension only checks that the local program answers.

Planned: when request storage is added, records and attachments will stay local and be deleted 24 hours after their last activity.

## Trademarks

Agent icons are used only to identify the matching tool; all trademarks belong to their owners. See [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).

## License

[MIT](LICENSE)
