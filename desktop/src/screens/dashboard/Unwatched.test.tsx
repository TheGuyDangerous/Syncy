import { render, screen } from "@testing-library/react";
import { expect, it } from "vitest";
import type { Unwatched as Entry } from "../../lib/api";
import { folder, status } from "../../test/engineFeed";
import { Unwatched } from "./Unwatched";

const TOO_MANY = "more files and folders than the system can watch";
const show = (unwatched?: Entry[]) =>
  render(<Unwatched status={status([], { unwatched })} folders={[folder("p", { label: "Photos" })]} />);

it("names the folders that sync by comparison, and why", () => {
  show([{ folder_id: "p", reason: TOO_MANY }]);
  expect(screen.getByText(/Photos has too many files and folders to watch\. Syncy compares it every 30/)).toBeTruthy();
});

it("does not guess another reason", () => {
  show([{ folder_id: "p", reason: "not supported" }, { folder_id: "Music", reason: TOO_MANY }]);
  expect(screen.getByText(/^Syncy can't watch Photos and Music\. Syncy compares them/)).toBeTruthy();
});

it("says nothing when every folder is watched", () => {
  expect(show().container.textContent).toBe("");
});
