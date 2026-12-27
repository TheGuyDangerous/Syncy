import { useState } from "react";
import { DayList } from "../components/DayList";
import { EmptyRow } from "../components/empty/EmptyRow";
import { EmptyState } from "../components/empty/EmptyState";
import { Explanation } from "../components/Explanation";
import { FilterBar } from "../components/FilterBar";
import { Loading } from "../components/Loading";
import { LoadError } from "../components/Notice";
import { Screen } from "../components/Screen";
import { api } from "../lib/api";
import type { NavigateProps } from "../lib/navigation";
import { useAnswer } from "../lib/useAnswer";
import { useApi } from "../lib/useApi";
import { usePages } from "../lib/usePages";
import { ExplainButton } from "./log/ExplainButton";
import { LogRow } from "./log/LogRow";
import { logText } from "./log/words";

const LEVELS = [
  { value: "", label: "All" },
  { value: "warn", label: "Problems" },
] as const;

type Level = (typeof LEVELS)[number]["value"];

export default function Logs({ onNavigate }: NavigateProps) {
  const [level, setLevel] = useState<Level>("");
  const pages = usePages("logs", level, api.logs);
  const { items, first } = pages;
  const text = logText(items ?? []);
  const assistant = useApi(api.aiConfig, "ai").data;
  const { busy, answer, ask } = useAnswer(() => api.analyzeLogs(text));
  const nothing = items?.length === 0;

  return (
    <Screen title="Logs">
      <LoadError what="the logs" from={first} />
      {nothing && level === "" ? (
        <EmptyState
          story="logs"
          title="No messages yet"
          hint="What the sync engine does, and why something failed, shows up here."
        />
      ) : (
        <FilterBar label="Show" value={level} options={LEVELS} onChange={setLevel} text={text}>
          {assistant?.enabled ? <ExplainButton busy={busy} onAsk={() => void ask()} /> : null}
        </FilterBar>
      )}
      {answer ? (
        <Explanation
          answer={answer}
          failed="Couldn't explain the logs"
          onOpenSettings={() => onNavigate?.("settings", "integrations")}
        />
      ) : null}
      {!items && !first.error ? <Loading /> : null}
      {nothing && level !== "" ? <EmptyRow icon="check" title="No problems" /> : null}
      <DayList pages={pages}>{(line) => <LogRow key={line.id} line={line} />}</DayList>
    </Screen>
  );
}
