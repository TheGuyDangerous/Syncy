import { act, fireEvent, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { listen } from "@tauri-apps/api/event";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import App from "./App";
import { api, type Folder } from "./lib/api";
import { reportEngine, resetEngine } from "./lib/engine";
import { clearApiCache } from "./lib/useApi";

vi.mock("@tauri-apps/plugin-dialog", () => ({ open: vi.fn(async () => null) }));
vi.mock("@tauri-apps/plugin-autostart", () => ({ isEnabled: vi.fn(async () => true) }));

const DOCUMENTS: Folder = {
  id: "documents",
  label: "Documents",
  path: "/Users/mira/Documents",
  direction: "sendreceive",
  paused: false,
  added_at: "",
};

beforeEach(() => {
  clearApiCache();
  resetEngine();
  reportEngine(true);
  vi.spyOn(api, "status").mockResolvedValue({ device_id: "SELF", folders: 1, devices: 0 });
  vi.spyOn(api, "folders").mockResolvedValue([DOCUMENTS]);
  vi.spyOn(api, "devices").mockResolvedValue([]);
  vi.spyOn(api, "invite").mockResolvedValue({ code: "SYNCY1-sample" });
  vi.spyOn(api, "friendRequests").mockResolvedValue([]);
  vi.spyOn(api, "discovery").mockResolvedValue({ local: true, internet: false });
  vi.spyOn(api, "aiConfig").mockRejectedValue(new Error("no"));
  vi.spyOn(api, "conflicts").mockResolvedValue([{ folder_id: "documents", path: "a.txt" }]);
  vi.spyOn(api, "explainConflict").mockRejectedValue(new Error("ai: assistant is disabled"));
});
afterEach(() => vi.restoreAllMocks());

const heading = () => screen.getByRole("heading", { level: 1 });
const press = async (name: string) =>
  userEvent.click(await screen.findByRole("button", { name }));

it("gives the focus to the new title when the button that led there is gone", async () => {
  render(<App />);
  expect(document.activeElement).toBe(document.body);
  await press("Review conflicts");
  expect(heading().textContent).toBe("Conflicts");
  expect(document.activeElement).toBe(heading());

  await press("Explain a.txt");
  await press("Open Settings");
  expect(heading().textContent).toBe("Settings");
  expect(document.activeElement).toBe(heading());
});

it("leaves the focus where it still is", async () => {
  render(<App />);
  await press("Devices");
  expect(heading().textContent).toBe("Devices");
  expect(document.activeElement).toBe(screen.getByRole("button", { name: "Devices" }));
});

it("does not take the focus from a dialog that opens with the screen", async () => {
  vi.mocked(api.conflicts).mockResolvedValue([]);
  render(<App />);
  await press("Add a friend");
  expect(document.activeElement).toBe(await screen.findByLabelText("Their invite code"));
});

it("opens Settings from the app menu, but not behind a dialog", async () => {
  render(<App />);
  const [, choose] = vi.mocked(listen).mock.lastCall!;
  const settings = () => act(() => choose({ event: "open-settings", id: 1, payload: null }));
  await press("Folders");
  await press("Add by path…");
  settings();
  expect(heading().textContent).toBe("Folders");
  await press("Cancel");
  settings();
  expect(heading().textContent).toBe("Settings");
});

it("scrolls the panel with the keys, also from the sidebar", async () => {
  render(<App />);
  const panel = screen.getByRole("main");
  const to = vi.spyOn(panel, "scrollTo").mockImplementation(() => {});
  vi.spyOn(panel, "clientHeight", "get").mockReturnValue(500);
  vi.spyOn(panel, "scrollHeight", "get").mockReturnValue(900);
  panel.scrollTop = 100;
  /** Where the panel goes to, if this key is for it. */
  const top = (from: Element, key: string, more = {}) => {
    to.mockClear();
    const handled = !fireEvent.keyDown(from, { key, ...more });
    const call = to.mock.lastCall as unknown as [ScrollToOptions] | undefined;
    expect(handled).toBe(call !== undefined);
    return call?.[0].top;
  };

  const inSidebar = screen.getByRole("button", { name: "Folders" });
  expect(top(document.body, "End")).toBe(900);
  expect(top(inSidebar, "Home")).toBe(0);
  expect(top(inSidebar, "PageDown")).toBe(525);
  expect(top(document.body, "ArrowUp")).toBe(60);
  expect(top(document.body, "End", { shiftKey: true })).toBeUndefined();
  expect(top(inSidebar, "Enter")).toBeUndefined();
  // Inside the panel the browser does it.
  expect(top(await screen.findByRole("button", { name: "Review conflicts" }), "End")).toBeUndefined();
});
