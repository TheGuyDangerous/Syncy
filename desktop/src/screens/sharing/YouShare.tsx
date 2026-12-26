import { Badge } from "../../components/Badge";
import { EmptyRow } from "../../components/empty/EmptyRow";
import { List, Row } from "../../components/List";
import { PathText } from "../../components/PathText";
import { Section } from "../../components/Section";
import type { Folder } from "../../lib/api";

export function YouShare({ folders, onAdd }: { folders: Folder[]; onAdd: () => void }) {
  if (folders.length === 0) {
    return (
      <Section title="You share">
        <EmptyRow
          icon="folder"
          title="You aren't sharing anything yet"
          hint="Add a folder and your friends can pick it up here."
          action={
            <button type="button" className="btn btn--sm" onClick={onAdd}>
              Go to Folders
            </button>
          }
        />
      </Section>
    );
  }
  return (
    <Section title="You share" note={folders.length}>
      <List>
        {folders.map((f) => (
          <Row
            key={f.id}
            icon="folder"
            title={f.label || f.id}
            badges={f.paused ? <Badge>Paused</Badge> : null}
            detail={<PathText path={f.path} />}
            meta="Visible to friends"
          />
        ))}
      </List>
    </Section>
  );
}
