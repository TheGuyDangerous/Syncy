import { useState } from "react";
import { Notice, type Problem } from "../../components/Notice";
import type { Device } from "../../lib/api";
import { deviceName } from "../../lib/format";
import { isFolderFault, isReplaced, portReason, syncReason } from "../../lib/syncReason";
import type { Failure, SyncSummary } from "../../lib/syncSummary";
import { listNames } from "../../lib/syncWords";
import { ConfirmFolder } from "./ConfirmFolder";

function message({ error, devices }: Failure, known: Device[]): string {
  if (isFolderFault(error) || devices.length === 0) return syncReason(error);
  const from = devices.map((id) => deviceName(known.find((d) => d.id === id) ?? { id }));
  return `With ${listNames(from)}: ${syncReason(error)}`;
}

export function SyncProblems({ sync, devices }: { sync: SyncSummary; devices: Device[] }) {
  const [problem, setProblem] = useState<Problem | null>(null);
  return (
    <>
      {problem ? <Notice {...problem} /> : null}
      {sync.portError ? (
        <Notice
          title="Syncy couldn't open its network port"
          message={<span title={sync.portError}>{portReason(sync.portError)}</span>}
        />
      ) : null}
      {sync.failures.map((failure) => (
        <Notice
          key={failure.error}
          title={`Couldn't sync ${listNames(failure.folders)}`}
          message={<span title={failure.error}>{message(failure, devices)}</span>}
          action={
            isReplaced(failure.error) ? (
              <ConfirmFolder failure={failure} onProblem={setProblem} />
            ) : null
          }
        />
      ))}
    </>
  );
}
