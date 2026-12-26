import { invoke } from "@tauri-apps/api/core";
import { listen } from "@tauri-apps/api/event";
import { render } from "@testing-library/react";
import { beforeEach, expect, it, vi } from "vitest";
import { useMaximizeButton } from "./maximizeButton";
import type { Platform } from "./useWindow";

function Button({ platform }: { platform: Platform }) {
  return <button ref={useMaximizeButton(platform)}>Maximize</button>;
}

beforeEach(() => {
  vi.clearAllMocks();
  delete document.documentElement.dataset.maximizeButton;
});

it("tells Windows where the button is, in screen pixels", () => {
  vi.stubGlobal("devicePixelRatio", 1.5);
  vi.stubGlobal("innerWidth", 1000);
  const box = { right: 954, top: 0, width: 46, height: 36 } as DOMRect;
  vi.spyOn(HTMLElement.prototype, "getBoundingClientRect").mockReturnValueOnce(box);
  render(<Button platform="windows" />);
  expect(invoke).toHaveBeenCalledWith("place_maximize_button", {
    place: { right: 69, top: 0, width: 69, height: 54 },
  });
  vi.unstubAllGlobals();
});

it("shows the hover that Windows reports", () => {
  render(<Button platform="windows" />);
  const [name, onState] = vi.mocked(listen).mock.calls[0];
  expect(name).toBe("maximize-button");
  onState({ event: name, id: 1, payload: "hover" });
  expect(document.documentElement.dataset.maximizeButton).toBe("hover");
});

it("leaves the button to the page on Linux", () => {
  render(<Button platform="linux" />);
  expect(invoke).not.toHaveBeenCalled();
  expect(listen).not.toHaveBeenCalled();
});
