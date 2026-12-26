import { listen } from "@tauri-apps/api/event";
import { useEffect, type RefObject } from "react";
import type { Navigate } from "../lib/navigation";
import { scrollKeyTarget } from "../lib/scrollKeys";
import type { Platform } from "../lib/useWindow";

const dialogOpen = () => document.querySelector("dialog[open]") !== null;
const prefersCalm = () => window.matchMedia("(prefers-reduced-motion: reduce)").matches;

function scrollWithKey(e: KeyboardEvent, panel: HTMLElement) {
  const top = scrollKeyTarget(e, panel);
  if (top == null) return;
  e.preventDefault();
  const smooth = !e.repeat && !e.key.startsWith("Arrow") && !prefersCalm();
  panel.scrollTo({ top, behavior: smooth ? "smooth" : "instant" });
}

export function useAppKeys(
  platform: Platform,
  navigate: Navigate,
  panel: RefObject<HTMLElement | null>,
) {
  useEffect(() => {
    const stop = listen("open-settings", () => {
      if (!dialogOpen()) navigate("settings");
    });
    return () => void stop.then((off) => off()).catch(() => {});
  }, [navigate]);

  useEffect(() => {
    function onKeyDown(e: KeyboardEvent) {
      if (e.defaultPrevented || dialogOpen()) return;
      if (platform !== "macos" && e.key === "," && e.ctrlKey) {
        e.preventDefault();
        navigate("settings");
        return;
      }
      if (panel.current) scrollWithKey(e, panel.current);
    }
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [platform, navigate, panel]);
}
