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

Open `chrome://extensions`, enable Developer mode, choose **Load unpacked**, and select `extension/dist`. Copy the extension ID shown there, then register the host (from the repository root; use `firca-host.exe` on Windows):

```sh
host/dist/firca-host install --extension-id <extension-id>
```

Run `host/dist/firca-host uninstall` to undo the registration.

## Privacy

Everything stays on your machine, and Firca makes no network requests of its own. Today it stores nothing: the extension only checks that the local program answers.

Planned: when request storage is added, records and attachments will stay local and be deleted 24 hours after their last activity.

## License

[MIT](LICENSE)
