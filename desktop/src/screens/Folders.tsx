import { EmptyState } from "../components/empty/EmptyState";
import { useLeaving } from "../components/empty/useLeaving";
import { Loading } from "../components/Loading";
import { Problems, useProblem } from "../components/Problems";
import { Screen } from "../components/Screen";
import { useToast } from "../components/Toast";
import { api } from "../lib/api";
import type { NavigateProps } from "../lib/navigation";
import { useApi } from "../lib/useApi";
import { AddByPathDialog } from "./folders/AddByPathDialog";
import { AddFolderDialog } from "./folders/AddFolderDialog";
import { FolderList } from "./folders/FolderList";
import { HeadActions } from "./folders/HeadActions";
import { useAddFlow } from "./folders/useAddFlow";
import { useFolderEdit } from "./folders/useFolderEdit";
import { useFolderList } from "./folders/useFolderList";

export default function Folders({ autoOpen = false }: NavigateProps & { autoOpen?: boolean }) {
  const loaded = useApi(api.folders, "folders");
  const problem = useProblem();
  const add = useAddFlow(autoOpen, problem.setProblem);
  const edit = useFolderEdit(loaded, problem.setProblem);
  const dialogOpen = add.picked !== null || add.byPath || edit.editing !== null;
  const list = useFolderList(loaded, dialogOpen, problem.setProblem);
  const folders = list.folders?.map(edit.latest);
  const toast = useToast();

  function added(name: string) {
    add.opener.current = add.addButton.current;
    add.close();
    toast(`Added ${name}`);
    loaded.reload();
  }

  const { empty, leaving } = useLeaving(folders?.length === 0);
  const dialog = {
    folders: loaded.data,
    onClose: add.close,
    onAdded: added,
    returnFocusRef: add.opener,
  };

  return (
    <Screen
      title="Folders"
      actions={
        <HeadActions
          quiet={empty}
          addButton={add.addButton}
          onAdd={(from) => void add.choose(from)}
          onTypePath={add.typePath}
        />
      }
    >
      <Problems what="your folders" from={loaded} state={problem} />

      {loaded.loading && !folders && !loaded.error ? <Loading /> : null}

      {empty ? (
        <EmptyState
          story="folders"
          leaving={leaving}
          title="No folders yet"
          hint="Choose a folder on this device. Syncy keeps it in step with the devices you connect."
          action={
            <button
              type="button"
              className="btn btn--primary"
              onClick={(e) => void add.choose(e.currentTarget)}
            >
              Choose a folder…
            </button>
          }
        />
      ) : folders ? (
        <FolderList folders={folders} list={list} edit={edit} />
      ) : null}

      {add.picked !== null ? <AddFolderDialog firstPath={add.picked} {...dialog} /> : null}
      {add.byPath ? <AddByPathDialog {...dialog} /> : null}
    </Screen>
  );
}
