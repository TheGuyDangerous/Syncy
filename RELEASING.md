# Releasing Syncy

A release is made by pushing a tag. All releases are pre-releases for now. This page describes how it works today. [#95](https://github.com/TheGuyDangerous/Syncy/issues/95) replaces it with one workflow that builds everything from one tag.

## Cut a release

1. CI on `main` is green, and no open issue of wave 1 or 2 is left out of the release notes.
2. Push the next tag:

   ```bash
   git checkout main && git pull
   git tag v0.0.13-alpha
   git push origin v0.0.13-alpha
   ```

3. [`release-desktop.yml`](./.github/workflows/release-desktop.yml) builds the installers for Windows, macOS (universal) and Linux, publishes them and writes the notes.
4. Download one installer and try it before telling anyone.

## What to know

- **Android.** A tag `v*` does not build the app. It copies the APKs of an earlier release, chosen by the date of the commit and not of the release, so v0.0.11 and v0.0.12 carry an older APK than v0.0.10. A tag such as `mobile-v0.0.14-alpha` on `main` builds the APKs with [`release-mobile.yml`](./.github/workflows/release-mobile.yml) and copies the installers instead. Raise `version:` in `mobile/pubspec.yaml` first.
- **Versions.** The tag names the release. The installers have their own number in `desktop/src-tauri/tauri.conf.json`, `desktop/src-tauri/Cargo.toml` and `desktop/package.json`. Raise all three together, otherwise an installer may not replace the old version.
- **Engine.** It ships inside the desktop app. There is no separate download.
- **Not there yet.** Checksums ([#95](https://github.com/TheGuyDangerous/Syncy/issues/95)), a permanent key for the APK ([#112](https://github.com/TheGuyDangerous/Syncy/issues/112)), signed installers ([#113](https://github.com/TheGuyDangerous/Syncy/issues/113)).

Until 1.0 anything can change between two versions. From then on Syncy follows [Semantic Versioning](https://semver.org).
