import { render, screen } from "@testing-library/react";
import { expect, it } from "vitest";
import { EmptyState } from "./EmptyState";
import { SettledArt } from "./SettledArt";

const parts = () => [...document.querySelector(".empty")!.children].map((e) => e.className);

it("keeps the place of the button when there is none, so that no page jumps", () => {
  const { unmount } = render(<EmptyState icon="history" title="Nothing" hint="Yet." />);
  const without = parts();
  unmount();
  render(<EmptyState icon="folder" title="Nothing" hint="Yet." action={<button>Add</button>} />);
  expect(parts()).toEqual(without);
  expect(screen.getByRole("button", { name: "Add" })).toBeTruthy();
});

it("says nothing about its picture to a screen reader", () => {
  render(<EmptyState art={<SettledArt />} title="No conflicts" hint="All is well." />);
  expect(document.querySelectorAll("svg:not([aria-hidden])")).toHaveLength(0);
  expect(screen.queryByRole("img")).toBeNull();
});
