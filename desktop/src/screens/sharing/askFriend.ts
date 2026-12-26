import { api, ApiError, type SharedFolder } from "../../lib/api";

export interface Answer {
  reachable: boolean;
  folders: SharedFolder[];
}

export async function askFriend(id: string): Promise<Answer> {
  try {
    return { reachable: true, folders: await api.friendFolders(id) };
  } catch (e) {
    if (e instanceof ApiError && e.status === 502) return { reachable: false, folders: [] };
    throw e;
  }
}
