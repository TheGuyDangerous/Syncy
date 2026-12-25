/*
 * The window shows a web page, and a web page brings habits that no app has: its
 * own menu on a right click, Reload and Print on the keyboard, and one selection
 * across all of the text. This turns them off.
 */

import type { Platform } from "./useWindow";

const onField = (target: EventTarget | null) =>
  target instanceof Element && target.closest("input, textarea") !== null;

/** Names, buttons and labels cannot be selected; see `user-select` in base.css. */
function isSelectable(target: EventTarget | null): boolean {
  const el = target instanceof Element ? target : (target as Node | null)?.parentElement;
  if (!el) return false;
  // WebKit only knows the old name, and answers "auto" for the new one.
  const { userSelect, webkitUserSelect } = getComputedStyle(el);
  return userSelect !== "none" && webkitUserSelect !== "none";
}

export function clearSelection(): void {
  if (onField(document.activeElement)) return; // It would take the caret away.
  window.getSelection()?.removeAllRanges();
}

function onSelection(e: MouseEvent): boolean {
  const selection = window.getSelection();
  if (!selection?.rangeCount || selection.isCollapsed) return false;
  return [...selection.getRangeAt(0).getClientRects()].some(
    (r) => e.clientX >= r.left && e.clientX <= r.right && e.clientY >= r.top && e.clientY <= r.bottom,
  );
}

/** The menu is only of use where it can copy or paste. */
function onContextMenu(e: MouseEvent) {
  if (!onField(e.target) && !onSelection(e)) e.preventDefault();
}

/** Also stops Select All, from the keyboard and from the Edit menu of macOS. */
function onSelectStart(e: Event) {
  if (!isSelectable(e.target)) e.preventDefault();
}

function onPointerDown(e: PointerEvent) {
  if (e.button === 0 && !isSelectable(e.target)) clearSelection();
}

const FUNCTION_KEYS = ["F3", "F5", "F7"];
const CTRL_KEYS = ["f", "g", "j", "p", "r", "s", "u"];

/** Reload, Print, Find, Save, View Source, Downloads and caret browsing. */
export function isBrowserShortcut(
  e: Pick<KeyboardEvent, "key" | "code" | "ctrlKey" | "altKey">,
): boolean {
  if (FUNCTION_KEYS.includes(e.key)) return true;
  if (!e.ctrlKey || e.altKey) return false; // Ctrl and Alt together type a character.
  // The browser goes by the Latin letter, also on a Greek or Russian keyboard.
  const latin = /^[a-z]$/i.test(e.key) ? e.key : e.code.replace(/^Key/, "");
  return CTRL_KEYS.includes(latin.toLowerCase());
}

function onKeyDown(e: KeyboardEvent) {
  if (isBrowserShortcut(e)) e.preventDefault();
}

/** Returns the way back. While developing, the menu and the keys stay. */
export function dropPageHabits(platform: Platform, production: boolean): () => void {
  const all = new AbortController();
  const { signal } = all;
  document.addEventListener("selectstart", onSelectStart, { signal });
  document.addEventListener("pointerdown", onPointerDown, { signal });
  if (production) {
    document.addEventListener("contextmenu", onContextMenu, { signal });
    // The webview of macOS has no such keys. Capture: also while a dialog is open.
    if (platform !== "macos") {
      window.addEventListener("keydown", onKeyDown, { capture: true, signal });
    }
  }
  return () => all.abort();
}
