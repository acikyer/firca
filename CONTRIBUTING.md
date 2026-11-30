# Contributing

## Requirements

- Go, at the version in `host/go.mod`
- Node 22 or newer
- Chrome, for trying the extension

## Commands

Local program:

```sh
cd host
go vet ./...
go test -race ./...
golangci-lint run --config=../.golangci.yml ./...
govulncheck ./...
```

Extension (install from the repository root, then work inside `extension/`):

```sh
npm ci
cd extension
npx tsc --noEmit
npx eslint .
npx vitest run
npm run build
```

`package-lock.json` must only contain `registry.npmjs.org` addresses (CI checks this). If your npm is configured for a mirror, delete `package-lock.json` and `node_modules`, then run `npm install --registry=https://registry.npmjs.org/` to regenerate it.

## Pull requests

1. Fork the repository and create a branch.
2. Keep each pull request focused on one change and include tests for behavior changes.
3. Make sure the commands above pass; CI runs them on Linux, macOS and Windows.
4. Pull requests are squash-merged, so the PR title becomes the commit message.

## Commit messages

Write in English with a short subject in the imperative mood, for example `Add ping handler to host`. Add a body only when the reason is not obvious from the diff.
