import { useSyncExternalStore } from "react";
import { getCurrentWindow } from "@tauri-apps/api/window";

export type Platform = "macos" | "windows" | "linux";

export interface WindowInfo {
  platform: Platform;
  maximized: boolean;
}

export function getPlatform(): Platform {
  const p = document.documentElement.dataset.platform;
  return p === "macos" || p === "windows" ? p : "linux";
}

let info: WindowInfo = { platform: getPlatform(), maximized: false };
let tracking = false;
const listeners = new Set<() => void>();

function flag(name: string, on: boolean) {
  document.documentElement.toggleAttribute(name, on);
}

function setMaximized(maximized: boolean) {
  flag("data-maximized", maximized);
  if (maximized === info.maximized) return;
  info = { ...info, maximized };
  for (const listener of listeners) listener();
}

function track() {
  if (tracking) return;
  tracking = true;
  window.addEventListener("blur", () => flag("data-inactive", true));
  window.addEventListener("focus", () => flag("data-inactive", false));
  try {
    const appWindow = getCurrentWindow();
    const read = () => {
      appWindow.isMaximized().then(setMaximized).catch(() => {});
      appWindow
        .isFullscreen()
        .then((on) => flag("data-fullscreen", on))
        .catch(() => {});
    };
    read();
    appWindow.onResized(read).catch(() => {});
  } catch {}
}

function subscribe(listener: () => void) {
  track();
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

export function useWindow(): WindowInfo {
  return useSyncExternalStore(subscribe, () => info);
}
