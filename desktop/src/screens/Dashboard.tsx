import { Loading } from "../components/Loading";
import { LoadError } from "../components/Notice";
import { Screen } from "../components/Screen";
import { useEngine } from "../lib/engine";
import type { NavigateProps } from "../lib/navigation";
import { useApi, useRefresh } from "../lib/useApi";
import { headline } from "./dashboard/headline";
import { Overview } from "./dashboard/Overview";
import { loadSnapshot } from "./dashboard/snapshot";

const REFRESH_MS = 15_000;

export default function Dashboard({ onNavigate }: NavigateProps) {
  const dashboard = useApi(loadSnapshot, "dashboard");
  const { data, error, loading } = dashboard;
  const engine = useEngine();

  useRefresh(dashboard, REFRESH_MS);

  const current = dashboard.answers > 0 && !error && engine !== "offline";
  const all = data && headline(data);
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
      {data ? <Overview snapshot={data} onNavigate={onNavigate} /> : null}
    </Screen>
  );
}
