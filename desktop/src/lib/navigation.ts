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

export type Navigate = (view: View, section?: string) => void;

export interface NavigateProps {
  onNavigate?: Navigate;
}
