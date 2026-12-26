# Syncy for Android

The Android app of [Syncy](../README.md), written in Flutter. It carries the sync engine and is a device like any other: it has an invite code, scans the QR code of another phone, accepts requests and syncs the folders you choose.

It syncs while it is open. Syncing in the background is [#103](https://github.com/TheGuyDangerous/Syncy/issues/103).

How the engine gets into the app and why it needs access to all files: [ARCHITECTURE.md](../ARCHITECTURE.md#on-android).

## Develop

You need Go, Flutter 3.50.4, Java 17 and the Android SDK with the NDK. Every build also builds the engine.

```bash
flutter pub get
flutter analyze
flutter test
flutter run
```

`flutter test` uses a stand-in engine. `integration_test/` runs the app on an emulator against a real one.

`flutter build apk --release --split-per-abi` builds one APK per processor type. They are signed with a debug key for now ([#112](https://github.com/TheGuyDangerous/Syncy/issues/112)).

How a release is made: [RELEASING.md](../RELEASING.md).
