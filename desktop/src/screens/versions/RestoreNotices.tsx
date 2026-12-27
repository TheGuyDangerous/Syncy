import { Notice } from "../../components/Notice";
import type { Restore } from "./useRestore";

export function RestoreNotices({ restoring }: { restoring: Restore }) {
  const { running, restored, problem, restore } = restoring;
  const kept = restored?.kept;
  return (
    <>
      {problem ? <Notice {...problem} /> : null}
      {restored ? (
        <Notice
          tone="info"
          icon="check"
          title={restored.title}
          message={kept ? "The content before that was kept as a version." : undefined}
          action={
            kept ? (
              <button
                type="button"
                className="btn btn--sm"
                aria-disabled={running !== null || undefined}
                onClick={() => void restore(kept, "Brought back the content from before")}
              >
                Undo
              </button>
            ) : null
          }
        />
      ) : null}
      <p className="sr-only" role="status">
        {restored?.title}
      </p>
    </>
  );
}
