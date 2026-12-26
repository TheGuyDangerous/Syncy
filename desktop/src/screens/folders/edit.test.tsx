import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { invoke } from "@tauri-apps/api/core";
import { ToastProvider } from "../../components/Toast";
import { api, type Folder } from "../../lib/api";
import { clearApiCache } from "../../lib/useApi";
import Folders from "../Folders";

const camera: Folder = {
  id: "camera",
  label: "Camera roll",
  path: "/Users/mira/Camera",
  direction: "sendreceive",
  paused: false,
  added_at: "2026-01-01T00:00:00Z",
};

let stored: Folder[];
const user = userEvent.setup();
const button = (name: string) => screen.getByRole("button", { name });

beforeEach(async () => {
  clearApiCache();
  stored = [camera, { ...camera, id: "notes", label: "" }];
  vi.spyOn(api, "folders").mockImplementation(async () => [...stored]);
  vi.spyOn(api, "editFolder").mockImplementation(async (id, edit) => {
    stored = stored.map((f) => (f.id === id ? { ...f, ...edit } : f));
    return stored.find((f) => f.id === id)!;
  });
  render(<Folders />, { wrapper: ToastProvider });
  await screen.findByText("Camera roll");
});

afterEach(() => {
  vi.restoreAllMocks();
});

it("pauses and resumes a folder, also before the list has answered again", async () => {
  vi.mocked(api.folders).mockReturnValue(new Promise(() => {}));
  await user.click(button("Pause Camera roll"));
  await screen.findByText("Paused Camera roll");
  expect(api.editFolder).toHaveBeenLastCalledWith("camera", { paused: true });
  expect(document.activeElement).toBe(button("Resume Camera roll"));
  expect(button("Pause notes")).toBeTruthy();

  await user.click(button("Resume Camera roll"));
  await screen.findByText("Resumed Camera roll");
  expect(api.editFolder).toHaveBeenLastCalledWith("camera", { paused: false });
  expect(button("Pause Camera roll")).toBeTruthy();
});

it("asks once when Pause is pressed twice, and says why it failed", async () => {
  let fail = (_: Error) => {};
  vi.mocked(api.editFolder).mockReturnValueOnce(new Promise((_, reject) => (fail = reject)));
  await user.dblClick(button("Pause Camera roll"));
  expect(api.editFolder).toHaveBeenCalledOnce();
  fail(new Error("database is locked"));
  expect((await screen.findByRole("alert")).textContent).toBe(
    "Couldn't pause Camera rolldatabase is locked",
  );
  expect(button("Pause Camera roll")).toBeTruthy();
});

it("changes the name and the direction in the dialog", async () => {
  await user.click(button("Edit Camera roll"));
  const dialog = within(screen.getByRole("dialog", { name: "Edit folder" }));
  const name = dialog.getByLabelText<HTMLInputElement>("Name");
  expect(name.value).toBe("Camera roll");
  expect(dialog.getByTitle("/Users/mira/Camera")).toBeTruthy();
  await user.clear(name);
  await user.type(name, "  Photos ");
  await user.click(dialog.getByRole("button", { name: "Direction Send & receive" }));
  await user.click(dialog.getByRole("option", { name: "Receive only" }));

  vi.mocked(api.editFolder).mockRejectedValueOnce(new Error("this folder is not synced any more"));
  await user.click(dialog.getByRole("button", { name: "Save" }));
  expect((await dialog.findByRole("alert")).textContent).toBe(
    "Couldn't save the changes: this folder is not synced any more",
  );
  await user.click(dialog.getByRole("button", { name: "Save" }));
  await screen.findByText("Saved Photos");
  expect(api.editFolder).toHaveBeenLastCalledWith("camera", { label: "Photos", direction: "receiveonly" });
  expect(screen.queryByRole("dialog")).toBeNull();
  expect(document.activeElement).toBe(button("Edit Photos"));
  expect(screen.getByText("Receive only")).toBeTruthy();
});

it("shows the folder in the file manager and says when it is gone", async () => {
  await user.click(button("Show in file manager: Camera roll"));
  expect(invoke).toHaveBeenLastCalledWith("plugin:opener|reveal_item_in_dir", { paths: [camera.path] });
  vi.mocked(invoke).mockRejectedValueOnce("No such file or directory (os error 2)");
  await user.click(button("Show in file manager: Camera roll"));
  expect((await screen.findByRole("alert")).textContent).toContain("Couldn't show Camera roll");
});
