import { Loading } from "../components/Loading";
import { LoadError } from "../components/Notice";
import { Screen } from "../components/Screen";
import { useEngine } from "../lib/engine";
import { useFeed } from "../lib/events";
import type { NavigateProps } from "../lib/navigation";
import { summarize } from "../lib/syncSummary";
import { syncWords } from "../lib/syncWords";
import { useApi, useRefresh } from "../lib/useApi";
import { headline } from "./dashboard/headline";
import { Overview } from "./dashboard/Overview";
import { loadSnapshot } from "./dashboard/snapshot";
import { SyncProblems } from "./dashboard/SyncProblems";

const REFRESH_MS = 15_000;

export default function Dashboard({ onNavigate }: NavigateProps) {
  const dashboard = useApi(loadSnapshot, "dashboard");
  const { data, error, loading } = dashboard;
  const engine = useEngine();
  const feed = useFeed();

  useRefresh(dashboard, REFRESH_MS);

  const answered = dashboard.answers > 0 && engine !== "offline";
  const current = answered && !error;
  const sync = summarize(answered ? feed : null, data?.folders ?? []);
  const all = data && headline(data, sync);
  const now = current || all?.urgent ? all : null;

  return (
    <Screen
      size="large"
      title={now?.title ?? "Dashboard"}
      lead={now?.lead}
      actions={
        now?.action ? (
          <button
            type="button"
            className="btn btn--primary"
            onClick={() => onNavigate?.(...now.action!.go)}
          >
            {now.action.label}
          </button>
        ) : undefined
      }
    >
      <LoadError what="the dashboard" from={dashboard} />
      {loading && !data ? <Loading /> : null}
      {data ? (
        <>
          <SyncProblems sync={sync} devices={data.devices} />
          <Overview
            snapshot={data}
            syncRow={all?.aboutSync ? null : syncWords(sync)}
            requestsNotice={data.requests.length > 0 && all?.action?.go[0] !== "devices"}
            onNavigate={onNavigate}
          />
        </>
      ) : null}
    </Screen>
  );
}
