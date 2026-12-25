import { beforeEach, expect, it, vi } from "vitest";
import { invoke } from "@tauri-apps/api/core";
import { getThemePref, setThemePref, syncAppearance } from "./theme";

const root = document.documentElement;

beforeEach(() => {
  localStorage.clear();
  root.removeAttribute("data-theme");
  vi.mocked(invoke).mockReset().mockResolvedValue(null);
});

it("applies and saves a choice, and tells the window", () => {
  setThemePref("dark");
  expect(root.dataset.theme).toBe("dark");
  expect(getThemePref()).toBe("dark");
  expect(invoke).toHaveBeenLastCalledWith("set_appearance", { theme: "dark" });
});

it("releases the window before it follows the system again", async () => {
  setThemePref("light");
  setThemePref("system");
  expect(invoke).toHaveBeenLastCalledWith("set_appearance", { theme: null });
  expect(root.dataset.theme).toBe("light");
  await vi.waitFor(() => expect(root.dataset.theme).toBeUndefined());
  expect(getThemePref()).toBe("system");
});

it("keeps the last choice when two follow each other quickly", async () => {
  setThemePref("system");
  setThemePref("dark");
  await syncAppearance();
  expect(root.dataset.theme).toBe("dark");
});

it("does not fail when there is no window", async () => {
  vi.mocked(invoke).mockRejectedValue(new Error("no such command"));
  await expect(syncAppearance("dark")).resolves.toBeUndefined();
});
