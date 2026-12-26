import { act, renderHook } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { useCopy } from "./useCopy";

const onDone = vi.fn();
let clipboard = "";

function browserCopy() {
  const setData = (_: string, text: string) => (clipboard = text);
  const event = Object.assign(new Event("copy", { cancelable: true }), {
    clipboardData: { setData },
  });
  if (document.dispatchEvent(event)) clipboard = String(window.getSelection());
  return true;
}

beforeEach(() => {
  userEvent.setup();
  document.body.innerHTML = "<span>2G7BC27</span>";
  vi.spyOn(navigator.clipboard, "writeText").mockRejectedValue(new Error("denied"));
});
afterEach(() => {
  vi.restoreAllMocks();
  vi.clearAllMocks();
});

const copy = async () => {
  const source = { current: document.querySelector("span") };
  const { result } = renderHook(() => useCopy("2G7BC27KQ4WXVNMH", source, onDone));
  await act(() => result.current.copy());
  return result.current.copied;
};

it("copies the whole text when the page shows only the start of it", async () => {
  document.execCommand = vi.fn(browserCopy);
  expect(await copy()).toBe(true);
  expect(clipboard).toBe("2G7BC27KQ4WXVNMH");
  expect(onDone).toHaveBeenCalledExactlyOnceWith(true);
});

it("leaves the text selected when nothing could be copied", async () => {
  document.execCommand = vi.fn(() => false);
  expect(await copy()).toBe(false);
  expect(String(window.getSelection())).toBe("2G7BC27");
  expect(onDone).toHaveBeenCalledExactlyOnceWith(false);
});
