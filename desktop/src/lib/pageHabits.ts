import type { Platform } from "./useWindow";

const onField = (target: EventTarget | null) =>
  target instanceof Element && target.closest("input, textarea") !== null;

function isSelectable(target: EventTarget | null): boolean {
  const el = target instanceof Element ? target : (target as Node | null)?.parentElement;
  if (!el) return false;
  const { userSelect, webkitUserSelect } = getComputedStyle(el);
  return userSelect !== "none" && webkitUserSelect !== "none";
}

export function clearSelection(): void {
  if (onField(document.activeElement)) return;
  window.getSelection()?.removeAllRanges();
}

function onSelection(e: MouseEvent): boolean {
  const selection = window.getSelection();
  if (!selection?.rangeCount || selection.isCollapsed) return false;
  return [...selection.getRangeAt(0).getClientRects()].some(
    (r) => e.clientX >= r.left && e.clientX <= r.right && e.clientY >= r.top && e.clientY <= r.bottom,
  );
}

function onContextMenu(e: MouseEvent) {
  if (!onField(e.target) && !onSelection(e)) e.preventDefault();
}

function onSelectStart(e: Event) {
  if (!isSelectable(e.target)) e.preventDefault();
}

function onPointerDown(e: PointerEvent) {
  if (e.button === 0 && !isSelectable(e.target)) clearSelection();
}

const FUNCTION_KEYS = ["F3", "F5", "F7"];
const CTRL_KEYS = ["f", "g", "j", "p", "r", "s", "u"];

export function isBrowserShortcut(
  e: Pick<KeyboardEvent, "key" | "code" | "ctrlKey" | "altKey">,
): boolean {
  if (FUNCTION_KEYS.includes(e.key)) return true;
  if (!e.ctrlKey || e.altKey) return false;
  const latin = /^[a-z]$/i.test(e.key) ? e.key : e.code.replace(/^Key/, "");
  return CTRL_KEYS.includes(latin.toLowerCase());
}

function onKeyDown(e: KeyboardEvent) {
  if (isBrowserShortcut(e)) e.preventDefault();
}

export function dropPageHabits(platform: Platform, production: boolean): () => void {
  const all = new AbortController();
  const { signal } = all;
  document.addEventListener("selectstart", onSelectStart, { signal });
  document.addEventListener("pointerdown", onPointerDown, { signal });
  if (production) {
    document.addEventListener("contextmenu", onContextMenu, { signal });
    if (platform !== "macos") {
      window.addEventListener("keydown", onKeyDown, { capture: true, signal });
    }
  }
  return () => all.abort();
}
