# Syncy Desktop

The Syncy desktop application, built with [Tauri](https://tauri.app) (Rust shell) and a React + TypeScript front-end. It runs the Syncy engine in the background and provides the tray and window UI.

## Develop

```bash
npm install
npm run tauri dev
```

## Test

```bash
npm test
```

Runs the component tests and checks the text contrast of both themes.

## Build installers

```bash
npm run tauri build
```

Installers are written to `src-tauri/target/release/bundle/` — NSIS `.exe` and MSI on Windows, `.dmg` on macOS, `.deb`/`.AppImage` on Linux.

## Prerequisites

Rust (stable), Node 22.22.2+, 24.15+ or 26+, and the [Tauri platform prerequisites](https://tauri.app/start/prerequisites/) for your OS (on Windows: the MSVC build tools and WebView2).
