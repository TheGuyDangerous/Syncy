# Architecture

Syncy is a sync engine with separate apps. The engine is one Go program, `syncyd`. The desktop app starts it and talks to it over HTTP on the same computer. The Android app carries the same engine as a library and starts it in its own process.

This page describes what is in the code today. What is planned is marked with its issue. The order of the work is in [ROADMAP.md](./ROADMAP.md).

## Rules for the design

1. One job per package.
2. Everything important works without the internet and without an account.
3. Files go straight from device to device and nowhere else.
4. Input from other devices is not trusted. It is checked before use.
5. The core can be tested without a network or a real clock.
6. Extras such as the AI assistant are optional. The core does not need them.

## Overview

```
Desktop app                     Android app
     |                               |
     |   control API: HTTP and JSON with a token, 127.0.0.1 only
     v                               v
+-----------------------------------------------------------+
| daemon: starts everything, connects to devices            |
|                                                           |
|   syncengine -> scanner -> chunker, hashing               |
|       |                                                   |
|       +-> session: compare, fetch, check, replace         |
|       |      +-> conflict, versioning, fsafe              |
|       |                                                   |
|       +-> metadata: SQLite                                |
|                                                           |
|   protocol over transport: QUIC, TLS 1.3, identity        |
|   discovery: mDNS     invite, nat: other networks         |
+-----------------------------------------------------------+
```

## Packages

All engine code is in `engine/internal`, the program is in `engine/cmd/syncyd`, and `engine/mobile` is the library for the Android app.

