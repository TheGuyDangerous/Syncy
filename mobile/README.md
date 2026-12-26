# Syncy for Android

The Android app of [Syncy](../README.md), written in Flutter. It does not sync yet and cannot be used for anything so far.

The screens were made for a remote control: pair with a desktop by address and token, then see its state, devices and folders. The desktop only answers on its own computer, so a phone cannot connect to it. The plan is to run the sync engine inside the app instead ([#100](https://github.com/TheGuyDangerous/Syncy/issues/100)), and later in the background ([#103](https://github.com/TheGuyDangerous/Syncy/issues/103)).

## Develop

You need Flutter 3.50.4, Java 17 and the Android SDK.

```bash
flutter pub get
flutter analyze
flutter test
flutter run
```

`flutter build apk --release --split-per-abi` builds one APK per processor type. They are signed with a debug key for now ([#112](https://github.com/TheGuyDangerous/Syncy/issues/112)).

How a release is made: [RELEASING.md](../RELEASING.md).
