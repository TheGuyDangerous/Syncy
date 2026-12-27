import { act, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { api, type HistoryEntry } from "../lib/api";
import { formatDateTime } from "../lib/format";
import { clearApiCache } from "../lib/useApi";
import History from "./History";

const entry = (id: number, more: Partial<HistoryEntry> = {}): HistoryEntry => ({
  id,
  time: new Date().toISOString(),
  kind: "received",
  folder_id: "docs",
  folder: "Documents",
  device_id: "LAPTOP",
  device: "Mira's laptop",
  path: `notes/file-${id}.txt`,
  ...more,
});

beforeEach(clearApiCache);
afterEach(() => {
  vi.restoreAllMocks();
  vi.useRealTimers();
});

const texts = () => screen.getAllByRole("listitem").map((row) => row.querySelector(".row-body")?.textContent);

it("shows file, folder, device and time, and copies the same", async () => {
  const user = userEvent.setup();
  const time = "2026-03-15T08:30:00Z";
  const failed = { path: "", error: "write a.txt: no space left on device" };
  vi.spyOn(api, "history").mockResolvedValue([
    entry(7, { kind: "sync", path: "", files: 2 }),
    entry(6, { kind: "sync", path: "" }),
    entry(5, { kind: "error", ...failed }),
    entry(4, { kind: "error", ...failed, device_id: "", device: "" }),
    entry(3, { kind: "restored", device_id: "", device: "" }),
    entry(2, { kind: "conflict", path: "a.sync-conflict-20260318-081204-QF7K2MN.xlsx" }),
    entry(1, { time }),
  ]);
  render(<History />);
  await screen.findByRole("heading", { name: "Today" });
  expect(texts()).toEqual([
    "Documents synced2 files from Mira's laptop",
    "Documents syncedWorks again with Mira's laptop",
    "Documents didn't sync with Mira's laptopThe disk is full.",
    "Documents can't be syncedThe disk is full.",
    "file-3.txtEarlier version put back, in Documents/notes",
    "a.xlsxAlso changed on Mira's laptop. Both versions are in Documents",
    "file-1.txtFrom Mira's laptop, in Documents/notes",
  ]);
  await user.click(screen.getByRole("button", { name: "Copy this list" }));
  const copied = await navigator.clipboard.readText();
  expect(copied.split("\n")).toHaveLength(7);
  expect(copied).toContain(`${formatDateTime(time)}\tfile-1.txt\tFrom Mira's laptop, in Documents/notes`);
});

it("filters, and loads older entries on request", async () => {
  const user = userEvent.setup();
  const history = vi.spyOn(api, "history").mockImplementation(async (kind, before) => {
    if (kind === "error") return [];
    return before ? [entry(5)] : Array.from({ length: 100 }, (_, i) => entry(105 - i));
  });
  render(<History />);
  await user.click(await screen.findByRole("button", { name: "Show older" }));
  expect(history).toHaveBeenLastCalledWith("", "6");
  expect(texts()).toHaveLength(101);
  expect(screen.queryByRole("button", { name: "Show older" })).toBeNull();

  await user.click(screen.getByRole("button", { name: "Errors" }));
  expect(history).toHaveBeenLastCalledWith("error");
  expect(await screen.findByText("Nothing of this kind yet")).toBeTruthy();
  expect(screen.queryAllByRole("listitem")).toEqual([]);
});

it("says that nothing was synced only when the engine said so", async () => {
  vi.useFakeTimers();
  const history = vi.spyOn(api, "history").mockRejectedValue(new Error("disk error"));
  render(<History />);
  await act(async () => {});
  expect(screen.getByRole("alert").textContent).toContain("disk error");
  expect(screen.queryByText("Nothing synced yet")).toBeNull();
  history.mockResolvedValue([]);
  await act(async () => vi.advanceTimersByTime(10_000));
  expect(screen.getByText("Nothing synced yet")).toBeTruthy();
});
