import type { ReactNode } from "react";
import { formatDay } from "../lib/format";
import { byDay } from "../lib/pages";
import type { usePages } from "../lib/usePages";
import { BusyLabel } from "./BusyLabel";
import { List } from "./List";
import { Notice } from "./Notice";
import { Section } from "./Section";

export function DayList<T extends { id: number; time: string }>({
  pages: { items, more, older, busy, problem },
  children,
}: {
  pages: ReturnType<typeof usePages<T>>;
  children: (item: T) => ReactNode;
}) {
  return (
    <>
      {byDay(items ?? []).map(({ day, items }) => (
        <Section key={day} title={formatDay(items[0].time)}>
          <List>{items.map(children)}</List>
        </Section>
      ))}
      {problem ? <Notice title="Couldn't load older entries" message={problem} /> : null}
      {more ? (
        <button
          type="button"
          className="btn day-list-older"
          aria-disabled={busy || undefined}
          onClick={() => void older()}
        >
          <BusyLabel busy={busy} idle="Show older" working="Loading…" />
        </button>
      ) : null}
    </>
  );
}
