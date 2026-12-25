export type View =
  | "dashboard"
  | "folders"
  | "devices"
  | "transfers"
  | "conflicts"
  | "versions"
  | "history"
  | "logs"
  | "settings";

/**
 * Opens a screen. `section` picks a place in it: a section id for Settings, or
 * "add" for Folders and Devices to start their main action at once.
 */
export type Navigate = (view: View, section?: string) => void;

export interface NavigateProps {
  onNavigate?: Navigate;
}
