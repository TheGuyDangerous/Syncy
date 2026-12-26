# Contributing to Syncy

Thanks for helping. This page says how the project is organised and how to build it.

## Pick something

The [roadmap board](https://github.com/users/TheGuyDangerous/projects/4) shows every open issue with its wave, area and size. Take an issue whose dependencies are merged, and leave a comment so that nobody does the same work. [Good first issues](https://github.com/TheGuyDangerous/Syncy/labels/good%20first%20issue) need no knowledge of the rest.

## Rules

- Be respectful, see the [Code of Conduct](./CODE_OF_CONDUCT.md).
- Keep a pull request small: one issue, one change.
- Add tests and update the documents in the same pull request.
- No comments in code. Use clear names and put the reason in the commit message.
- Do not switch off a warning of a compiler or checker without giving the reason in the pull request.

## Branches

| Branch | Purpose |
| --- | --- |
| `main` | Always builds. Releases are tagged here. |
| `flutter` | The Android app, until it moves to `mobile/` in `main` ([#89](https://github.com/TheGuyDangerous/Syncy/issues/89)). |

Branch from `main`, open a pull request into `main`. Changes to the Android app go into `flutter` until the move.

## What you need

| Part | Tools |
| --- | --- |
| `engine/` | Go 1.26.2 or newer |
| `desktop/` | Go as above, Rust (stable), Node 22.22.2+, 24.15+ or 26+, and the [Tauri packages for your system](https://tauri.app/start/prerequisites/) |
| Android app | Flutter 3.24.3 and Java 17. It does not build with newer versions yet ([#89](https://github.com/TheGuyDangerous/Syncy/issues/89)). |

## Engine

```bash
cd engine
go build ./...
go vet ./...
go test ./...
gofmt -l .
```

`gofmt` should print nothing. CI runs the same steps on Windows, macOS and Linux, and the tests again with the race detector on Linux.

To try two devices on one computer, start two engines with their own folder and ports:

```bash
go run ./cmd/syncyd -data-dir /tmp/a -listen :23001 -api 127.0.0.1:23101
go run ./cmd/syncyd -data-dir /tmp/b -listen :23002 -api 127.0.0.1:23102
```

## Desktop app

```bash
cd desktop
npm ci
npm test
npm run tauri dev
```

`npm run tauri dev` builds the engine first and starts the app with it.

## Commits

Write what the commit does, in the imperative:

```
engine/versioning: match kept copies to one file name

Copies of notes.txt were counted as copies of notes and deleted with them.
```

Write `Fixes [#123](https://github.com/TheGuyDangerous/Syncy/issues/123)` in the pull request so that the issue closes by itself.

## Before you ask for a review

- [ ] The tests of the part you changed pass.
- [ ] New behaviour has a test, also for the unusual cases.
- [ ] README, ROADMAP and docs still tell the truth. A feature is marked as working only when a user can reach it and a test or a real run shows it.
- [ ] The [CHANGELOG](./CHANGELOG.md) has a line if users notice the change.
- [ ] The description says why, not only what.

## Bugs and security

Use the issue templates for bugs and ideas. **Never report a security problem in a public issue.** Follow [SECURITY.md](./SECURITY.md).
