import { act, render, renderHook, screen } from "@testing-library/react";
import { expect, it, vi } from "vitest";
import { EmptyState } from "./EmptyState";
import { stories, type StoryName } from "./stories";
import { LEAVE_MS, useLeaving } from "./useLeaving";

const names = Object.keys(stories) as StoryName[];
const parts = () => [...document.querySelector(".empty")!.children].map((e) => e.className);

it("keeps the place of the button when there is none, so that no page jumps", () => {
  const { unmount } = render(<EmptyState story="history" title="Nothing" hint="Yet." />);
  const without = parts();
  unmount();
  render(<EmptyState story="folders" title="Nothing" hint="Yet." action={<button>Add</button>} />);
  expect(parts()).toEqual(without);
  expect(screen.getByRole("button", { name: "Add" })).toBeTruthy();
});

it.each(names)("says nothing about the %s picture to a screen reader", (story) => {
  render(<EmptyState story={story} title="Nothing" hint="Yet." />);
  expect(document.querySelectorAll("svg")).toHaveLength(1);
  expect(document.querySelectorAll("svg:not([aria-hidden]), .stage:not([aria-hidden])")).toHaveLength(0);
  expect(screen.queryByRole("img")).toBeNull();
});

it("shows a green check only when there are no conflicts", () => {
  const checked = names.filter((story) => {
    const { container, unmount } = render(<EmptyState story={story} title="Nothing" hint="Yet." />);
    const found = container.querySelector(".conflicts-check") !== null;
    unmount();
    return found;
  });
  expect(checked).toEqual(["conflicts"]);
});

it("stays for a moment when the first item comes, and not when it never was there", () => {
  vi.useFakeTimers();
  const { result, rerender } = renderHook(({ empty }) => useLeaving(empty), {
    initialProps: { empty: false },
  });
  expect(result.current).toEqual({ empty: false, leaving: false });
  rerender({ empty: true });
  expect(result.current).toEqual({ empty: true, leaving: false });
  rerender({ empty: false });
  expect(result.current).toEqual({ empty: true, leaving: true });
  act(() => vi.advanceTimersByTime(LEAVE_MS));
  expect(result.current).toEqual({ empty: false, leaving: false });
  vi.useRealTimers();
});
