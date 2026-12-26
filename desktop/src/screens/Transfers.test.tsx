import { act, fireEvent, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { open } from "@tauri-apps/plugin-dialog";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { api, ApiError, type Device, type Folder, type SharedFolder } from "../lib/api";
import { reportEngine, resetEngine } from "../lib/engine";
import { clearApiCache } from "../lib/useApi";
import { ToastProvider } from "../components/Toast";
import Transfers from "./Transfers";

vi.mock("@tauri-apps/plugin-dialog", () => ({ open: vi.fn() }));

const LONG_AGO = "2020-01-01T00:00:00Z";
const friend = (id: string, last_seen = LONG_AGO): Device => ({
  id,
  name: id,
  trusted: true,
  last_seen,
  added_at: LONG_AGO,
});

let mine: Folder[];
let devices: Device[];
let shared: Record<string, () => Promise<SharedFolder[]>>;
const away = () => Promise.reject(new ApiError("friend is offline", 502));

const settle = () => act(async () => {});
const show = () =>
  render(
    <ToastProvider>
      <Transfers />
    </ToastProvider>,
  );
const sections = () => screen.getAllByRole("heading", { level: 2 }).map((h) => h.textContent);

beforeEach(() => {
  clearApiCache();
  resetEngine();
  reportEngine(true);
  mine = [];
  devices = [];
  shared = {};
  vi.spyOn(api, "devices").mockImplementation(async () => [...devices]);
  vi.spyOn(api, "folders").mockImplementation(async () => [...mine]);
  vi.spyOn(api, "friendFolders").mockImplementation((id) => shared[id]?.() ?? new Promise(() => {}));
  vi.spyOn(api, "addFolder").mockImplementation(async ({ id, path, label = "" }) => {
    mine.push({ id, path, label, direction: "sendreceive", paused: false, added_at: LONG_AGO });
  });
});
afterEach(() => {
  vi.useRealTimers();
  vi.restoreAllMocks();
});

it("puts the friends who have something to offer first", async () => {
  devices = ["Broken", "Away", "Nothing", "Asking", "Folders"].map((id) => friend(id));
  shared = {
    Broken: () => Promise.reject(new ApiError("stream reset", 500)),
    Away: away,
    Nothing: async () => [],
    Folders: async () => [{ id: "holiday", label: "Holiday" }],
  };
  show();
  await settle();
  expect(sections()).toEqual([
    "Shared by Folders",
    "Shared by Asking",
    "Shared by Nothing",
    "Shared by Broken",
    "Shared by Away",
    "You share",
  ]);
  expect(screen.getByRole("alert").textContent).toContain("stream reset");
  expect(screen.getByText("Away isn't reachable right now")).toBeTruthy();
  expect(screen.getByText("Nothing isn't sharing any folders yet")).toBeTruthy();
});

it("moves nothing while the pointer is in the list", async () => {
  devices = [friend("First"), friend("Second")];
  let answer = (_: SharedFolder[]) => {};
  shared = { Second: () => new Promise((resolve) => (answer = resolve)) };
  const { container } = show();
  await settle();
  const list = container.querySelector(".sharing-friends")!;
  fireEvent.pointerEnter(list);
  await act(async () => answer([{ id: "holiday" }]));
  expect(screen.getByText("holiday")).toBeTruthy();
  expect(sections().slice(0, 2)).toEqual(["Shared by First", "Shared by Second"]);
  fireEvent.pointerLeave(list);
  expect(sections().slice(0, 2)).toEqual(["Shared by Second", "Shared by First"]);
});

it("adds a folder, says so, and keeps the focus in the list", async () => {
  devices = [friend("Laptop")];
  shared = { Laptop: async () => [{ id: "one", label: "One" }, { id: "two", label: "Two" }] };
  vi.mocked(open).mockResolvedValue("/here/One");
  show();
  await settle();
  const [first, second] = screen.getAllByRole("button", { name: "Add to this device…" });
  await userEvent.click(first);
  await screen.findByText("Syncing here");
  expect(api.addFolder).toHaveBeenCalledWith({
    id: "one",
    path: "/here/One",
    label: "One",
    direction: "sendreceive",
  });
  expect(screen.getByText("Added One")).toBeTruthy();
  expect(document.activeElement).toBe(second);
});

it("does nothing when the picker is cancelled, and explains when adding fails", async () => {
  devices = [friend("Laptop")];
  shared = { Laptop: async () => [{ id: "one", label: "One" }] };
  vi.mocked(open).mockResolvedValue(null);
  show();
  await settle();
  const add = () => userEvent.click(screen.getByRole("button", { name: "Add to this device…" }));
  await add();
  expect(api.addFolder).not.toHaveBeenCalled();

  vi.mocked(open).mockResolvedValue("/here");
  vi.mocked(api.addFolder).mockRejectedValueOnce(new Error("destination is not writable"));
  await add();
  expect(screen.getByRole("alert").textContent).toBe("Couldn't add Onedestination is not writable");

  vi.mocked(open).mockRejectedValueOnce(new Error("not allowed"));
  await add();
  expect(screen.getByRole("alert").textContent).toBe("Couldn't open the folder pickernot allowed");
});

it("keeps the list while a friend is asked again", async () => {
  devices = [friend("Laptop")];
  shared = { Laptop: async () => [{ id: "one", label: "One" }] };
  show();
  await settle();
  shared = {};
  await userEvent.click(screen.getByRole("button", { name: "Refresh" }));
  expect(screen.getByRole("button", { name: "Checking…" })).toBeTruthy();
  expect(screen.getByText("One")).toBeTruthy();
});

it("asks an offline friend again when they were just seen, or after a while", async () => {
  vi.useFakeTimers();
  devices = [friend("Attic")];
  shared = { Attic: away };
  show();
  await settle();
  await act(async () => void vi.advanceTimersByTime(30_000));
  expect(api.friendFolders).toHaveBeenCalledTimes(1);

  devices = [friend("Attic", new Date().toISOString())];
  await act(async () => void vi.advanceTimersByTime(10_000));
  await settle();
  expect(api.friendFolders).toHaveBeenCalledTimes(2);

  shared = { Attic: async () => [{ id: "music" }] };
  await act(async () => void vi.advanceTimersByTime(60_000));
  await settle();
  expect(screen.getByText("music")).toBeTruthy();
});

it("reports a missing engine once, and asks everyone again when it is back", async () => {
  devices = [friend("One"), friend("Two")];
  const gone = () => {
    reportEngine(false);
    return Promise.reject(new ApiError("Can't reach the sync engine.", undefined, true));
  };
  const back = vi.fn(async () => [{ id: "music" }]);
  shared = { One: gone, Two: gone };
  show();
  await settle();
  expect(screen.queryAllByRole("alert")).toEqual([]);
  expect(screen.getByText("Couldn't ask One yet")).toBeTruthy();

  shared = { One: back, Two: back };
  act(() => reportEngine(true));
  await waitFor(() => expect(screen.getAllByText("music")).toHaveLength(2));
});

it("shows nobody as online, and asks nobody, while the engine is gone", async () => {
  devices = [friend("Laptop", new Date().toISOString()), friend("Silent")];
  shared = { Laptop: async () => [{ id: "one" }] };
  show();
  await settle();
  expect(screen.getByText("Online")).toBeTruthy();
  expect(screen.getByText("Asking Silent what they share…")).toBeTruthy();
  act(() => reportEngine(false));
  expect(screen.queryByText("Online")).toBeNull();
  expect(screen.queryByText(/^Asking/)).toBeNull();
  expect(screen.queryByRole("button", { name: "Checking…" })).toBeNull();
});

it("opens with the last answers, already in order", async () => {
  devices = [friend("Nothing"), friend("Laptop")];
  shared = { Nothing: async () => [], Laptop: async () => [{ id: "one", label: "One" }] };
  const { unmount } = show();
  await settle();
  unmount();
  shared = {};
  show();
  expect(sections().slice(0, 2)).toEqual(["Shared by Laptop", "Shared by Nothing"]);
  expect(screen.getByText("One")).toBeTruthy();
  await settle();
});

it("asks nobody while the window is hidden, and asks again when it is back", async () => {
  vi.useFakeTimers();
  devices = [friend("Attic")];
  shared = { Attic: away };
  show();
  await settle();
  const hidden = vi.spyOn(document, "hidden", "get").mockReturnValue(true);
  await act(async () => void vi.advanceTimersByTime(600_000));
  expect(api.friendFolders).toHaveBeenCalledTimes(1);

  hidden.mockReturnValue(false);
  await act(async () => void document.dispatchEvent(new Event("visibilitychange")));
  expect(api.friendFolders).toHaveBeenCalledTimes(2);
});
