import type { ReactNode } from "react";
import { Stage } from "./Stage";
import type { StoryName } from "./stories";

export function EmptyState({
  story,
  title,
  hint,
  action,
  still = false,
  leaving = false,
}: {
  story: StoryName;
  title: string;
  hint: ReactNode;
  action?: ReactNode;
  still?: boolean;
  leaving?: boolean;
}) {
  return (
    <div className="empty" data-still={still || undefined} data-leaving={leaving || undefined}>
      <div className="empty-art">
        <Stage story={story} />
      </div>
      <p className="empty-title">{title}</p>
      <p className="empty-hint">{hint}</p>
      <div className="empty-action">{action}</div>
    </div>
  );
}
