import { EmptyRow } from "../../components/empty/EmptyRow";
import { EmptyState } from "../../components/empty/EmptyState";
import { Section } from "../../components/Section";

export function NoFriends({
  small,
  leaving,
  onAdd,
}: {
  small: boolean;
  leaving: boolean;
  onAdd: (from: HTMLElement) => void;
}) {
  if (!small) {
    return (
      <EmptyState
        story="devices"
        leaving={leaving}
        title="No friends yet"
        hint="Send your invite code to someone, or add the code they sent you."
        action={
          <button
            type="button"
            className="btn btn--primary"
            onClick={(e) => onAdd(e.currentTarget)}
          >
            Add a friend
          </button>
        }
      />
    );
  }
  return (
    <Section title="Friends">
      <EmptyRow
        icon="devices"
        title="No friends yet"
        hint="Accept a request, share your code or add someone's."
      />
    </Section>
  );
}