| Package | Job |
| --- | --- |
| `daemon` | Starts the parts, accepts and opens connections, checks who may ask for what. |
| `embedded` | Starts the daemon inside another app, with the token and the device name the app gives it. |
| `api` | The [control API](./docs/control-api.md) for the apps. |
| `activity` | What the engine is doing right now: sync state, progress and live events. |
| `history` | Turns these events into the entries of the history and the lines of the log. |
| `logfile` | The log file `syncy.log`, with its size limit. |
| `syncengine` | Folders, devices, friends, and one sync round for a folder. |
| `session` | The two sides of a round: file list, file parts, checking and replacing. |
| `scanner` | Reads a folder into an index. Can also compare two indexes. |
| `chunker`, `hashing` | Cut a file into parts by its content and name each part by its SHA-256. |
| `protocol` | Messages and their framing, see [the protocol](./docs/protocol/dsp.md). |
| `transport`, `identity` | QUIC connections and the key of each device. |
| `discovery` | Finds devices on the local network with mDNS. |
| `netif` | The network addresses of this device. Android has its own way to ask for them. |
| `invite`, `nat` | Invite codes, and opening a port on the router. |
| `conflict` | Names for conflict copies. Version vectors exist but are not used yet ([#101](https://github.com/TheGuyDangerous/Syncy/issues/101)). |
| `versioning` | Keeps the last ten earlier copies of a replaced file. A copy gets its name when it is complete, with the time it was saved. Copies of older releases have the time of the file in their name; they count as saved before all others. Content that was saved before moves to the top instead of being saved twice. `session` restores a version the way it installs a received file. |
| `metadata` | The SQLite database. |
| `fsafe` | Checks paths. |
| `fswatch`, `monitor` | `fswatch` tells that something in a folder changed, `monitor` then looks through the folder and decides whether the other devices have to know. |
| `ai` | Requests to the AI provider the user has set up. |

## Database

| Table | Content |
| --- | --- |
| `devices` | Known devices: ID, name, trusted or not, addresses, last seen. |
| `folders` | Shared folders: ID, name, path, direction, paused, and the mark that the folder on the disk must have. |
| `agreed` | For each file and each other device: the hash of the version last seen there, and the time of the file here and there. The time here is set only when this device had the same content. Forgotten when the folder gets another path or another mark, and when the folder or the device is removed. |
| `files` | What the engine read last: the path, size, times, hash and parts of each file. Forgotten when the folder gets another path or another mark, and when it is removed. |
| `friend_requests` | Requests that wait for an answer. |
| `settings` | Settings of the engine. |
| `history` | Received files, finished syncs, conflicts, restored files and errors, with the names of folder and device at that time. At most 90 days and 20,000 entries. |

Each step that changes the database is one file in `engine/internal/metadata/migrations/`. The number at the start of its name is the version of the database after it. Take the next free number; a test fails when one is missing or used twice.

The engine looks at every file in every round, but reads only those whose size or time is not the one in `files`. The time of the last change that the system keeps counts too, so an edit that puts the old date back is noticed. A file saved less than two seconds before it was read is read once more in the next round, because some disks store the time only that exactly. The list is saved while a large folder is read, so a restart goes on where it was. Deleting the table is safe: the folder is read again and nothing is transferred.

Disks with exFAT or FAT keep no time of the last change. There, an edit that keeps both the size and the date is not noticed by itself. So the content is compared with the list again before a file is replaced and while its parts are sent. If it differs, the file stays as it is, is read again in the next round, and then both versions are kept as after any other conflict.

## One sync round

1. The daemon connects to each trusted device every 30 seconds, and at once when it shows up on the local network. After failures it waits up to four minutes. It uses the addresses found with mDNS and the saved ones. Saved addresses outside its own networks need the Internet setting. Both devices then tell each other their current addresses.
2. Both devices look through their folder, read what changed and build the list of files with the hash of each part. A file that is still being written is only named as waiting, see below. If the folder does not have its mark (`.syncy-folder`), it is not the one that was added, for example because its drive is away. Then the round stops for this folder.
3. The device that connected asks for the list of the other one and compares.
4. A file that differs is compared with what was agreed with this device before. The hash and the time must both be the same to count as unchanged. Unchanged there: keep the own file. Unchanged here: take the other one. Changed on both sides, or nothing agreed yet: store the other version as a conflict copy.
5. It fetches the parts it does not have, one file after the other, and checks each part.
6. It builds the file under a temporary name, checks the whole file, keeps the old one as an earlier version and then replaces it.
7. It stores what is agreed now, also when the round broke off. The other device does the same in its own round.

A file counts as complete when its size and time did not change for two seconds. A file that was just saved is watched for that long in the same round. A file that changes while it is read is not used and read again in the next round. If it changes again and again, or while it is watched, it has to rest for ten seconds. Three saves in a row do not wait for that, if the file rested for ten seconds before each of them. Until then neither device touches it. A file that never rests, such as a log, is sent as it is about every ten minutes, if a second look at the part that was read shows the same content. If it grows fast, like a recording, it waits longer: one more minute for each MiB, six hours at most. The engine remembers which states of such a file it handed out, so they do not come back as conflict copies.

### Between the rounds

- Each folder that sends has a watcher while it is not paused. It starts and stops when the folder is added, paused, removed or moved.
- After a change the engine collects for a moment, looks through the folder and compares it with the last look. If a complete file is new or different, it sends `FolderChanged` to the devices that are connected and may read the folder. They compare this one folder at once. A device that took files tells the others too.
- To be reachable for this, the device that connected keeps the connection open until its next round. A device that comes back, a new friend and, after a change of a folder, every device is contacted at once.
- A file that is saved again and again goes out between the rounds three times. After that it is left to the rounds until it rested for 30 seconds, and it counts anew after a minute of rest. A file that never rests is always left to the rounds. So a program that writes for a long time does not push out the earlier versions.
- A file that was removed or renamed here comes back in a round, as long as deletes are not sent, but not between the rounds.
- The pause between two looks is nine times as long as the last look worked, one second at least and 30 seconds at most.
- macOS needs an open file for everything that is watched, and the engine reads its events (kqueue) itself, because `fsnotify` does not notice new files beside a broken link and loses count when a folder is renamed. The engine uses a third of what the system allows. Linux has a limit for watched folders (`fs.inotify.max_user_watches`). A folder that does not fit is compared in the rounds only, and `GET /status` names it. The engine tries again every ten minutes.
- The rounds go on every 30 seconds as a safety net, for example for network drives that report nothing. Android folders are not watched, but the phone is told about changes like any other device.

`POST /sync` starts a round with all devices at once and also sends `FolderChanged`.

Deletes are not sent yet ([#105](https://github.com/TheGuyDangerous/Syncy/issues/105)). A broken transfer starts again ([#107](https://github.com/TheGuyDangerous/Syncy/issues/107)).

## On Android

- `mobile/android/engine.sh` builds `libsyncy.so` for arm64, armv7 and x86_64. Gradle runs it before every build.
- The app calls `SyncyStart` with a data folder, the name of the phone and the access token, and gets the address of the control API back. The API listens on the phone only, on a free port.
- The engine works with ordinary paths, so the app needs access to all files. **Never start the engine without this access:** Android then leaves files out of a listing without an error, and a folder looks emptier than it is.
- The access token is sealed with a key in the Android Keystore. The app takes no part in backups and device transfers, because a copied device key would make two phones one device.

## Security

- Each device has an Ed25519 key. Its device ID comes from the public key.
- Both sides prove their key in the TLS 1.3 handshake. Folders are only offered to devices the user has accepted.
- Devices connect directly, so the encrypted connection runs from end to end.
- File parts and whole files are checked against their hash.

See [SECURITY.md](./SECURITY.md).

## What is left out on purpose

- No cloud service, no hosted API, no accounts.
- No AI in the core.
