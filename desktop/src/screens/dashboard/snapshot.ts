import { askStatus } from "../../lib/events";
import { api, type Conflict, type Device, type Folder, type FriendRequest, type Status } from "../../lib/api";

export interface Snapshot {
  status: Status;
  folders: Folder[];
  devices: Device[];
  conflicts: Conflict[];
  requests: FriendRequest[];
}

export async function loadSnapshot(): Promise<Snapshot> {
  const [status, folders, devices, conflicts, requests] = await Promise.all([
    askStatus(),
    api.folders(),
    api.devices(),
    api.conflicts(),
    api.friendRequests(),
  ]);
  return { status, folders, devices, conflicts, requests };
}
