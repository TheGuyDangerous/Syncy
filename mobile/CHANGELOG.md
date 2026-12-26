# Changelog — Syncy Mobile

All notable changes to the Android companion app are recorded here. The app
has the version of the Syncy release it comes with and lives in `mobile/`.

## [Unreleased]

### Added
- The sync engine runs inside the app. The phone is a normal device: it shows its
  invite code and a QR code for it, takes a code by text or camera, and accepts
  requests.
- Choose a folder on the phone, or take one that another device shares, and it
  syncs while the app is open. The list shows the state the engine reports, and
  copies that were kept after a conflict.
- Material 3 dark theme sharing the desktop's status colour vocabulary and a
  monospace treatment for device identifiers.
- App launcher icon (legacy and adaptive) — the linked-peers mark shared with
  the desktop app, generated with `flutter_launcher_icons`.

### Changed
- The app asks for access to all files before the engine starts.
- The access token is sealed with a key in the Android Keystore, and the app
  takes no part in backups and transfers to a new phone.
- The app now lives in `mobile/` on `main`, next to the engine and the desktop
  app. It builds with Flutter 3.50.4, Gradle 9.5, Android plugin 9.3.1 and
  Kotlin 2.4.20, and needs Android 7.0 or newer.

### Removed
- The pages for a remote desktop, the preview switches for folders and the empty
  History page.

### Fixed
- Settings show the version of the release, not always 1.0.0.
- The release build may use the network. Only debug builds had the permission.
- The display name now reads **Syncy** everywhere it is shown (launcher label,
  About, pairing copy), not a lowercase or "Mobile"-suffixed variant.
- Cold start no longer flashes a white window on light-mode devices — the launch
  window and status bar match the dark UI.
- A failed pull-to-refresh now surfaces a friendly message instead of failing
  silently; keyboard flow through the pairing form and list tap targets tightened.
- Continuous integration: analyze, test, and per-architecture debug APK builds
  (`--split-per-abi`) uploaded as artifacts on every push and pull request.
- Release workflow: a `v*` tag builds per-architecture release APKs
  (`syncy-mobile-<version>-<abi>.apk`) together with the desktop installers.
