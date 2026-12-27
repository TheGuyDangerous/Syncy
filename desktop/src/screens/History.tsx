import { useState } from "react";
import { DayList } from "../components/DayList";
import { EmptyRow } from "../components/empty/EmptyRow";
import { EmptyState } from "../components/empty/EmptyState";
import { FilterBar } from "../components/FilterBar";
import { Loading } from "../components/Loading";
import { LoadError } from "../components/Notice";
import { Screen } from "../components/Screen";
import { api } from "../lib/api";
import { usePages } from "../lib/usePages";
import { HistoryRow } from "./history/HistoryRow";
import { historyText } from "./history/words";

const KINDS = [
  { value: "", label: "All" },
  { value: "received", label: "Received" },
  { value: "conflict", label: "Conflicts" },
  { value: "restored", label: "Restored" },
  { value: "error", label: "Errors" },
] as const;

type Kind = (typeof KINDS)[number]["value"];

export default function History() {
  const [kind, setKind] = useState<Kind>("");
  const pages = usePages("history", kind, api.history);
  const { items, first } = pages;
  const nothing = items?.length === 0;

  if (nothing && kind === "") {
    return (
      <Screen title="History">
        <LoadError what="the history" from={first} />
        <EmptyState
          story="history"
          title="Nothing synced yet"
          hint="Files from your other devices, conflicts and errors are listed here, up to 90 days back."
        />
      </Screen>
    );
  }
  return (
    <Screen title="History">
      <LoadError what="the history" from={first} />
      <FilterBar
        label="Show"
        value={kind}
        options={KINDS}
        onChange={setKind}
        text={historyText(items ?? [])}
      />
      {!items && !first.error ? <Loading /> : null}
      {nothing ? <EmptyRow icon="history" title="Nothing of this kind yet" /> : null}
      <DayList pages={pages}>{(entry) => <HistoryRow key={entry.id} entry={entry} />}</DayList>
    </Screen>
  );
}
