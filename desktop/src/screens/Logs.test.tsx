import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { api, type AiConfigView, type LogLine } from "../lib/api";
import { clearApiCache } from "../lib/useApi";
import Logs from "./Logs";

const STARTED: LogLine = { id: 1, time: "2026-03-18T08:00:00Z", level: "INFO", message: "started" };
const FAILED: LogLine = {
  id: 2,
  time: "2026-03-18T08:01:00Z",
  level: "ERROR",
  message: "sync failed",
  detail: 'folder=Documents error="disk full"',
};
const STARTED_TEXT = "2026-03-18T08:00:00Z INFO started";
const FAILED_TEXT = '2026-03-18T08:01:00Z ERROR sync failed folder=Documents error="disk full"';

const assistant = (enabled: boolean) =>
  vi.spyOn(api, "aiConfig").mockResolvedValue({ enabled } as AiConfigView);

beforeEach(() => {
  clearApiCache();
  vi.spyOn(api, "logs").mockImplementation(async (level) => (level ? [FAILED] : [FAILED, STARTED]));
});
afterEach(() => vi.restoreAllMocks());

it("shows the reason of a failed sync and copies the lines, oldest first", async () => {
  assistant(false);
  const user = userEvent.setup();
  render(<Logs />);
  expect((await screen.findByText(/^sync failed/)).textContent).toBe("Errorsync failed");
  expect(screen.getByText(FAILED.detail!)).toBeTruthy();
  await user.click(screen.getByRole("button", { name: "Copy this list" }));
  expect(await navigator.clipboard.readText()).toBe(`${STARTED_TEXT}\n${FAILED_TEXT}`);
  expect(screen.queryByRole("button", { name: "Explain these lines" })).toBeNull();
});

it("sends only the lines on the screen to the assistant, and only after a click", async () => {
  assistant(true);
  const user = userEvent.setup();
  const analyze = vi.spyOn(api, "analyzeLogs").mockResolvedValue({ text: "Free some space." });
  render(<Logs />);
  await screen.findByRole("button", { name: "Explain these lines" });
  await user.click(screen.getByRole("button", { name: "Problems" }));
  await vi.waitFor(() => expect(screen.getAllByRole("listitem")).toHaveLength(1));
  expect(analyze).not.toHaveBeenCalled();

  await user.click(screen.getByRole("button", { name: "Explain these lines" }));
  expect(analyze.mock.calls).toEqual([[FAILED_TEXT]]);
  expect(await screen.findByText("Free some space.")).toBeTruthy();

  analyze.mockRejectedValue(new Error("ai: provider returned 429"));
  await user.click(screen.getByRole("button", { name: "Explain these lines" }));
  expect((await screen.findByRole("alert")).textContent).toContain("Couldn't explain the logs");
});
