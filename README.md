<div align="center">

# Syncy

![Syncy desktop app with the Dashboard and Folders screens](docs/images/syncy-desktop-banner.png)

**Keeps folders the same on your computers, directly from device to device.**

No cloud, no account, no subscription. Open source.

[![CI](https://github.com/TheGuyDangerous/Syncy/actions/workflows/ci.yml/badge.svg)](https://github.com/TheGuyDangerous/Syncy/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/TheGuyDangerous/Syncy?include_prereleases&sort=semver&label=release)](https://github.com/TheGuyDangerous/Syncy/releases)
[![License: MPL-2.0](https://img.shields.io/badge/License-MPL_2.0-brightgreen.svg)](./LICENSE)
[![Go](https://img.shields.io/badge/engine-Go-00ADD8.svg?logo=go&logoColor=white)](https://go.dev)
[![Desktop](https://img.shields.io/badge/desktop-Tauri-24C8DB.svg?logo=tauri&logoColor=white)](https://tauri.app)
[![Platforms](https://img.shields.io/badge/platforms-Windows%20%7C%20macOS%20%7C%20Linux-4c1.svg)](#platforms)

[Install](#install) · [What works](#what-works) · [Roadmap board](https://github.com/users/TheGuyDangerous/projects/4) · [Contributing](./CONTRIBUTING.md)

</div>

> [!WARNING]
> **Syncy is an early version. Keep another copy of your files.** Known faults can bring an old version of a file back over a newer one, and deleted files return. Fixing this comes first: see wave 1 to 5 of the [roadmap](./ROADMAP.md).

## What Syncy does

- Two devices pair with an invite code and connect directly, encrypted. There is no server in between.
- Only the changed parts of a file are sent, and every part is checked before it replaces the old file.
- Before a file is replaced, the old one is kept. When both sides changed a file, both versions are kept.
- The desktop app runs in the tray. The engine behind it can also run alone, without a window.

## What works

**Works**: it is in the app or the engine, and tests or a run with two devices show it.
**In progress**: a part works, the issue says what is missing.
**Planned**: not there yet.

### Sync

| Feature | Status | Issue |
| --- | --- | --- |
| Pair devices with an invite code | Works | |
| Encrypted connection, fixed identity per device | Works | |
| Send only the changed parts of a file | Works | |
| Two-way sync | In progress: new files and edits arrive, but a round stops after 99 files | [#85](https://github.com/TheGuyDangerous/Syncy/issues/85), [#91](https://github.com/TheGuyDangerous/Syncy/issues/91) |
| Check every file after the transfer | In progress: files are checked, two transfers of one file at once can clash | [#85](https://github.com/TheGuyDangerous/Syncy/issues/85) |
| Find devices on the local network | In progress: a device is contacted once, not again | [#92](https://github.com/TheGuyDangerous/Syncy/issues/92) |
| Sync over the internet | In progress: needs an open port or a router that opens one, off by default | [#92](https://github.com/TheGuyDangerous/Syncy/issues/92) |
| Keep both versions in a conflict | In progress: copies are kept, the choice in the app is missing | [#101](https://github.com/TheGuyDangerous/Syncy/issues/101), [#102](https://github.com/TheGuyDangerous/Syncy/issues/102) |
| More than two devices | In progress: an old device can bring old files back | [#101](https://github.com/TheGuyDangerous/Syncy/issues/101) |
| Send only and Receive only folders | Planned: the app shows the choice, the engine ignores it | [#86](https://github.com/TheGuyDangerous/Syncy/issues/86) |
| Pause a folder | Planned | [#86](https://github.com/TheGuyDangerous/Syncy/issues/86), [#93](https://github.com/TheGuyDangerous/Syncy/issues/93) |
| Sync at the moment a file changes, and Sync now | Planned | [#97](https://github.com/TheGuyDangerous/Syncy/issues/97) |
| Deleted and renamed files | Planned: deleted files come back | [#105](https://github.com/TheGuyDangerous/Syncy/issues/105) |
| Continue a broken transfer | Planned: it starts again | [#107](https://github.com/TheGuyDangerous/Syncy/issues/107) |
| Choose which friend gets which folder | Planned: every friend you accept gets every folder you add | [#106](https://github.com/TheGuyDangerous/Syncy/issues/106) |
| Leave out files (`.syncyignore`) | Planned | [#108](https://github.com/TheGuyDangerous/Syncy/issues/108) |
| Dates, permissions, empty folders | Planned | [#110](https://github.com/TheGuyDangerous/Syncy/issues/110) |
| Compression, several files at once, speed limits | Planned | [#111](https://github.com/TheGuyDangerous/Syncy/issues/111) |

Changes made while a device is away are not kept in a queue. The devices compare their folders when they meet again.

### Apps

| Feature | Status | Issue |
| --- | --- | --- |
| Desktop app with tray, light and dark themes | Works, but Quit leaves the engine running | [#90](https://github.com/TheGuyDangerous/Syncy/issues/90) |
| AI assistant with your own key: explain a conflict | Works, off by default | [#102](https://github.com/TheGuyDangerous/Syncy/issues/102) |
| AI assistant: look through the logs | Planned | [#99](https://github.com/TheGuyDangerous/Syncy/issues/99) |
| Earlier versions of a file | In progress: kept and listed, not yet restored from the app | [#98](https://github.com/TheGuyDangerous/Syncy/issues/98) |
| Sync state, progress and errors | In progress: the engine reports them, the app does not show them yet | [#94](https://github.com/TheGuyDangerous/Syncy/issues/94) |
| History and Logs screens | Planned | [#99](https://github.com/TheGuyDangerous/Syncy/issues/99) |
| Live picture of devices and transfers | Planned | [#109](https://github.com/TheGuyDangerous/Syncy/issues/109) |
| Engine without a window (`syncyd`) | Works | |
| Command line, service files, Docker image | Planned | [#104](https://github.com/TheGuyDangerous/Syncy/issues/104) |
| Android app | In progress: screens exist, it does not sync yet | [#89](https://github.com/TheGuyDangerous/Syncy/issues/89), [#100](https://github.com/TheGuyDangerous/Syncy/issues/100), [#103](https://github.com/TheGuyDangerous/Syncy/issues/103) |

### Platforms

| System | Engine | App | Installer |
| --- | --- | --- | --- |
| Windows, 64-bit | Works | Works | `.exe` and `.msi`, not signed |
| macOS, Apple silicon and Intel | Works | Works | `.dmg`, not signed |
| Linux, x86-64 | Works | Works | `.AppImage`, `.deb`, `.rpm` |
| Android | Planned ([#100](https://github.com/TheGuyDangerous/Syncy/issues/100)) | In progress ([#89](https://github.com/TheGuyDangerous/Syncy/issues/89)) | `.apk`, not usable yet |

The engine and the desktop app are built and tested on Windows, macOS and Linux for every change. There are no installers for ARM on Windows and Linux.

## Install

Download the file for your system from the [Releases](https://github.com/TheGuyDangerous/Syncy/releases) page. All releases are test versions. The newest one, v0.0.12-alpha, is older than the design in the picture above. To get that, [build it yourself](#build-it-yourself).

The installers are not signed yet ([#113](https://github.com/TheGuyDangerous/Syncy/issues/113)), so Windows and macOS warn you. Only go on when the file comes from the Releases page of this repository.

**Windows**

1. Run `Syncy_0.1.0_x64-setup.exe`.
2. When Windows shows "Windows protected your PC", choose **More info**, then **Run anyway**.

**macOS**

1. Open the `.dmg` and drag Syncy to Applications.
2. macOS refuses the first start and may call the app damaged, because it is not signed. Remove the download mark in Terminal and open it again:

   ```bash
   xattr -dr com.apple.quarantine /Applications/Syncy.app
   ```

**Linux**

```bash
chmod +x Syncy_0.1.0_amd64.AppImage && ./Syncy_0.1.0_amd64.AppImage
sudo apt install ./Syncy_0.1.0_amd64.deb
sudo dnf install ./Syncy-0.1.0-1.x86_64.rpm
```

One of the three is enough: the AppImage runs anywhere, the others are for Debian or Ubuntu and for Fedora.

**Android**

Do not install the `.apk` yet. It cannot connect to anything. See [#100](https://github.com/TheGuyDangerous/Syncy/issues/100).

### First sync

1. On the first device open **Devices** and copy the invite code.
2. On the second device choose **Add a friend** and paste the code. Accept the request on the first one.
3. On the first device add a folder under **Folders**. On the second one it shows up under **Sharing** (**Transfers** in v0.0.12), where you choose a place for it.
4. For now, turn on **Settings, Network, Internet** on both devices. They then compare their folders every 30 seconds, also at home. This asks your router to open a port. Without it, devices only sync once after the start ([#92](https://github.com/TheGuyDangerous/Syncy/issues/92)).

How this works over the internet and where it does not: [docs/remote-sync.md](./docs/remote-sync.md).

## Build it yourself

You need Go, Rust and Node, see [CONTRIBUTING.md](./CONTRIBUTING.md) for the versions.

```bash
git clone https://github.com/TheGuyDangerous/Syncy.git
cd Syncy/desktop
npm ci
npm run tauri build
```

The installers are then in `desktop/src-tauri/target/release/bundle/`.

The engine alone:

```bash
cd Syncy/engine
go build -o syncyd ./cmd/syncyd
./syncyd -data-dir ./data
```

It is controlled over HTTP on `127.0.0.1:22068` with the token from `data/api-token`. Other devices reach it on UDP port 22067.

## How it is built

```
Desktop app (Tauri, React)          Android app (Flutter, in progress)
            |
            |  HTTP with a token, on this computer only
            v
Engine (Go)
  folders -> index of file parts -> compare with the other device -> fetch parts -> check -> replace
  SQLite for folders, devices and what was synced
            |
            |  QUIC with TLS 1.3, straight to the other device
            v
Engine on the other device
```

| Part | Technology |
| --- | --- |
| Engine | Go |
| Connection | QUIC, TLS 1.3, an Ed25519 key per device |
| Finding devices | mDNS on the local network, invite code with addresses elsewhere |
| Data | SQLite, SHA-256, parts cut by content |
| Desktop app | Tauri 2 (Rust) with React |
| Android app | Flutter |

```
engine/     the sync engine
desktop/    the desktop app
docs/       protocol and internet sync
.github/    builds, tests, releases
```

The Android app is on the branch [`flutter`](https://github.com/TheGuyDangerous/Syncy/tree/flutter) until it moves to `mobile/` ([#89](https://github.com/TheGuyDangerous/Syncy/issues/89)).

More: [ARCHITECTURE.md](./ARCHITECTURE.md) and the [DeltaSync Protocol](./docs/protocol/dsp.md).

## Contributing

The [roadmap board](https://github.com/users/TheGuyDangerous/projects/4) shows what is open. Issues of one wave can be built side by side, and [good first issues](https://github.com/TheGuyDangerous/Syncy/labels/good%20first%20issue) need no knowledge of the rest. Start with [CONTRIBUTING.md](./CONTRIBUTING.md) and the [Code of Conduct](./CODE_OF_CONDUCT.md).

Found a security problem? Please report it in private, see [SECURITY.md](./SECURITY.md).

## License

[Mozilla Public License 2.0](./LICENSE).
