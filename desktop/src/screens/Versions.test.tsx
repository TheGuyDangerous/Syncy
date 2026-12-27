import { act, fireEvent, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { api, type FileVersion, type Folder } from "../lib/api";
import { clearApiCache } from "../lib/useApi";
import Versions from "./Versions";

const folder = (id: string, label: string): Folder => ({
  id,
  label,
  path: `/Users/mira/${id}`,
  direction: "sendreceive",
  paused: false,
  added_at: "",
});
const version = (stamp: string, mod_time: string, size: number): FileVersion => ({
  stamp,
  path: `/Users/mira/documents/.syncy-versions/plan~${stamp}.md`,
  mod_time,
  size,
});

beforeEach(() => {
  clearApiCache();
  vi.spyOn(api, "folders").mockResolvedValue([folder("documents", "Documents"), folder("music", "")]);
});
afterEach(() => vi.restoreAllMocks());

const show = () => screen.getByRole<HTMLButtonElement>("button", { name: "Show versions" });

async function choose(user: ReturnType<typeof userEvent.setup>, name: string) {
  await user.click(screen.getByRole("button", { name: /^Folder/ }));
  await user.click(screen.getByRole("option", { name }));
}

it("asks for a folder and a file, then lists the versions in the order of the engine", async () => {
  const call = vi
    .spyOn(api, "versions")
    .mockResolvedValue([
      version("20260318-091500-010", "2026-03-01T07:00:00Z", 2048),
      version("20260318-091500-02", "2026-03-18T09:15:00Z", 512),
    ]);
  render(<Versions />);
  const user = userEvent.setup();
  await screen.findByText("Choose a folder");
  expect(show().disabled).toBe(true);
  fireEvent.change(screen.getByLabelText("File path"), { target: { value: "  notes/plan.md " } });
  expect(show().disabled).toBe(true);
  await choose(user, "Documents");
  await user.type(screen.getByLabelText("File path"), "{Enter}");

  expect(call).toHaveBeenCalledWith("documents", "notes/plan.md");
  expect(await screen.findByRole("heading", { name: "2 earlier versions" })).toBeTruthy();
  const [first, second] = screen.getAllByRole("listitem");
  expect(first.textContent).toContain("2.0 KB");
  expect(second.textContent).toContain("512 B");
  expect(screen.getByRole("status").textContent).toBe("2 earlier versions of plan.md");

  await choose(user, "music");
  expect(screen.queryByRole("listitem")).toBeNull();
});

it("says when nothing is kept, and when looking fails", async () => {
  const call = vi.spyOn(api, "versions").mockResolvedValue([]);
  render(<Versions />);
  const user = userEvent.setup();
  await screen.findByText("Choose a folder");
  await choose(user, "Documents");
  fireEvent.change(screen.getByLabelText("File path"), { target: { value: "docs/report.txt" } });
  await user.click(show());
  expect(await screen.findByText("report.txt")).toBeTruthy();
  expect(screen.getByRole("status").textContent).toBe("No earlier versions of report.txt");

  call.mockRejectedValue(new Error("fsafe: unsafe path"));
  await user.click(show());
  const alert = await screen.findByRole("alert");
  expect(alert.textContent).toContain("fsafe: unsafe path");
  expect(screen.queryByText("report.txt")).toBeNull();

  await user.click(show());
  expect(await screen.findByRole("alert")).not.toBe(alert);
});

it("leads to Folders when there are none, and says when they could not be loaded", async () => {
  vi.mocked(api.folders).mockResolvedValueOnce([]);
  const onNavigate = vi.fn();
  const { unmount } = render(<Versions onNavigate={onNavigate} />);
  expect(await screen.findByText("No folders yet")).toBeTruthy();
  expect(screen.queryByLabelText("File path")).toBeNull();
  await userEvent.click(screen.getByRole("button", { name: "Go to Folders" }));
  expect(onNavigate).toHaveBeenCalledWith("folders");
  unmount();

  clearApiCache();
  vi.mocked(api.folders).mockRejectedValueOnce(new Error("metadata: closed"));
  render(<Versions />);
  expect((await screen.findByRole("alert")).textContent).toContain("metadata: closed");
  await userEvent.click(screen.getByRole("button", { name: "Retry" }));
  expect(await screen.findByText("Choose a folder")).toBeTruthy();
  expect(screen.queryByRole("alert")).toBeNull();
});

it("drops the answer for a folder that is no longer chosen", async () => {
  let answer = (_: FileVersion[]) => {};
  vi.spyOn(api, "versions").mockReturnValue(new Promise((done) => (answer = done)));
  render(<Versions />);
  const user = userEvent.setup();
  await screen.findByText("Choose a folder");
  await choose(user, "Documents");
  await user.type(screen.getByLabelText("File path"), "plan.md{Enter}");
  await choose(user, "music");
  expect(show().hasAttribute("aria-disabled")).toBe(false);
  await act(async () => answer([version("20260318-091500", "2026-03-18T09:15:00Z", 2048)]));
  expect(screen.queryByRole("listitem")).toBeNull();
});
