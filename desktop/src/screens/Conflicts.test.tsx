import { act, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { api, type Conflict, type Folder } from "../lib/api";
import { clearApiCache } from "../lib/useApi";
import Conflicts from "./Conflicts";

const folder = (id: string, label: string, path: string): Folder => ({
  id,
  label,
  path,
  direction: "sendreceive",
  paused: false,
  added_at: "",
});
const BUDGET: Conflict = {
  folder_id: "documents",
  path: "2026/Q3/budget.sync-conflict-20260318-081204-QF7K2MN.xlsx",
};
const LOGO: Conflict = {
  folder_id: "team",
  path: "logo.sync-conflict-20260315-200101-ABX2PLK.svg",
};

beforeEach(() => {
  clearApiCache();
  vi.spyOn(api, "folders").mockResolvedValue([
    folder("documents", "Documents", "/Users/mira/Documents"),
    folder("team", "Team assets", "D:\\Team"),
  ]);
});
afterEach(() => {
  vi.restoreAllMocks();
  vi.useRealTimers();
});

const rows = () => screen.getAllByRole("listitem");
const explain = (name: string) => screen.getByRole("button", { name: `Explain ${name}` });

it("names the file, where it is and where the other copy is from", async () => {
  vi.spyOn(api, "conflicts").mockResolvedValue([BUDGET, LOGO]);
  render(<Conflicts />);
  await screen.findByRole("heading", { name: "2 conflicting files" });
  await screen.findByText("Documents");

  const [budget, logo] = rows();
  expect(within(budget).getByText("budget.xlsx")).toBeTruthy();
  expect(budget.textContent).toContain("In Documents,2026/Q3");
  expect(budget.textContent).toContain("Other copy from QF7K2MN");
  expect(budget.querySelector(".conflicts-where")?.getAttribute("title")).toBe(
    "/Users/mira/Documents/2026/Q3/budget.sync-conflict-20260318-081204-QF7K2MN.xlsx",
  );
  // At the top level of a folder there is no path to show.
  expect(logo.textContent).toContain("In Team assetsOther copy");
  expect(logo.querySelector(".conflicts-where")?.getAttribute("title")).toBe(
    "D:\\Team\\logo.sync-conflict-20260315-200101-ABX2PLK.svg",
  );
});

it("still lists a file with another name in a folder it does not know", async () => {
  vi.mocked(api.folders).mockRejectedValue(new Error("no"));
  vi.spyOn(api, "conflicts").mockResolvedValue([{ folder_id: "music", path: "a/odd name.txt" }]);
  render(<Conflicts />);
  await screen.findByRole("heading", { name: "1 conflicting file" });
  expect(rows()[0].textContent).toContain("odd name.txtIn music,a");
  expect(rows()[0].textContent).not.toContain("Other copy");
});

it("explains two conflicts at the same time, each in its own row", async () => {
  vi.spyOn(api, "conflicts").mockResolvedValue([BUDGET, LOGO]);
  const answers: ((v: { text: string }) => void)[] = [];
  const call = vi
    .spyOn(api, "explainConflict")
    .mockImplementation(() => new Promise((done) => answers.push(done)));
  render(<Conflicts />);
  const user = userEvent.setup({ pointerEventsCheck: 0 });
  await user.click(await screen.findByRole("button", { name: "Explain budget.xlsx" }));
  await user.click(screen.getByRole("button", { name: "Explaining… budget.xlsx" }));
  await user.click(explain("logo.svg"));
  expect(call.mock.calls).toEqual([
    [{ folder: "documents", path: BUDGET.path }],
    [{ folder: "team", path: LOGO.path }],
  ]);

  await act(async () => answers[1]({ text: "Two logos." }));
  expect(within(rows()[1]).getByRole("status").textContent).toBe("Two logos.");
  // Already there, so that a screen reader hears what comes into it.
  expect(within(rows()[0]).getByRole("status").textContent).toBe("");
  expect(screen.getByRole("button", { name: "Explaining… budget.xlsx" })).toBeTruthy();
});

it("puts the same explanation on the page again after a second try", async () => {
  vi.spyOn(api, "conflicts").mockResolvedValue([BUDGET]);
  vi.spyOn(api, "explainConflict").mockResolvedValue({ text: "Because." });
  render(<Conflicts />);
  const user = userEvent.setup();
  await user.click(await screen.findByRole("button", { name: "Explain budget.xlsx" }));
  const first = screen.getByText("Because.");
  const status = screen.getByRole("status");
  await user.click(explain("budget.xlsx"));
  expect(screen.getByText("Because.")).not.toBe(first);
  expect(screen.getByRole("status")).toBe(status);
});

it("leads to the assistant's settings when it is off, and shows other errors", async () => {
  vi.spyOn(api, "conflicts").mockResolvedValue([BUDGET]);
  const call = vi.spyOn(api, "explainConflict");
  const onNavigate = vi.fn();
  render(<Conflicts onNavigate={onNavigate} />);
  const user = userEvent.setup();

  call.mockRejectedValue(new Error("ai: provider returned 429 Too Many Requests"));
  await user.click(await screen.findByRole("button", { name: "Explain budget.xlsx" }));
  expect(screen.getByRole("alert").textContent).toContain("429 Too Many Requests");

  call.mockRejectedValue(new Error("ai: assistant is disabled"));
  await user.click(explain("budget.xlsx"));
  await user.click(screen.getByRole("button", { name: "Open Settings" }));
  expect(onNavigate).toHaveBeenCalledWith("settings", "integrations");
});

it("refreshes by itself, keeps the answers, and does not claim that all is well after an error", async () => {
  vi.useFakeTimers();
  const list = vi.spyOn(api, "conflicts").mockResolvedValue([BUDGET]);
  vi.spyOn(api, "explainConflict").mockResolvedValue({ text: "Because." });
  render(<Conflicts />);
  await act(async () => {});
  await act(async () => explain("budget.xlsx").click());

  list.mockResolvedValue([BUDGET, LOGO]);
  await act(async () => vi.advanceTimersByTime(15_000));
  expect(rows()).toHaveLength(2);
  expect(screen.getByText("Because.")).toBeTruthy();

  list.mockResolvedValue([]);
  await act(async () => vi.advanceTimersByTime(15_000));
  expect(screen.getByText("No conflicts")).toBeTruthy();

  list.mockRejectedValue(new Error("disk error"));
  await act(async () => vi.advanceTimersByTime(15_000));
  expect(screen.getByRole("alert").textContent).toContain("Couldn't refresh conflicts");
  expect(screen.queryByText("No conflicts")).toBeNull();
});
