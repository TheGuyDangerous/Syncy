import { act, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { ToastProvider, useToast } from "./Toast";

let show: (message: string) => void;
function Child() {
  show = useToast();
  return null;
}
const wait = (ms: number) => act(() => void vi.advanceTimersByTime(ms));

beforeEach(() => {
  vi.useFakeTimers();
  render(
    <ToastProvider>
      <Child />
    </ToastProvider>,
  );
});
afterEach(() => vi.useRealTimers());

it("goes into a live region that is always there, and leaves after 4 seconds", () => {
  const region = screen.getByRole("status");
  act(() => show("Added Documents"));
  expect(region.textContent).toBe("Added Documents");
  wait(3900);
  expect(region.textContent).toBe("Added Documents");
  wait(100);
  wait(160);
  expect(region.textContent).toBe("");
});

it("shows only the newest, and stays while the pointer is on it", () => {
  act(() => show("Added Documents"));
  act(() => show("Added Music"));
  const region = screen.getByRole("status");
  expect(region.textContent).toBe("Added Music");
  fireEvent.mouseEnter(screen.getByText("Added Music").parentElement!);
  wait(20_000);
  expect(region.textContent).toBe("Added Music");
  fireEvent.mouseLeave(screen.getByText("Added Music").parentElement!);
  wait(4000);
  wait(160);
  expect(region.textContent).toBe("");
});
