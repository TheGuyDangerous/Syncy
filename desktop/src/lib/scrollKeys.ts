const ARROW_STEP = 40;

/**
 * Where a scroll key moves `panel` to, or null when the key is not for it. Inside
 * the panel the browser does this itself.
 */
export function scrollKeyTarget(
  e: Pick<KeyboardEvent, "key" | "target" | "ctrlKey" | "metaKey" | "altKey" | "shiftKey">,
  panel: Pick<HTMLElement, "scrollTop" | "scrollHeight" | "clientHeight">,
): number | null {
  if (e.ctrlKey || e.metaKey || e.altKey || e.shiftKey) return null;
  const { target } = e;
  if (!(target instanceof Element) || (target !== document.body && !target.closest(".sidebar"))) {
    return null;
  }
  const { scrollTop, scrollHeight, clientHeight } = panel;
  // A little of the old page stays in sight.
  const page = clientHeight * 0.85;
  switch (e.key) {
    case "ArrowUp":
      return scrollTop - ARROW_STEP;
    case "ArrowDown":
      return scrollTop + ARROW_STEP;
    case "PageUp":
      return scrollTop - page;
    case "PageDown":
      return scrollTop + page;
    case "Home":
      return 0;
    case "End":
      return scrollHeight;
    default:
      return null;
  }
}
