import { useEffect, useState } from "react";
import { isInvited } from "../../components/Device";
import type { Problem } from "../../components/Notice";
import { useToast } from "../../components/Toast";
import { api, errorMessage, type Device, type FriendRequest } from "../../lib/api";
import { deviceName } from "../../lib/format";
import { refreshApi, useApi, useRefresh } from "../../lib/useApi";
import type { Answer } from "./RequestRow";

const REFRESH_MS = 10_000;
const NOTHING: { requests: string[]; friends: string[] } = { requests: [], friends: [] };

async function loadFriends() {
  const [invite, devices, requests] = await Promise.all([
    api.invite(),
    api.devices(),
    api.friendRequests(),
  ]);
  return { invite: invite.code, devices, requests };
}

export function useFriends(setProblem: (problem: Problem | null) => void) {
  const loaded = useApi(loadFriends, "devices");
  const { data, reload } = loaded;
  const toast = useToast();
  const [confirmId, setConfirmId] = useState<string | null>(null);
  const [removing, setRemoving] = useState(false);
  const [answering, setAnswering] = useState<Record<string, Answer>>({});
  const [gone, setGone] = useState(NOTHING);

  useRefresh(loaded, REFRESH_MS);
  useEffect(() => setGone(NOTHING), [data]);

  function answer({ from_id: id, name }: FriendRequest, how: Answer) {
    if (answering[id]) return;
    setAnswering((a) => ({ ...a, [id]: how }));
    setProblem(null);
    (how === "accept" ? api.acceptFriendRequest(id) : api.rejectFriendRequest(id))
      .then(() => {
        setGone((g) => ({ ...g, requests: [...g.requests, id] }));
        if (how === "accept") toast(`You're now friends with ${deviceName({ id, name })}`);
        reload();
        refreshApi("shell");
      })
      .catch((e: unknown) => {
        setProblem({ title: `Couldn't ${how} the request`, message: errorMessage(e) });
      })
      .finally(() => {
        setAnswering(({ [id]: _, ...rest }) => rest);
      });
  }

  function remove(device: Device) {
    const failed = isInvited(device) ? "cancel the request to" : "unfriend";
    setRemoving(true);
    setProblem(null);
    api
      .unpairDevice(device.id)
      .then(() => {
        setGone((g) => ({ ...g, friends: [...g.friends, device.id] }));
        reload();
      })
      .catch((e: unknown) => {
        setProblem({
          title: `Couldn't ${failed} ${deviceName(device)}`,
          message: errorMessage(e),
        });
      })
      .finally(() => {
        setRemoving(false);
        setConfirmId(null);
      });
  }

  return {
    loaded,
    requests: data?.requests.filter((r) => !gone.requests.includes(r.from_id)) ?? [],
    friends: data?.devices.filter((d) => !gone.friends.includes(d.id)) ?? [],
    answering,
    answer,
    confirmId,
    setConfirmId,
    removing,
    remove,
  };
}
