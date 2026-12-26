import { ConflictsStory } from "./ConflictsStory";
import { DevicesStory } from "./DevicesStory";
import { FoldersStory } from "./FoldersStory";
import { HistoryStory } from "./HistoryStory";
import { LogsStory } from "./LogsStory";
import { SharingStory } from "./SharingStory";
import { VersionsStory } from "./VersionsStory";

export const stories = {
  conflicts: ConflictsStory,
  devices: DevicesStory,
  folders: FoldersStory,
  history: HistoryStory,
  logs: LogsStory,
  sharing: SharingStory,
  versions: VersionsStory,
};

export type StoryName = keyof typeof stories;
