import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { dropPageHabits, isBrowserShortcut } from "./pageHabits";

const key = (name: string, more: KeyboardEventInit = {}) =>
  new KeyboardEvent("keydown", { key: name, bubbles: true, cancelable: true, ...more });
const ctrl = { ctrlKey: true };

it.each([
  ["F5", {}],
  ["F5", ctrl],
  ["r", ctrl],
  ["R", { ...ctrl, shiftKey: true }],
  ["p", ctrl],
  ["f", ctrl],
  ["g", ctrl],
  ["F3", {}],
  ["F7", {}],
  ["s", ctrl],
  ["u", ctrl],
  ["j", ctrl],
  ["к", { ...ctrl, code: "KeyR" }],
])("stops the browser's %s %o", (name, more) => {
  expect(isBrowserShortcut(key(name, more))).toBe(true);
});

it.each([
  ["a", ctrl],
  ["c", ctrl],
  ["v", ctrl],
  ["x", ctrl],
  ["z", ctrl],
  [",", { ...ctrl, code: "Comma" }],
  ["r", {}],
  ["Enter", {}],
  ["F6", {}],
  // Dvorak: this key types "o" and has nothing to do with Save.
  ["o", { ...ctrl, code: "KeyS" }],
  // AltGr on a Polish keyboard.
  ["ś", { ...ctrl, altKey: true, code: "KeyS" }],
])("leaves %s %o alone", (name, more) => {
  expect(isBrowserShortcut(key(name, more))).toBe(false);
});

let restore = () => {};
beforeEach(() => {
  document.body.innerHTML = `<input value="typed" /><button>Label</button><p>A path</p>`;
  // jsdom neither lays out text nor knows user-select.
  Range.prototype.getClientRects = () =>
    [new DOMRect(10, 10, 100, 20)] as unknown as DOMRectList;
  vi.spyOn(window, "getComputedStyle").mockImplementation(
    (el) => ({ userSelect: el.matches("button, body") ? "none" : "text" }) as CSSStyleDeclaration,
  );
});
afterEach(() => {
  restore();
  vi.restoreAllMocks();
});

const at = (selector: string) => document.querySelector<HTMLElement>(selector)!;
/** True when the webview goes on with it. */
const passes = (selector: string, event: Event) => at(selector).dispatchEvent(event);
const rightClick = (x = 0, y = 0) =>
  new MouseEvent("contextmenu", { bubbles: true, cancelable: true, clientX: x, clientY: y });
const selectPath = () => window.getSelection()!.selectAllChildren(at("p"));

it("keeps the page's menu away, except on a field and on the selection", () => {
  restore = dropPageHabits("macos", true);
  expect(passes("button", rightClick())).toBe(false);
  expect(passes("input", rightClick())).toBe(true);
  selectPath();
  expect(passes("p", rightClick(50, 15))).toBe(true);
  expect(passes("button", rightClick(50, 200))).toBe(false);
});

it("keeps the menu and the keys while developing", () => {
  restore = dropPageHabits("windows", false);
  expect(passes("button", rightClick())).toBe(true);
  expect(passes("button", key("F5"))).toBe(true);
});

it("stops the browser's keys where the webview has them", () => {
  restore = dropPageHabits("windows", true);
  expect(passes("button", key("F5"))).toBe(false);
  restore();
  restore = dropPageHabits("macos", true);
  expect(passes("button", key("F5"))).toBe(true);
});

it("selects only what can be copied, and lets go of it with a click elsewhere", () => {
  restore = dropPageHabits("windows", true);
  const start = () => new Event("selectstart", { bubbles: true, cancelable: true });
  expect(passes("button", start())).toBe(false);
  expect(document.body.dispatchEvent(start())).toBe(false); // Select All
  expect(passes("p", start())).toBe(true);
  expect(passes("input", start())).toBe(true);

  const press = (button: number) => new MouseEvent("pointerdown", { bubbles: true, button });
  selectPath();
  passes("button", press(2));
  expect(String(window.getSelection())).toBe("A path");
  passes("button", press(0));
  expect(String(window.getSelection())).toBe("");
});
