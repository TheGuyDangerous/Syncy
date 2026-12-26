import { invoke } from "@tauri-apps/api/core";
import { listen } from "@tauri-apps/api/event";
import { useEffect, useRef } from "react";
import type { Platform } from "./useWindow";

function report(button: HTMLElement) {
  const box = button.getBoundingClientRect();
  const px = (value: number) => Math.round(value * window.devicePixelRatio);
  const place = {
    right: px(window.innerWidth - box.right),
    top: px(box.top),
    width: px(box.width),
    height: px(box.height),
  };
  invoke("place_maximize_button", { place }).catch(() => {});
}

function followScale(button: HTMLElement, signal: AbortSignal) {
  report(button);
  window
    .matchMedia(`(resolution: ${window.devicePixelRatio}dppx)`)
    .addEventListener("change", () => followScale(button, signal), { once: true, signal });
}

function showState(state: string) {
  document.documentElement.dataset.maximizeButton = state;
}

export function useMaximizeButton(platform: Platform) {
  const button = useRef<HTMLButtonElement>(null);
  useEffect(() => {
    if (platform !== "windows" || !button.current) return;
    const mounted = new AbortController();
    followScale(button.current, mounted.signal);
    const stop = listen<string>("maximize-button", (e) => showState(e.payload));
    return () => {
      mounted.abort();
      void stop.then((off) => off()).catch(() => {});
    };
  }, [platform]);
  return button;
}
