import { useEffect, useRef, useState } from "react";
import { useToast } from "../../components/Toast";
import { api, type Device } from "../../lib/api";
import { friendlyError, resultText } from "./addFriendText";

export interface AddFriendProps {
  devices: Device[];
  onAdded: () => void;
  onFailedLater: (message: string) => void;
}

export function useAddFriend({ devices, onAdded, onFailedLater }: AddFriendProps) {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [result, setResult] = useState<string | null>(null);
  const closed = useRef(false);
  const toast = useToast();

  useEffect(() => {
    closed.current = false;
    return () => void (closed.current = true);
  }, []);

  async function send(code: string) {
    const friends = new Set(devices.filter((d) => d.trusted).map((d) => d.id));
    setBusy(true);
    setError(null);
    try {
      const added = await api.addFriend(code);
      const tell = closed.current ? toast : setResult;
      tell(resultText(added, friends.has(added.device.id)));
      onAdded();
    } catch (err) {
      const tell = closed.current ? onFailedLater : setError;
      tell(friendlyError(err));
    }
    setBusy(false);
  }

  return { busy, error, setError, result, setResult, send };
}
