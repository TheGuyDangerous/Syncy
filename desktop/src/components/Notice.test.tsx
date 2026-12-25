import { act, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, it } from "vitest";
import { reportEngine, resetEngine } from "../lib/engine";
import { useApi } from "../lib/useApi";
import { LoadError } from "./Notice";

let end: { well: () => void; badly: () => void };
const fetcher = () =>
  new Promise<string>((resolve, reject) => {
    end = { well: () => resolve("data"), badly: () => reject(new Error("no answer")) };
  });

function Page() {
  const result = useApi(fetcher);
  return (
    <>
      <h1 tabIndex={-1}>Page</h1>
      <LoadError what="things" from={result} />
    </>
  );
}

beforeEach(() => {
  resetEngine();
  reportEngine(true);
});

it("shows that a retry runs, and says so when it fails again", async () => {
  const user = userEvent.setup({ pointerEventsCheck: 0 });
  render(<Page />);
  await act(async () => end.badly());
  const text = screen.getByText("Couldn't load things");
  expect(screen.getByRole("alert").contains(text)).toBe(true);

  const retry = screen.getByRole("button", { name: "Retry" });
  await user.click(retry);
  expect(screen.getByRole("button", { name: "Retrying…" })).toBe(retry);
  expect(screen.getByText("Couldn't load things")).toBe(text);
  const running = end;
  await user.click(retry);
  expect(end).toBe(running); // It does not start again.

  await act(async () => end.badly());
  expect(screen.getByRole("button", { name: "Retry" })).toBe(retry);
  expect(document.activeElement).toBe(retry);
  // New elements in the alert, so it is announced once more.
  expect(screen.getByText("Couldn't load things")).not.toBe(text);
});

it("gives the focus to the title when the retry works", async () => {
  render(<Page />);
  await act(async () => end.badly());
  await userEvent.setup().click(screen.getByRole("button", { name: "Retry" }));
  await act(async () => end.well());
  expect(screen.queryByRole("alert")).toBeNull();
  expect(document.activeElement).toBe(screen.getByRole("heading", { level: 1 }));
});

