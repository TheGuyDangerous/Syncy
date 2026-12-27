# Releasing Syncy

A release is made by pushing a tag. [`release.yml`](./.github/workflows/release.yml) builds the installers for Windows, macOS and Linux, the engine alone and the Android app from that commit, and publishes them together.

## Cut a release

1. CI on `main` is green.
2. In [CHANGELOG.md](./CHANGELOG.md) put a line such as `## [0.2.0-alpha] - 2027-01-15` below `## [Unreleased]` and merge it, without `[skip ci]` in the merge message. The text under it becomes the release notes.
3. Do a trial run. It builds and checks everything and publishes nothing. The files are at the bottom of the run, under `release`.

   ```bash
   gh workflow run release.yml -f tag=v0.2.0-alpha
   ```

4. Install one of these files and try it.
5. Push the tag. The newest commit of `main` must not say `[skip ci]`: GitHub ignores a tag on such a commit, and no release is built.

   ```bash
   git checkout main && git pull
   git log -1
   git tag v0.2.0-alpha
   git push origin v0.2.0-alpha
   ```

When a build or a check fails, nothing is published. Repeat the failed jobs, or delete the tag, fix `main` and tag again.

## What to know

- **Tag.** `v0.2.0`, `v0.2.0-alpha` or `v0.2.0-alpha.1`, on a commit of `main`. With a `-` in it the release is marked as a pre-release.
- **Version.** It comes from the tag and is the same in all file names, the desktop app, the engine and the Android app. The numbers in `tauri.conf.json`, `Cargo.toml`, `package.json` and `pubspec.yaml` only count for builds without a tag.
- **First number.** All installers up to v0.0.12 call themselves 0.1.0, so the next tag has to be higher than that. Otherwise the update looks like a step back.
- **Android.** Each APK holds the engine for its processor. The version code counts the commits on `main` and so rises with every release. The APKs have no permanent key yet, so an update needs a new installation ([#112](https://github.com/TheGuyDangerous/Syncy/issues/112)).
- **Checksums.** `SHA256SUMS.txt` lists all files. Check a download with `shasum -a 256 -c --ignore-missing SHA256SUMS.txt`.
- **Not there yet.** Signed installers ([#113](https://github.com/TheGuyDangerous/Syncy/issues/113)).

Until 1.0 anything can change between two versions. From then on Syncy follows [Semantic Versioning](https://semver.org).
