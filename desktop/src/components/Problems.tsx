import { useEffect, useRef, useState } from "react";
import type { ApiResult } from "../lib/useApi";
import { LoadError, Notice, type Problem } from "./Notice";

export function useProblem() {
  const [problem, setProblem] = useState<Problem | null>(null);
  const notices = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (problem) notices.current?.scrollIntoView({ block: "nearest" });
  }, [problem]);

  return { problem, setProblem, notices };
}

export function Problems({
  what,
  from,
  state: { problem, notices },
}: {
  what: string;
  from: ApiResult<unknown>;
  state: ReturnType<typeof useProblem>;
}) {
  const shown = problem && problem.message !== from.error ? problem : null;
  if (!from.error && !shown) return null;
  return (
    <div className="notices" ref={notices}>
      <LoadError what={what} from={from} />
      {shown ? <Notice {...shown} /> : null}
    </div>
  );
}
