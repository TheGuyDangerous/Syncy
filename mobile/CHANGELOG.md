# Changelog — Syncy Mobile

All notable changes to the Android companion app are recorded here. The app is
versioned independently of the desktop engine and lives in `mobile/`.

## [Unreleased]

### Added
- Pairing flow: connect to a Syncy desktop by its LAN address and access token,
  with the connection persisted across launches.
- Home screen showing live sync status and the paired desktop, with
  pull-to-refresh.
- Folders screen listing the folders the desktop is syncing; a phone-side folder
  picker marked as a preview (nothing uploads yet).
- History screen for recent activity.
- Settings screen with connection details and a disconnect action.
- Material 3 dark theme sharing the desktop's status colour vocabulary and a
  monospace treatment for device identifiers.
- App launcher icon (legacy and adaptive) — the linked-peers mark shared with
  the desktop app, generated with `flutter_launcher_icons`.

### Changed
- The app now lives in `mobile/` on `main`, next to the engine and the desktop
  app. It builds with Flutter 3.50.4, Gradle 9.5, Android plugin 9.3.1 and
  Kotlin 2.4.20, and needs Android 7.0 or newer.

### Fixed
- The release build may use the network. Only debug builds had the permission.
- The display name now reads **Syncy** everywhere it is shown (launcher label,
  About, pairing copy), not a lowercase or "Mobile"-suffixed variant.
- Cold start no longer flashes a white window on light-mode devices — the launch
  window and status bar match the dark UI.
- A failed pull-to-refresh now surfaces a friendly message instead of failing
  silently; keyboard flow through the pairing form and list tap targets tightened.
- Continuous integration: analyze, test, and per-architecture debug APK builds
  (`--split-per-abi`) uploaded as artifacts on every push and pull request.
- Release workflow: a `mobile-v*` tag builds per-architecture release
  APKs (`syncy-mobile-<version>-<abi>.apk`) and publishes them alongside the
  latest desktop installers, carried over unchanged from the previous release.
