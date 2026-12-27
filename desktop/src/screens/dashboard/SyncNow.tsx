import { useState } from "react";
import { BusyLabel } from "../../components/BusyLabel";
import type { Problem } from "../../components/Notice";
import { useToast } from "../../components/Toast";
import { api, errorMessage } from "../../lib/api";
import { askStatus } from "../../lib/events";
import { takeStatus } from "../../lib/feed";
import { summarize } from "../../lib/syncSummary";
import type { Snapshot } from "./snapshot";
import { syncAnswer } from "./syncAnswer";

export function SyncNow({
  snapshot: { folders, devices },
  onProblem,
}: {
  snapshot: Snapshot;
  onProblem: (problem: Problem | null) => void;
}) {
  const [busy, setBusy] = useState(false);
  const toast = useToast();
  if (folders.every((f) => f.paused) || !devices.some((d) => d.trusted)) return null;

  async function sync() {
    if (busy) return;
    setBusy(true);
    onProblem(null);
    try {
      const result = await api.syncNow();
      const feed = takeStatus(null, await askStatus());
      const { done, problem } = syncAnswer(result, summarize(feed, folders), devices);
      if (problem) onProblem(problem);
      if (done) toast(done);
    } catch (e) {
      onProblem({ title: "Couldn't sync now", message: errorMessage(e) });
    } finally {
      setBusy(false);
    }
  }

  return (
    <button type="button" className="btn btn--link" aria-disabled={busy || undefined} onClick={() => void sync()}>
      <BusyLabel busy={busy} idle="Sync now" working="Syncing now…" />
    </button>
  );
}
