import { useState } from "react";
import { BusyLabel } from "../../components/BusyLabel";
import type { Problem } from "../../components/Notice";
import { useToast } from "../../components/Toast";
import { api, errorMessage } from "../../lib/api";
import { askStatus } from "../../lib/events";
import type { Failure } from "../../lib/syncSummary";
import { listNames } from "../../lib/syncWords";

export function ConfirmFolder({
  failure: { ids, folders },
  onProblem,
}: {
  failure: Failure;
  onProblem: (problem: Problem | null) => void;
}) {
  const [busy, setBusy] = useState(false);
  const toast = useToast();
  const names = listNames(folders);

  function confirm() {
    if (busy) return;
    setBusy(true);
    onProblem(null);
    Promise.all(ids.map((id) => api.confirmFolder(id)))
      .then(() => {
        toast(`Syncy goes on with ${names} in the next round`);
        void askStatus().catch(() => {});
      })
      .catch((e: unknown) => onProblem({ title: `Couldn't go on with ${names}`, message: errorMessage(e) }))
      .finally(() => setBusy(false));
  }

  return (
    <button
      type="button"
      className="btn btn--ghost btn--sm"
      aria-disabled={busy || undefined}
      onClick={confirm}
    >
      <BusyLabel busy={busy} idle="This is the right folder" working="Saving…" />
    </button>
  );
}
