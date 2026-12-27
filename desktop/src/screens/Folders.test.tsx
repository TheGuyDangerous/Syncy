import { act, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { open } from "@tauri-apps/plugin-dialog";
import { ToastProvider } from "../components/Toast";
import { api, type Folder } from "../lib/api";
import { clearApiCache } from "../lib/useApi";
import Folders from "./Folders";

vi.mock("@tauri-apps/plugin-dialog", () => ({ open: vi.fn() }));

const folder = (id: string, label = "", more: Partial<Folder> = {}): Folder => ({
  id,
  label,
  path: `/Users/mira/${id}`,
  direction: "sendreceive",
  paused: false,
  added_at: "2026-01-01T00:00:00Z",
  ...more,
});

let stored: Folder[];
const pick = vi.mocked(open);
const user = userEvent.setup();

beforeEach(() => {
  clearApiCache();
  stored = [folder("documents", "Documents"), folder("camera", "Camera roll"), folder("notes")];
  pick.mockReset().mockResolvedValue("/Volumes/Backup/Documents");
  vi.spyOn(api, "folders").mockImplementation(async () => [...stored]);
  vi.spyOn(api, "addFolder").mockImplementation(async (f) => {
    stored = [...stored, folder(f.id, f.label, f)];
  });
  vi.spyOn(api, "removeFolder").mockImplementation(async (id) => {
    stored = stored.filter((f) => f.id !== id);
  });
});

afterEach(() => {
  vi.useRealTimers();
  vi.restoreAllMocks();
});

const show = (props = {}) =>
  render(
    <ToastProvider>
      <Folders {...props} />
    </ToastProvider>,
  );
const button = (name: string) => screen.getByRole("button", { name });
const inDialog = () => within(screen.getByRole("dialog"));

it("adds a picked folder under an id that is still free", async () => {
  stored.push(folder("documents-2"));
  show();
  await screen.findByText("Camera roll");
  await user.click(button("Add folder"));
  const dialog = within(await screen.findByRole("dialog", { name: "Add folder" }));
  expect(dialog.getByText("documents-3")).toBeTruthy();
  const name = dialog.getByLabelText("Name");
  await user.clear(name);
  await user.type(name, "  Old papers {Enter}");
  expect(await screen.findByText("Added Old papers")).toBeTruthy();
  expect(api.addFolder).toHaveBeenCalledExactlyOnceWith({
    id: "documents-3",
    path: "/Volumes/Backup/Documents",
    label: "Old papers",
    direction: "sendreceive",
  });
  expect(screen.queryByRole("dialog")).toBeNull();
  expect(document.activeElement).toBe(button("Add folder"));
  expect(await screen.findByText("Old papers")).toBeTruthy();
});

it("asks for the known ids first when the list has not loaded", async () => {
  const folders = vi.mocked(api.folders).mockReturnValueOnce(new Promise(() => {}));
  show();
  await user.click(button("Add folder"));
  await user.click(within(await screen.findByRole("dialog")).getByRole("button", { name: "Add folder" }));
  await screen.findByText("Added Documents");
  expect(folders.mock.calls.length).toBeGreaterThan(1);
  expect(vi.mocked(api.addFolder).mock.calls[0][0].id).toBe("documents-2");
});

it("changes nothing when the picker is cancelled", async () => {
  pick.mockResolvedValue(null);
  show();
  await screen.findByText("Camera roll");
  await user.click(button("Add folder"));
  expect(screen.queryByRole("dialog")).toBeNull();
  expect(screen.queryByRole("alert")).toBeNull();
});

it("keeps the typed name and the first folder when another one is chosen", async () => {
  show();
  await user.click(button("Add folder"));
  await screen.findByRole("dialog");
  pick.mockResolvedValueOnce(null);
  await user.click(button("Choose another…"));
  expect(inDialog().getByTitle("/Volumes/Backup/Documents")).toBeTruthy();

  pick.mockResolvedValueOnce("/Volumes/Backup/Photos");
  await user.click(button("Choose another…"));
  expect(inDialog().getByTitle("/Volumes/Backup/Photos")).toBeTruthy();
  const name = inDialog().getByLabelText<HTMLInputElement>("Name");
  expect(name.value).toBe("Photos");

  await user.type(name, " 2026");
  pick.mockResolvedValueOnce("/Volumes/Backup/Scans");
  await user.click(button("Choose another…"));
  expect(name.value).toBe("Photos 2026");
});

it("says why the picker or the engine failed", async () => {
  pick.mockRejectedValueOnce(new Error("not allowed"));
  show();
  await screen.findByText("Camera roll");
  await user.click(button("Add folder"));
  expect((await screen.findByRole("alert")).textContent).toContain("Couldn't open the folder picker");

  vi.mocked(api.addFolder).mockRejectedValueOnce(new Error("path overlaps"));
  await user.click(button("Add folder"));
  const submit = within(await screen.findByRole("dialog")).getByRole("button", { name: "Add folder" });
  await user.click(submit);
  expect((await inDialog().findByRole("alert")).textContent).toBe(
    "Couldn't add this folder: path overlaps",
  );
  expect(screen.getAllByRole("alert")).toHaveLength(1);
});

it("needs an id and a path, and says when the id is in use", async () => {
  show();
  await screen.findByText("Camera roll");
  await user.click(button("Add by path…"));
  const dialog = inDialog();
  await user.click(dialog.getByRole("button", { name: "Add folder" }));
  expect(dialog.getByRole("alert").textContent).toBe("Folder ID and path are required.");
  expect(document.activeElement).toBe(dialog.getByLabelText("Folder ID"));

  await user.keyboard("camera");
  expect(dialog.getByRole("status").textContent).toContain("replaces the path, name and direction");
  expect(document.activeElement?.getAttribute("aria-describedby")).toBe(dialog.getByRole("status").id);
  expect(dialog.getByRole("button", { name: "Replace folder" })).toBeTruthy();
  await user.keyboard("-2{Enter}");
  expect(dialog.getByRole("status").textContent).toBe("");
  expect(dialog.getByRole("button", { name: "Add folder" })).toBeTruthy();
  expect(document.activeElement).toBe(dialog.getByLabelText("Path"));
  expect(api.addFolder).not.toHaveBeenCalled();

  await user.click(dialog.getByRole("button", { name: "Direction Send & receive" }));
  await user.keyboard("{ArrowDown}{Enter}");
  expect(dialog.getByText("Your changes go out. Changes by others don't come in.")).toBeTruthy();
  await user.type(dialog.getByLabelText("Path"), "/srv/camera{Enter}");
  await screen.findByText("Added camera-2");
  expect(api.addFolder).toHaveBeenCalledExactlyOnceWith({
    id: "camera-2",
    path: "/srv/camera",
    label: undefined,
    direction: "sendonly",
  });
});

it("keeps a paused folder paused when its path is replaced", async () => {
  stored = [folder("camera", "Camera roll", { paused: true })];
  show();
  await screen.findByText("Camera roll");
  await user.click(button("Add by path…"));
  await user.type(inDialog().getByLabelText("Folder ID"), "camera");
  await user.type(inDialog().getByLabelText("Path"), "/srv/camera{Enter}");
  await screen.findByText("Added camera");
  expect(vi.mocked(api.addFolder).mock.calls[0][0]).toMatchObject({ path: "/srv/camera", paused: true });
});

it("removes a folder only after the question, and keeps the focus in the list", async () => {
  show();
  await screen.findByText("Camera roll");
  await user.click(button("Remove Camera roll"));
  expect(document.activeElement).toBe(button("Cancel"));
  await user.keyboard("{Escape}");
  expect(api.removeFolder).not.toHaveBeenCalled();
  expect(document.activeElement).toBe(button("Remove Camera roll"));

  vi.mocked(api.folders).mockReturnValue(new Promise(() => {}));
  await user.click(button("Remove Camera roll"));
  await user.click(button("Remove"));
  await screen.findByText("Stopped syncing Camera roll. Files stay on disk.");
  expect(screen.queryByText("Camera roll")).toBeNull();
  expect(document.activeElement).toBe(button("Show in file manager: notes"));
});

it("keeps the row when removing fails", async () => {
  vi.mocked(api.removeFolder).mockRejectedValueOnce(new Error("metadata: not found"));
  show();
  await screen.findByText("Camera roll");
  await user.click(button("Remove Camera roll"));
  await user.click(button("Remove"));
  const alert = await screen.findByRole("alert");
  expect(alert.textContent).toBe("Couldn't remove Camera rollmetadata: not found");
  expect(button("Remove Camera roll")).toBeTruthy();
});

it("has one main button: in the empty state when there is one", async () => {
  stored = [];
  show();
  const main = () => [...document.querySelectorAll(".btn--primary")].map((b) => b.textContent);
  expect(main()).toEqual(["Add folder"]);
  await screen.findByText("No folders yet");
  expect(main()).toEqual(["Choose a folder…"]);
  await user.click(button("Choose a folder…"));
  await user.click(within(await screen.findByRole("dialog")).getByRole("button", { name: "Add folder" }));
  await screen.findByRole("list", { name: "Folders" });
  expect(document.activeElement).toBe(button("Add folder"));
});

it("opens the picker once when another screen asked for it", async () => {
  show({ autoOpen: true });
  await screen.findByRole("dialog", { name: "Add folder" });
  expect(pick).toHaveBeenCalledOnce();
});

it("refreshes every 15 seconds, but not while a question is open", async () => {
  vi.useFakeTimers();
  show();
  await act(() => vi.advanceTimersByTimeAsync(0));
  const calls = () => vi.mocked(api.folders).mock.calls.length;
  expect(calls()).toBe(1);
  await act(() => vi.advanceTimersByTimeAsync(15_000));
  expect(calls()).toBe(2);
  act(() => button("Remove notes").click());
  await act(() => vi.advanceTimersByTimeAsync(60_000));
  expect(calls()).toBe(2);
});
