import { List } from "../../components/List";
import { Section } from "../../components/Section";
import { FriendRow } from "./FriendRow";
import type { useFriends } from "./useFriends";

export function Friends({ list }: { list: ReturnType<typeof useFriends> }) {
  const { friends } = list;
  return (
    <Section title="Friends" note={friends.length}>
      <List label="Friends">
        {friends.map((d) => (
          <FriendRow
            key={d.id}
            device={d}
            asked={list.confirmId === d.id}
            removing={list.removing}
            onAsk={list.setConfirmId}
            onRemove={() => list.remove(d)}
          />
        ))}
      </List>
    </Section>
  );
}
