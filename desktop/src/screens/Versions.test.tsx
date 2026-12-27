import { act, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { api, type VersionedFile } from "../lib/api";
import { clearApiCache } from "../lib/useApi";
import Versions from "./Versions";
import { file, folder } from "./versions/testData";

beforeEach(() => {
  clearApiCache();
  vi.spyOn(api, "folders").mockResolvedValue([folder("documents", "Documents"), folder("music", "")]);
});
afterEach(() => vi.restoreAllMocks());

const search = () => screen.getByRole<HTMLInputElement>("textbox", { name: "Search files" });

async function choose(user: ReturnType<typeof userEvent.setup>, name: string) {
  await user.click(screen.getByRole("button", { name: /^Folder/ }));
  await user.click(screen.getByRole("option", { name }));
}

it("lists the files of a folder and searches them without asking for a path", async () => {
  const call = vi
    .spyOn(api, "versionedFiles")
    .mockResolvedValue([file("notes/Plan.md", 3), file("report.txt", 1, true)]);
  render(<Versions />);
  const user = userEvent.setup();
  await screen.findByText("Choose a folder");
  expect(search().disabled).toBe(true);
  await choose(user, "Documents");
  expect(call).toHaveBeenCalledWith("documents");
  expect(await screen.findByRole("heading", { name: "2 files" })).toBeTruthy();
  const [plan, report] = screen.getAllByRole("listitem");
  expect(plan.textContent).toContain("3 earlier versions");
  expect(plan.textContent).not.toContain("Not in the folder now");
  expect(report.textContent).toContain("Not in the folder now");

  await user.type(search(), "plan");
  expect(screen.getAllByRole("listitem")).toHaveLength(1);
  expect(screen.getByRole("status").textContent).toBe("1 file found");
  await user.type(search(), "x");
  expect(screen.getByText("No file found")).toBeTruthy();
});

it("shows a part of a long list", async () => {
  const many = Array.from({ length: 201 }, (_, i) => file(`photo ${i}.jpg`));
  vi.spyOn(api, "versionedFiles").mockResolvedValue(many);
  vi.mocked(api.folders).mockResolvedValue([folder("photos", "Photos")]);
  render(<Versions />);
  expect(await screen.findByRole("heading", { name: "201 files" })).toBeTruthy();
  expect(screen.getAllByRole("listitem")).toHaveLength(200);
  expect(screen.getByText(/Search to find the others/)).toBeTruthy();
});

it("says when nothing is kept, and when looking fails", async () => {
  const call = vi.spyOn(api, "versionedFiles").mockResolvedValueOnce([]);
  render(<Versions />);
  const user = userEvent.setup();
  await screen.findByText("Choose a folder");
  await choose(user, "Documents");
  expect(await screen.findByText("No earlier versions")).toBeTruthy();

  call.mockRejectedValueOnce(new Error("cannot read the folder"));
  await choose(user, "music");
  expect((await screen.findByRole("alert")).textContent).toContain("cannot read the folder");
  expect(screen.queryByText("No earlier versions")).toBeNull();
});

it("leads to Folders when there are none, and says when they could not be loaded", async () => {
  vi.mocked(api.folders).mockResolvedValueOnce([]);
  const onNavigate = vi.fn();
  const { unmount } = render(<Versions onNavigate={onNavigate} />);
  expect(await screen.findByText("No folders yet")).toBeTruthy();
  expect(screen.queryByRole("textbox")).toBeNull();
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
  let answer = (_: VersionedFile[]) => {};
  vi.spyOn(api, "versionedFiles")
    .mockReturnValueOnce(new Promise((done) => (answer = done)))
    .mockResolvedValueOnce([]);
  render(<Versions />);
  const user = userEvent.setup();
  await screen.findByText("Choose a folder");
  await choose(user, "Documents");
  await choose(user, "music");
  await act(async () => answer([file("plan.md")]));
  expect(screen.queryByRole("listitem")).toBeNull();
});
