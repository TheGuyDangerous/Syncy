import { useEffect, useRef, useState } from "react";
import { useLeaving } from "../components/empty/useLeaving";
import { Icon } from "../components/Icon";
import { Loading } from "../components/Loading";
import { Problems, useProblem } from "../components/Problems";
import { Screen } from "../components/Screen";
import type { NavigateProps } from "../lib/navigation";
import { AddFriendDialog } from "./devices/AddFriendDialog";
import { Friends } from "./devices/Friends";
import { InviteCode } from "./devices/InviteCode";
import { NoFriends } from "./devices/NoFriends";
import { Requests } from "./devices/Requests";
import { useFriends } from "./devices/useFriends";

const COPY_FAILED = {
  title: "Couldn't copy your invite code",
  message: "The code is selected now, so you can copy it with the keyboard.",
};

export default function Devices({ autoOpen = false }: NavigateProps & { autoOpen?: boolean }) {
  const problem = useProblem();
  const list = useFriends(problem.setProblem);
  const { loaded, requests, friends } = list;
  const { data } = loaded;
  const [adding, setAdding] = useState(autoOpen);
  const addButton = useRef<HTMLButtonElement>(null);
  const opener = useRef<HTMLElement>(null);

  useEffect(() => {
    opener.current ??= addButton.current;
  }, []);

  function openAdd(from: HTMLElement) {
    opener.current = from;
    setAdding(true);
  }

  function friendAdded() {
    opener.current = addButton.current;
    loaded.reload();
  }

  const { empty, leaving } = useLeaving(
    data !== null && friends.length === 0 && requests.length === 0,
  );
  return (
    <Screen
      title="Devices"
      actions={
        <button
          type="button"
          ref={addButton}
          className={empty ? "btn" : "btn btn--primary"}
          onClick={(e) => openAdd(e.currentTarget)}
        >
          <Icon name="plus" />
          Add a friend
        </button>
      }
    >
      <Problems what="your devices" from={loaded} state={problem} />

      {loaded.loading && !data && !loaded.error ? <Loading /> : null}

      {requests.length > 0 && !empty ? <Requests list={list} /> : null}

      {data ? (
        <InviteCode
          code={data.invite}
          onCopied={(copied) =>
            problem.setProblem((old) => (copied ? (old === COPY_FAILED ? null : old) : COPY_FAILED))
          }
        />
      ) : null}

      {data && (empty || friends.length === 0) ? (
        <NoFriends small={!empty} leaving={leaving} onAdd={openAdd} />
      ) : null}
      {friends.length > 0 && !empty ? <Friends list={list} /> : null}

      {adding ? (
        <AddFriendDialog
          devices={data?.devices ?? []}
          onAdded={friendAdded}
          onFailedLater={(message) =>
            problem.setProblem({ title: "Couldn't add your friend", message })
          }
          onClose={() => setAdding(false)}
          returnFocusRef={opener}
        />
      ) : null}
    </Screen>
  );
}
