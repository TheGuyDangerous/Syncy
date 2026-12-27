export type Answer = { kind: "text" | "error"; text: string } | { kind: "off" };

export type NumberedAnswer = Answer & { id: number };

export function Explanation({
  answer,
  failed,
  onOpenSettings,
}: {
  answer: NumberedAnswer | null;
  failed: string;
  onOpenSettings: () => void;
}) {
  const said = answer && answer.kind !== "error" ? answer : null;
  return (
    <>
      <div role="status">
        {said ? (
          <div key={said.id} className="answer">
            {said.kind === "text" ? (
              said.text
            ) : (
              <>
                Turn on the AI assistant to use this.{" "}
                <button type="button" className="btn btn--link" onClick={onOpenSettings}>
                  Open Settings
                </button>
              </>
            )}
          </div>
        ) : null}
      </div>
      {answer?.kind === "error" ? (
        <div key={answer.id} className="answer" role="alert">
          <p className="answer-failed">{failed}</p>
          <p className="answer-reason">{answer.text}</p>
        </div>
      ) : null}
    </>
  );
}
