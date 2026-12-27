export type Answer = { kind: "text" | "error"; text: string } | { kind: "off" };

export type NumberedAnswer = Answer & { id: number };

export function Explanation({
  answer,
  onOpenSettings,
}: {
  answer: NumberedAnswer | null;
  onOpenSettings: () => void;
}) {
  const said = answer && answer.kind !== "error" ? answer : null;
  return (
    <>
      <div role="status">
        {said ? (
          <div key={said.id} className="conflicts-answer">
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
        <div key={answer.id} className="conflicts-answer" role="alert">
          <p className="conflicts-failed">Couldn't explain this conflict</p>
          <p className="conflicts-reason">{answer.text}</p>
        </div>
      ) : null}
    </>
  );
}
