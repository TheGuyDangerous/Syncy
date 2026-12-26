import { stories, type StoryName } from "./stories";

export function Stage({ story }: { story: StoryName }) {
  const Story = stories[story];
  return (
    <>
      <div className="stage" aria-hidden="true">
        <span className="stage-ring" />
        <span className="stage-ring" />
        <span className="stage-ring" />
      </div>
      <svg className="art" viewBox="4 0 96 96" aria-hidden="true">
        <Story />
      </svg>
    </>
  );
}
