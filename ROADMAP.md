# Roadmap

The board with the state of every issue: [Syncy Roadmap](https://github.com/users/TheGuyDangerous/projects/4). This page explains the order. The [README](./README.md#what-works) lists what works today.

Work goes in waves. Issues of one wave touch different files and can be built side by side. A wave starts when the issues it needs are merged. Every issue names what it depends on.

## Already there

- Engine: pairing by invite code, encrypted direct connection, sending only changed parts, checked files, conflict copies, local control API, background service.
- Devices on the same network are found by themselves. A saved file goes to the others within seconds, and all folders are compared every 30 seconds.
- Android app that carries the engine and syncs while it is open.
- Earlier versions of a file are kept and can be restored in the desktop app.
- Desktop app for Windows, macOS and Linux with a tray and light and dark themes. Quit also stops the engine.
- History of what was synced, and the engine's log, both on their own screens.
- AI assistant with your own key that explains conflicts and logs.
- Builds and tests on three systems. One tag builds the installers, the engine alone and the Android app, with version numbers and checksums.

## Wave 1: make sync safe

| Issue | Size |
| --- | --- |
| [#84](https://github.com/TheGuyDangerous/Syncy/issues/84) Test real sync between two and three devices | M |
| [#85](https://github.com/TheGuyDangerous/Syncy/issues/85) Sync stops after 99 files and one bad file blocks a folder | M |
| [#86](https://github.com/TheGuyDangerous/Syncy/issues/86) Send only, Receive only and Paused must do what they say | S |
| [#87](https://github.com/TheGuyDangerous/Syncy/issues/87) Engine reports what it is doing: sync state and live events | M |
| [#88](https://github.com/TheGuyDangerous/Syncy/issues/88) Changing one file can delete the saved versions of another | S |
| [#89](https://github.com/TheGuyDangerous/Syncy/issues/89) Move the Android app into main as mobile/ | M |

## Wave 2: make sync steady and visible

| Issue | Size | Needs |
| --- | --- | --- |
| [#91](https://github.com/TheGuyDangerous/Syncy/issues/91) An old version must not overwrite a newer edit | M | [#85](https://github.com/TheGuyDangerous/Syncy/issues/85), [#87](https://github.com/TheGuyDangerous/Syncy/issues/87) |
| [#93](https://github.com/TheGuyDangerous/Syncy/issues/93) Pause, resume and edit a folder | M | [#86](https://github.com/TheGuyDangerous/Syncy/issues/86), [#87](https://github.com/TheGuyDangerous/Syncy/issues/87) |
| [#94](https://github.com/TheGuyDangerous/Syncy/issues/94) Show sync state and progress in the desktop app | M | [#87](https://github.com/TheGuyDangerous/Syncy/issues/87) |
| [#95](https://github.com/TheGuyDangerous/Syncy/issues/95) One release from one tag, with version numbers and checksums | M | [#89](https://github.com/TheGuyDangerous/Syncy/issues/89) |

## Wave 3: real time, versions, history, phone

| Issue | Size | Needs |
| --- | --- | --- |
| [#96](https://github.com/TheGuyDangerous/Syncy/issues/96) Only read files that changed | M | [#91](https://github.com/TheGuyDangerous/Syncy/issues/91) |
| [#97](https://github.com/TheGuyDangerous/Syncy/issues/97) Sync as soon as a file changes, and a Sync now button | L | [#92](https://github.com/TheGuyDangerous/Syncy/issues/92), [#93](https://github.com/TheGuyDangerous/Syncy/issues/93) |
| [#98](https://github.com/TheGuyDangerous/Syncy/issues/98) Browse and restore earlier versions | M | [#88](https://github.com/TheGuyDangerous/Syncy/issues/88) |
| [#99](https://github.com/TheGuyDangerous/Syncy/issues/99) Fill the History and Logs screens | L | [#87](https://github.com/TheGuyDangerous/Syncy/issues/87), [#91](https://github.com/TheGuyDangerous/Syncy/issues/91) |
| [#100](https://github.com/TheGuyDangerous/Syncy/issues/100) Run the sync engine inside the Android app | L | [#89](https://github.com/TheGuyDangerous/Syncy/issues/89) |

## Wave 4: several devices, conflicts, servers

| Issue | Size | Needs |
| --- | --- | --- |
| [#101](https://github.com/TheGuyDangerous/Syncy/issues/101) Versions per file, so that an old device cannot roll back the others | L | [#84](https://github.com/TheGuyDangerous/Syncy/issues/84), [#96](https://github.com/TheGuyDangerous/Syncy/issues/96) |
| [#102](https://github.com/TheGuyDangerous/Syncy/issues/102) Resolve a conflict in the app | M | [#87](https://github.com/TheGuyDangerous/Syncy/issues/87) |
| [#103](https://github.com/TheGuyDangerous/Syncy/issues/103) Sync on the phone in the background | L | [#87](https://github.com/TheGuyDangerous/Syncy/issues/87), [#100](https://github.com/TheGuyDangerous/Syncy/issues/100) |
| [#104](https://github.com/TheGuyDangerous/Syncy/issues/104) Command line, services, Docker | L | [#93](https://github.com/TheGuyDangerous/Syncy/issues/93), [#95](https://github.com/TheGuyDangerous/Syncy/issues/95) |

## Wave 5: deletes and sharing

| Issue | Size | Needs |
| --- | --- | --- |
| [#105](https://github.com/TheGuyDangerous/Syncy/issues/105) Deleted and renamed files must follow on the other devices | L | [#101](https://github.com/TheGuyDangerous/Syncy/issues/101) |
| [#106](https://github.com/TheGuyDangerous/Syncy/issues/106) Choose which friend gets which folder | M | [#93](https://github.com/TheGuyDangerous/Syncy/issues/93) |

## Wave 6: large files, rules, live picture

| Issue | Size | Needs |
| --- | --- | --- |
| [#107](https://github.com/TheGuyDangerous/Syncy/issues/107) Continue broken transfers and handle very large files | L | [#105](https://github.com/TheGuyDangerous/Syncy/issues/105) |
| [#108](https://github.com/TheGuyDangerous/Syncy/issues/108) Leave out files and folders | M | [#105](https://github.com/TheGuyDangerous/Syncy/issues/105) |
| [#109](https://github.com/TheGuyDangerous/Syncy/issues/109) Live picture of devices and transfers | M | [#94](https://github.com/TheGuyDangerous/Syncy/issues/94), [#97](https://github.com/TheGuyDangerous/Syncy/issues/97) |

## Wave 7: details and speed

| Issue | Size | Needs |
| --- | --- | --- |
| [#110](https://github.com/TheGuyDangerous/Syncy/issues/110) Keep dates, permissions and empty folders | L | [#107](https://github.com/TheGuyDangerous/Syncy/issues/107) |
| [#111](https://github.com/TheGuyDangerous/Syncy/issues/111) Several files at once, compression, speed limits | L | [#107](https://github.com/TheGuyDangerous/Syncy/issues/107) |

## Wave 8 and 9: signing

| Issue | Size | Needs |
| --- | --- | --- |
| [#112](https://github.com/TheGuyDangerous/Syncy/issues/112) Sign the Android app with one permanent key | S | [#95](https://github.com/TheGuyDangerous/Syncy/issues/95) |
| [#113](https://github.com/TheGuyDangerous/Syncy/issues/113) Signed installers, then updates in the app | M | [#112](https://github.com/TheGuyDangerous/Syncy/issues/112), paid certificates |

## Not planned for now

- A queue for changes made while a device is away. Devices compare their folders when they meet, which has the same result.
- A relay server for two devices that both sit behind closed routers. Someone would have to run and pay for it.
- Choosing subfolders per device, a web dashboard, iOS, plugins and translations. They can follow when sync itself is solid.
