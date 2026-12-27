import { invoke } from "@tauri-apps/api/core";
import { getPlatform } from "../../lib/useWindow";

const LABELS = {
  macos: "Show in Finder",
  windows: "Show in File Explorer",
  linux: "Show in file manager",
};

export function showFolderLabel() {
  return LABELS[getPlatform()];
}

export async function showFolder(path: string): Promise<void> {
  await invoke("plugin:opener|reveal_item_in_dir", { paths: [path] });
}
