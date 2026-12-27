# Changelog

All notable changes to this project are documented here. The format is based on
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project aims
to follow [Semantic Versioning](https://semver.org/spec/v2.0.0.html) once it
reaches its first release.

## [Unreleased]

## [0.2.0-alpha] - 2026-12-27

An early version for trying out. **Keep another copy of your files.**

**New since 0.0.12**
- A saved file is on your other devices after a few seconds
- The Dashboard shows what is syncing, what is left and what went wrong
- Earlier versions of a file can be restored in the app
- Pause, rename and change the direction of a folder
- History and Logs are filled
- The Android app syncs while it is open
- Many faults that could bring back an old file or stop a sync are fixed

**Good to know**
- Install it on all your devices. Older versions work with it, but slowly, and they keep their old faults.
- Files that you delete or rename come back from the other device (#105).
- With three or more devices, one that was away for long can bring back old files (#101).
- The Mac and Windows apps are not signed yet, so the system warns you at the first start (#113).
- If Android refuses the update, remove the old app first (#112).

### Added
- **Files sync when they are saved.** Folders are watched, and a saved file is on the
  other devices of the network after a few seconds instead of up to 30. The regular
  comparison stays as a safety net. The Dashboard says so when a folder has more
  files than the system can watch.
- Sync now on the Dashboard, and `POST /sync` and `POST /folders/{id}/sync` in the
  engine. The answer names the devices that could not be reached.
- **History and Logs are filled.** History lists received files, finished syncs,
  conflicts, restored files and errors with folder, device and time, up to 90
  days or 20,000 entries back. Logs shows what the engine did and why something
  failed. Both have a filter and Copy, and stay after a restart. With an AI
  assistant set up, a button in Logs sends it the lines you see and nothing else.
  The engine keeps its log in `syncy.log` in its data folder, at most 2 MB,
  without file contents, tokens or keys. New routes: `GET /history` and
  `GET /logs`.
- **The Android app syncs.** It carries the engine, pairs by invite code or QR code
  and keeps the folders you choose in sync while it is open.
- The desktop app shows whether your files are up to date. The Dashboard counts
  down the files and the size that are left, says when the last sync was, and
  names the folder and the reason when a sync fails. The line below your name
  says the same on every screen, and each device shows its last sync.
- Each folder in the desktop app has buttons to pause and resume it, to edit its
  name and direction, and to show it in Finder, File Explorer or the file manager.
  The engine has `PATCH /folders/{id}` for the same changes.
  When a Send only folder starts to take changes again, a file that differs on
  both sides is kept twice.
- The engine reports what it is doing. `GET /status` now has the state of each
  folder and device (idle, syncing, up to date or failed) with the last success,
  files and bytes left, speed and last error, and says whether the sync port is
  open. `GET /events` sends the same as live events. Sync errors are no longer
  dropped. See `docs/control-api.md`.
- Initial project foundation: README, architecture overview, roadmap, license
  (MPL‑2.0), contribution guide, security policy and code of conduct.
- Continuous integration skeleton and issue / pull‑request templates.
- DeltaSync Protocol (DSP) design notes.
- Go engine module bootstrap: the `syncyd` daemon entry point and a
  `buildinfo` package (with tests). CI now builds and tests the engine on
  Windows, macOS and Linux, running the race detector on Linux.
- `hashing` package: SHA-256 content identifiers (`Hash`) with helpers to hash
  bytes, strings, readers and files, plus hex parsing and text marshalling for
  storage. Verified against known SHA-256 test vectors.
- `chunker` package: deterministic content-defined chunking using a rolling
  gear hash with configurable Min/Avg/Max sizes. Streams with bounded memory
  and is shift-resistant, so a small edit only re-chunks nearby data — the
  basis for block-level delta sync. Tested for coverage, size bounds,
  determinism, streaming/byte parity and shift resistance.
- `core` package: shared domain types (`Device`, `Folder`, `SyncDirection`)
  used across the engine.
- `metadata` package: SQLite-backed store (pure-Go `modernc.org/sqlite`, no
  cgo) with a versioned migration runner and CRUD for devices and folders.
  WAL journaling, foreign keys and a busy timeout are enabled. Tested for
  migration idempotency, round-trips, upsert semantics and not-found paths.
- `hashing.Hasher`: an incremental `io.Writer` hasher, so a file can be
  whole-file hashed in the same pass it is chunked.
- `scanner` package: walks a folder into a content-addressed `Index` (per file:
  size, mtime, mode, whole-file hash and content-defined blocks). Paths are
  relative and slash-separated for cross-platform consistency; supports a skip
  predicate for ignore rules. Tested for correctness, determinism, empty files,
  skipping and error paths.
- `scanner.Diff`: compares two indexes into a deterministic change set
  (added / modified / deleted) and detects renames and moves by matching
  identical non-empty content, so a moved file transfers no data.
- `fswatch` package: a native, recursive filesystem watcher (fsnotify) that
  picks up new subdirectories and emits debounced batches of changed paths.
- `monitor` package: ties the watcher, scanner and diff together into a live
  stream of change sets for a folder, with a baseline index on startup. Tested
  end-to-end for create, delete and rename detection.
- `identity` package: per-device Ed25519 identity with a device ID derived from
  the public key, PKCS#8 persistence, a self-signed TLS certificate, and
  mutual-TLS configs that authenticate peers by pinning their device ID.
- Desktop application scaffold (`desktop/`): Tauri 2 shell with a React +
  TypeScript front-end and a dark, minimal window.
- Desktop bundles the `syncyd` engine as a **Tauri sidecar**: a build script
  compiles the Go daemon for the host target triple, the app spawns it on
  startup pointing at a per-user data directory, and a `daemon_info` command
  exposes the local control API base URL and token to the front-end.
- Desktop UI foundation: a premium, dark‑first (light‑capable) interface — a
  typed control‑API client with graceful offline handling, an app shell with a
  sidebar (Dashboard, Devices, Folders, Transfers, History, Versions, Conflicts,
  Logs, Settings), a status‑colour design system, and working Dashboard,
  Folders (add/remove), Devices, Conflicts and Settings (theme, AI‑provider
  BYOK, about) screens wired to the daemon.
- Desktop **system tray** with a menu (Open, Quit) and left‑click to open the
  window, plus **close‑to‑tray**: closing the window hides it and keeps the
  engine running in the background, so only Quit fully exits.
- Desktop **launch at login**: a "Start Syncy at login" toggle in Settings →
  General registers/unregisters the app to start in the background at sign‑in.
- Desktop **Versions** screen: pick a folder and a file path to browse the
  recovered earlier copies of that file (timestamp, size, when it changed),
  wired to the engine's version history. Completes the desktop app (M6).
- `transport` package: authenticated QUIC transport (quic-go) built on the
  device identity's mutual-TLS configs. Connections expose the peer's device ID
  and multiplexed streams. Tested with a loopback handshake, peer-ID
  verification, bidirectional data exchange and peer rejection.
- `protocol` package: the DeltaSync Protocol (DSP) wire format — length-prefixed
  framing with a strict maximum frame size, the message types (Hello,
  FolderSummary, IndexUpdate, BlockRequest, BlockData, Ack, Ping/Pong, Error),
  and raw block-data encoding. Tested for round-trips and rejection of
  oversized, truncated and malformed frames.
- `session` package: DeltaSync reconciliation over the QUIC transport. A device
  serves its folder index and blocks and pulls missing files from a peer,
  reusing blocks it already has locally (delta + dedup by hash), verifying every
  block and the whole-file hash, then atomically replacing the file. Two-node
  loopback integration tests sync real files end-to-end, including delta reuse
  of shared blocks and skipping up-to-date files.
- `versioning` package: keeps recoverable, timestamped copies of files before
  they are overwritten or deleted, with listing, restore and pruning to a
  configurable maximum number of versions per file.
- `conflict` package: per-file version vectors that classify two file histories
  as equal, one ahead of the other, or concurrent (a real conflict), plus
  merge and conflict-copy naming.
- The sync session can now archive a file into the version store before it is
  overwritten (`session.WithVersioning`), so an incoming change never silently
  discards the previous content.
- `syncengine` package: an `Engine` facade that manages folders and devices
  (persisted in the metadata store), and `Converge`, which serves the local
  folder while pulling the peer's so two devices bidirectionally reach the union
  of their newest files. Verified with a two-node convergence integration test.
- Conflict handling in the sync session (`WithBaseline` + `WithConflictNaming`):
  when both sides changed a file since the last sync, the incoming version is
  written as a `.sync-conflict-…` copy instead of overwriting local changes; a
  file only changed on one side fast-forwards, and a locally-ahead file is kept.
- Persisted last-synced baseline (metadata schema v3) wired into `Engine.Sync`,
  which scans a folder, converges with a peer using the baseline for conflict
  detection and version history, then records the new baseline. A two-round
  integration test verifies baselines persist and concurrent edits produce a
  conflict copy — completing the sync engine (M4).
- `api` package: a loopback HTTP + JSON control API with bearer-token auth,
  exposing status, folder management (list / add / remove), devices, conflicts
  and per-file version history — the surface the desktop and mobile clients
  drive. Includes `Engine.Conflicts` and `Engine.FolderVersions`.
- `discovery` package: LAN‑first device discovery over mDNS / DNS‑SD — a device
  advertises its ID and QUIC port and browses for peers, so devices find each
  other with no configuration.
- `session.Serve` now dispatches by the requested folder (`FolderSource`), so a
  single connection can serve every folder a device shares.
- `daemon` package and a wired `syncyd`: the engine runs as a real background
  service — it loads/creates the device identity and metadata store, listens for
  QUIC connections (accepting only trusted, paired devices), announces and
  discovers peers over mDNS, syncs shared folders with discovered trusted peers,
  and serves the token-authenticated control API. Graceful shutdown on
  SIGINT/SIGTERM; data directory, listen and API addresses are configurable.
  Completes the daemon and M5.

### Changed
- The engine reads only files that changed. It keeps the size, times, hash and
  parts of each file in its database, so a round over an unchanged folder costs
  very little, also after a restart. Folders that are synced already are read
  once and nothing is sent again.
- A file that never rests, such as a log, is only sent when it did not change in
  the part that was read, so old and new content are never mixed.
- A file is compared with what the engine knows about it once more before a newer
  version replaces it. If it has other content, both versions are kept.
- **Redesigned desktop app** with complete light and dark themes. The window is
  now two surfaces, a quiet sidebar and one rounded panel, with system fonts,
  one neutral main button per screen and colour only where something needs you.
- **Native window on macOS**: the system draws the frame, so the window has real
  rounded corners, a shadow, traffic lights and full screen. Windows and Linux
  keep an undecorated window with drawn buttons and the system's shadow and
  resize edges. The window frame follows the theme picked in the app.
- The Dashboard title says whether anything needs you: conflicts first, then
  connection requests, then what is missing to get started.
- "Transfers" is now called **Sharing**, because it lists what you and your
  friends share. Friends who were away are asked again by themselves.
- Adding a folder and adding a friend are dialogs, and finished actions show a
  short message. A request to a friend who is away can be closed while it is still
  being sent. Conflicts name the file, its folder, and the device and time at which
  the conflict copy was saved.
- Screens open with the data they had last and refresh in place. Dashboard,
  Folders and Conflicts now refresh by themselves too. A refresh waits for a slow
  answer, the sidebar and the screens share one search for conflicts, and nothing
  is asked while the window is hidden.
- The sidebar keeps its labels in small windows, shows open conflicts and
  requests, and opens Settings with Cmd/Ctrl+comma. On macOS this is also in the
  app menu, and the Help menu leads to the project page. The desktop front-end has
  component tests and a contrast check for every theme, both run in CI.
- **Your name and an avatar** are at the bottom of the sidebar and open Settings,
  where a new first section, Profile, edits both. They stay on this device. One
  line below the name says what matters now: conflicts, requests, or that the
  sync engine is running, connecting or not running, with a button that starts it
  again. Resting on it shows the state, the device ID with Copy, and Settings.
  The device ID moved from the sidebar to Settings → Profile, with a copy button.
- Page titles are level with the first entry of the sidebar, with more room above
  them, and every empty page has the same centred picture, title and hint. With no
  conflicts, two copies of a file slide together into one.
- **Every empty page tells its own small story** the way "No conflicts" does, once
  per visit and then still: a sheet slips into a folder, two devices find each
  other, one circle shares with two, versions settle into a stack, a clock turns
  back, a log line is typed. With reduced motion the finished picture is there at
  once.
- Icons are from **Iconsax** (MIT, see `desktop/public/licenses/iconsax.txt`).
- **Windows 11 manners.** Resting on Maximize opens Snap Layouts, a right click on
  the title strip opens the window menu, the strip and its buttons have the
  system's height, scroll bars show up only while you scroll, and high contrast
  covers the window buttons, links and pictures. The installer has the Syncy
  icon and picture.
- **Earlier versions can be restored in the app.** Versions lists the files of a
  folder that have earlier copies, with a search, so no path has to be typed.
  Restore brings a copy back, also when the file is gone. The content before is
  kept first, so Undo works, and the restored file syncs like any other edit.
- The Android app moved from its own branch into `mobile/` and builds with the
  current Flutter.

### Fixed
- The Linux AppImage opens for every user and in a sandbox. In v0.0.12-alpha a file
  that starts the app could only be run by its owner. Each release is now opened
  as another user and without a network before it is published.
- On Linux the app no longer quits at the start when it cannot make its tray icon.
- **A file is sent when it is complete.** A copy from a camera, an export or a
  recording that takes longer than one round is no longer sent half-written, so
  it leaves no conflict copies and does not push out earlier versions. Until it
  is complete the app says which file it waits for. A file that never rests,
  such as a log, is sent about every ten minutes.
- **A drive that was away no longer brings old files back.** Each folder gets a small
  hidden file, `.syncy-folder`. If it is missing, because only the empty folder of
  the drive is left or another drive is in its place, nothing is sent or taken and
  the app says why. Sync goes on by itself when the drive is back. If you emptied
  or replaced the folder on purpose, press "This is the right folder" on the
  Dashboard. Existing folders with files get the hidden file at the first start.
- **Good earlier versions stay.** A full disk, an engine that was stopped while it
  saved a copy, or a file that could not be replaced left broken or repeated
  copies, and they pushed out the good ones. A copy now counts only when it is
  complete, and the same content is saved once. The ten copies saved last are
  kept, also when the file has an old date. Broken copies from before are no
  longer listed. They stay in the folder `.syncy-versions`.
- Devices on the local network keep syncing. Before, a device was contacted only
  when it was first seen, so later edits waited for a restart. Friends now
  compare their folders every 30 seconds, with a longer pause while a device
  cannot be reached.
- A friend with a new address is found again, and friends show as online while
  they are connected.
- The Local network switch works without a restart. The port that the router
  opened is closed when Syncy quits or the Internet switch is turned off, and
  macOS says why Syncy asks for access to the local network.
- **An old version no longer replaces a newer edit.** Syncy now remembers for each
  device and file what both had last. An edit, a new file or an undone change
  stays until the other device has fetched it, also when that device is paused,
  full or gone. When it is not clear which side is newer, both are kept. After
  the update, files that differ between devices are kept in both versions once.
- **Folders of any size sync to the end.** A round stopped after 99 files and
  went on only after a restart, and a folder with tens of thousands of files
  sent nothing while it counted as synced. The file list now goes out in parts.
- One file that cannot be read, stored or sent no longer stops its folder. The
  others arrive, and the sync state says how many files were left out and why.
- A device that stops answering ends a request after a minute instead of
  blocking the sync for good. A long scan on the other side does not count.
- Two transfers of the same file at once no longer share an unfinished file. Each
  one is written on its own, flushed to disk and then put in place, and file names
  of up to 255 letters fit.
- A file that you change or add while a new version of it arrives is not
  overwritten.
- Links inside a shared folder are left alone and listed as skipped. A shared
  folder that is itself reached through a link is no longer seen as empty.
- A new folder with a wrong path is no longer accepted. The message says whether
  the path is not absolute, does not exist, is a file or a link, cannot be read,
  or overlaps with a folder that is already synced.
- **Quit also stops the sync engine**, from the tray, the macOS menu, with Cmd+Q and
  at the end of the session. The engine gets three seconds to end by itself, then it
  is stopped by force. It also ends when the app crashes. Closing the window still
  keeps it running. `syncyd` has a new switch for this, `-stop-with-stdin`.
- Changing a file no longer deletes the kept copies of a file with a similar name,
  such as `notes` and `notes.txt`, and the list of versions shows only copies of
  the chosen file. Copies that already exist can still be read.
- Send only, Receive only and Paused do what they say. A send only folder never
  takes changes from other devices, a receive only folder keeps its own changes
  on the device, and a paused folder does neither. A change of the setting counts
  at once, also during a transfer, and an edit that the other side did not take
  stays in place.
- A file made in a receive only folder stays in place when a friend later makes a
  file with the same name. Their file comes in as a conflict copy.
- A conflict copy that is already there is not made again each round, and two
  copies made in the same second no longer get the same name.
- The engine checks friends and folder settings for every request. Friend requests
  that nobody answers end after 14 days, and at most 50 can wait.
- The Windows installer stops a running sync engine first. Before, an update kept
  the old engine and an uninstall left it behind, still running.
- The window no longer behaves like a web page: Select All and a drag across empty
  space no longer mark the whole window, the browser's menu and its keys for
  reload, print and find are off, and the scroll keys work from the sidebar.
- No device is shown as online while the sync engine is stopped, and none is
  called offline only because it was not seen for a few minutes.
- The Versions screen works with the real engine. It expected other field names
  than the engine sends and failed as soon as a file had two versions.
- The sidebar says "Not running" when the engine stops, also after it had
  answered before, and starting the app no longer opens with an error while the
  engine is still coming up.
- `npm run tauri build` no longer stops at two different versions of the HTTP
  plugin: the npm package is back at 2.5.9, like the Rust crate.
- On macOS a click on the Dock icon brings a closed window back.
- The window never opens larger than the usable part of the screen.
- A saved AI key belongs to its provider and address. After a change of either, the
  assistant asks for a new key.
- Navigation in small windows, menus and row actions have names for screen
  readers, and keyboard focus no longer gets lost after a removal or a dialog.
- The control API now answers CORS preflight requests and sends
  `Access-Control-Allow-Origin`, so the desktop app's web view can actually read
  the engine's responses. Without it, a healthy engine still showed as
  "offline" because the browser blocked every cross-origin request to the
  loopback API. The API stays loopback-only and token-authenticated.
- The desktop app no longer gets stuck on "Can't reach the sync engine" when the
  engine's peer port is already in use. The daemon now brings up its local
  control API **first** and treats the QUIC peer listener as best-effort: a busy
  P2P port pauses syncing until restart instead of taking the whole engine — and
  the UI — down with it.
- The app cleans up a stale engine left by a previous run before starting a new
  one, but only if the saved process number still is that engine. It now runs **single-instance**, so relaunching focuses
  the existing window instead of spawning a second, port-conflicting engine.
- The dashboard retries the connection every 1.5s while the engine is still
  starting, so the first launch settles on its own instead of stalling on
  "Engine offline".
- The app, the engine and the Android app show the version of the release they
  come from. Before, they said 0.1.0, 0.0.0-dev and 1.0.0 in every release.
- A release no longer carries an Android app from an older release.

### Security
- The desktop page has a content security policy, and only the permissions that it
  uses.
- Hardened against **path traversal** (CodeQL `go/path-injection`): a new `fsafe`
  helper rejects non-local paths (absolute or `..`-escaping), and the sync
  session and version store now validate every incoming file path before any
  filesystem operation, so a malicious peer or request can't read or write
  outside a shared folder. Makes the directory-traversal protection real, not
  just claimed.
- Documented that the TLS `InsecureSkipVerify` CodeQL alerts are false positives:
  peers are authenticated by pinning the Ed25519 device ID via a mandatory
  `VerifyPeerCertificate`, not by CA-chain validation.
- Documented the `glib` < 0.20 `VariantStrIter` advisory (moderate) as a known
  issue: it reaches us only transitively through Tauri's Linux WebKitGTK stack,
  has no compatible upstream fix yet (Tauri pins gtk-rs 0.18), affects Linux
  desktop builds only, and does not touch the engine. See SECURITY.md.
- Resolved the `golang.org/x/crypto` advisories by upgrading to 0.52.
- Release pipeline now builds **native installers** with Tauri for Windows
  (NSIS/MSI), macOS (`.dmg`) and Linux (`.deb`/`.AppImage`) and attaches them to
  the GitHub pre-release, replacing the earlier raw engine archives.
- Release builds now set up Go and produce a universal macOS engine sidecar
  (`aarch64` + `x86_64` via `lipo`), so tagged installer builds no longer fail
  on the sidecar step.
- **One release from one tag:** the installers, the engine alone and the Android
  app are built together from the tagged commit and carry the version of the tag.
  Every release has a `SHA256SUMS.txt`. See `RELEASING.md`.
- CI gained a desktop job that builds the engine sidecar, compiles the frontend,
  and type-checks the Tauri shell on every push and pull request.
- `ai` package: an optional, bring-your-own-key assistant that can explain a
  sync conflict and summarize engine logs. It speaks the OpenAI, Anthropic and
  Gemini API shapes, covering OpenAI, OpenRouter, Ollama, LM Studio, a custom
  OpenAI-compatible endpoint (all one shape), Anthropic and Gemini. It is
  disabled by default and fully isolated — the sync engine never depends on it.
  Tested against mocked providers with no network or real keys.
- Control API gained AI routes: read/save the provider config (the API key is
  never returned and is kept across saves), test a connection, explain a
  conflict, and analyze logs. Config is persisted to `ai.json` in the data dir.
- Desktop Settings → Integrations now configures the AI assistant against the
  engine: an enable toggle, a provider picker (OpenAI, Anthropic, Gemini,
  OpenRouter, Ollama, LM Studio, custom), model and optional base URL, a
  password key field that shows "saved" without echoing the key, and a Test
  Connection button. The Conflicts screen gained a per-file **Explain** action
  that asks the assistant why a file conflicts and how to resolve it.
- Custom window frame, today on Windows and Linux only: the desktop app draws its
  own titlebar (brand, drag region, minimize / maximize / close) instead of the
  native OS chrome, so the window is themed with the app in both light and dark.
  Close still hides to the tray.
- New app icon — a linked-peers mark on a dark ground — shared across the desktop
  installers and the Android app.
