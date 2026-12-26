import { List } from "../../components/List";
import { Section } from "../../components/Section";
import { RequestRow } from "./RequestRow";
import type { useFriends } from "./useFriends";

export function Requests({ list }: { list: ReturnType<typeof useFriends> }) {
  const { requests } = list;
  return (
    <Section title="Incoming requests" note={`${requests.length} pending`}>
      <List label="Incoming requests">
        {requests.map((r) => (
          <RequestRow
            key={r.from_id}
            request={r}
            busy={list.answering[r.from_id]}
            onAnswer={(how) => list.answer(r, how)}
          />
        ))}
      </List>
    </Section>
  );
}
