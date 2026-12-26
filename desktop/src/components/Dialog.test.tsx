import { useRef, useState } from "react";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, it } from "vitest";
import { Dialog } from "./Dialog";
import { Select } from "./Select";

function Example({ busy = false }: { busy?: boolean }) {
  const [open, setOpen] = useState(false);
  const [value, setValue] = useState("both");
  const opener = useRef<HTMLButtonElement>(null);
  return (
    <>
      <h1 tabIndex={-1}>Folders</h1>
      <button ref={opener} onClick={() => setOpen(true)}>
        Open
      </button>
      <Dialog
        open={open}
        title="Add folder"
        busy={busy}
        onClose={() => setOpen(false)}
        returnFocusRef={opener}
      >
        <input aria-label="Name" />
        <Select
          value={value}
          onChange={setValue}
          ariaLabel="Direction"
          options={[
            { value: "both", label: "Send & receive" },
            { value: "send", label: "Send only" },
          ]}
        />
        <button onClick={() => setOpen(false)}>Cancel</button>
      </Dialog>
    </>
  );
}

const open = async () => {
  const user = userEvent.setup();
  await user.click(screen.getByRole("button", { name: "Open" }));
  return user;
};

it("has a name, starts in the first field and gives the focus back", async () => {
  render(<Example />);
  const user = await open();
  expect(screen.getByRole("dialog", { name: "Add folder" })).toBeTruthy();
  expect(document.activeElement).toBe(screen.getByLabelText("Name"));
  await user.keyboard("{Escape}");
  expect(screen.queryByRole("dialog")).toBeNull();
  expect(document.activeElement).toBe(screen.getByRole("button", { name: "Open" }));
});

it("does not close while something runs", async () => {
  render(<Example busy />);
  const user = await open();
  await user.keyboard("{Escape}{Escape}");
  expect(screen.getByRole("dialog")).toBeTruthy();
});

it("lets Escape close an open list first", async () => {
  render(<Example />);
  const user = await open();
  const select = screen.getByRole("button", { name: "Direction Send & receive" });
  await user.click(select);
  await user.keyboard("{ArrowDown}{Escape}");
  expect(screen.queryByRole("listbox")).toBeNull();
  expect(screen.getByRole("dialog")).toBeTruthy();
  expect(document.activeElement).toBe(select);
});

it("reads the new value after a choice with the keyboard", async () => {
  render(<Example />);
  const user = await open();
  await user.click(screen.getByRole("button", { name: /^Direction/ }));
  await user.keyboard("{ArrowDown}{Enter}");
  expect(screen.getByRole("button", { name: "Direction Send only" })).toBe(document.activeElement);
});
