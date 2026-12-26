import { useState } from "react";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, it, vi } from "vitest";
import { List, Row, RowConfirm } from "./List";
import { PathText } from "./PathText";

function Folders() {
  const [names, setNames] = useState(["Documents", "Music"]);
  const [asking, setAsking] = useState<string | null>(null);
  return (
    <>
      <h1 tabIndex={-1}>Folders</h1>
      <List>
        {names.map((name) => (
          <Row
            key={name}
            icon="folder"
            title={name}
            actions={
              <button
                className="icon-btn"
                aria-label={`Remove ${name}`}
                aria-expanded={asking === name}
                onClick={() => setAsking(name)}
              />
            }
            below={
              asking === name ? (
                <RowConfirm
                  question="Stop syncing?"
                  confirmLabel="Remove"
                  busyLabel="Removing…"
                  busy={false}
                  onCancel={() => setAsking(null)}
                  onConfirm={() => {
                    setAsking(null);
                    setNames((all) => all.filter((n) => n !== name));
                  }}
                />
              ) : undefined
            }
          />
        ))}
      </List>
    </>
  );
}

const button = (name: string) => screen.getByRole("button", { name });

it("asks first, with the focus on Cancel, and gives it back", async () => {
  render(<Folders />);
  const user = userEvent.setup();
  await user.click(button("Remove Documents"));
  expect(document.activeElement).toBe(button("Cancel"));
  await user.keyboard("{Enter}");
  expect(document.activeElement).toBe(button("Remove Documents"));
  await user.click(button("Remove Documents"));
  await user.keyboard("{Escape}");
  expect(screen.queryByText("Stop syncing?")).toBeNull();
  expect(document.activeElement).toBe(button("Remove Documents"));
});

it("moves the focus to the next row, then to the page title", async () => {
  render(<Folders />);
  const user = userEvent.setup();
  await user.click(button("Remove Documents"));
  await user.click(button("Remove"));
  expect(document.activeElement).toBe(button("Remove Music"));
  await user.click(button("Remove Music"));
  await user.click(button("Remove"));
  expect(document.activeElement).toBe(screen.getByRole("heading", { name: "Folders" }));
});

it("cannot be confirmed or cancelled twice while it runs", async () => {
  const onConfirm = vi.fn();
  const onCancel = vi.fn();
  render(
    <RowConfirm
      question="Stop syncing?"
      confirmLabel="Remove"
      busyLabel="Removing…"
      busy
      onConfirm={onConfirm}
      onCancel={onCancel}
    />,
  );
  const user = userEvent.setup({ pointerEventsCheck: 0 });
  const confirm = button("Removing…");
  confirm.focus();
  await user.click(confirm);
  await user.keyboard("{Escape}");
  expect(onConfirm).not.toHaveBeenCalled();
  expect(onCancel).not.toHaveBeenCalled();
});

it("shows a path in two parts and isolates every name", () => {
  const path = "/Users/mira/مستندات/Notes";
  const { container } = render(<PathText path={path} />);
  const el = container.querySelector(".path");
  expect(el?.textContent).toBe(path);
  expect(el?.getAttribute("title")).toBe(path);
  expect(el?.lastElementChild?.textContent).toBe("/Notes");
  expect([...container.querySelectorAll("bdi")].map((b) => b.textContent)).toEqual([
    "Users",
    "mira",
    "مستندات",
    "Notes",
  ]);
});
