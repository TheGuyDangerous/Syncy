import { invoke } from "@tauri-apps/api/core";

export type ThemePref = "system" | "dark" | "light";

const KEY = "syncy.theme";

export function getThemePref(): ThemePref {
  try {
    const v = localStorage.getItem(KEY);
    return v === "dark" || v === "light" ? v : "system";
  } catch {
    return "system";
  }
}

export function applyTheme(pref: ThemePref): void {
  const root = document.documentElement;
  if (pref === "system") root.removeAttribute("data-theme");
  else root.setAttribute("data-theme", pref);
}

/**
 * Tells the window which theme the app uses, so that its frame, menus and
 * dialogs match. The first call also shows the window.
 */
export function syncAppearance(pref: ThemePref = getThemePref()): Promise<void> {
  return invoke<void>("set_appearance", { theme: pref === "system" ? null : pref }).catch(() => {});
}

function motionAllowed(): boolean {
  return !window.matchMedia?.("(prefers-reduced-motion: reduce)").matches;
}

/** Swaps the theme in one step: no control fades on its own. */
function switchTheme(pref: ThemePref): void {
  const root = document.documentElement;
  const swap = () => {
    root.setAttribute("data-switching", "");
    applyTheme(pref);
    requestAnimationFrame(() =>
      requestAnimationFrame(() => root.removeAttribute("data-switching")),
    );
  };
  if (typeof document.startViewTransition === "function" && motionAllowed()) {
    document.startViewTransition(swap);
  } else {
    swap();
  }
}

let latest = 0;

export function setThemePref(pref: ThemePref): void {
  try {
    if (pref === "system") localStorage.removeItem(KEY);
    else localStorage.setItem(KEY, pref);
  } catch {}
  const change = ++latest;
  const native = syncAppearance(pref);
  if (pref !== "system") {
    switchTheme(pref);
    return;
  }
  // While the window is forced to one theme, the page sees that one as the
  // system's. Release the window first, or the old theme would stay for a moment.
  void native.then(() => {
    if (change === latest) switchTheme(pref);
  });
}

export function initTheme(): void {
  applyTheme(getThemePref());
}
