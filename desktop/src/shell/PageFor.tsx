import type { Navigate } from "../lib/navigation";
import Conflicts from "../screens/Conflicts";
import Dashboard from "../screens/Dashboard";
import Devices from "../screens/Devices";
import Folders from "../screens/Folders";
import History from "../screens/History";
import Logs from "../screens/Logs";
import Settings from "../screens/Settings";
import Transfers from "../screens/Transfers";
import Versions from "../screens/Versions";
import type { Place } from "./usePlace";

export function PageFor({ place, onNavigate }: { place: Place; onNavigate: Navigate }) {
  const { view, section } = place;
  switch (view) {
    case "dashboard":
      return <Dashboard onNavigate={onNavigate} />;
    case "devices":
      return <Devices onNavigate={onNavigate} autoOpen={section === "add"} />;
    case "folders":
      return <Folders onNavigate={onNavigate} autoOpen={section === "add"} />;
    case "transfers":
      return <Transfers onNavigate={onNavigate} />;
    case "history":
      return <History />;
    case "versions":
      return <Versions onNavigate={onNavigate} />;
    case "conflicts":
      return <Conflicts onNavigate={onNavigate} />;
    case "logs":
      return <Logs onNavigate={onNavigate} />;
    case "settings":
      return <Settings onNavigate={onNavigate} section={section} />;
  }
}
