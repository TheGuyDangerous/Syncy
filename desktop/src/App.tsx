import { listen } from "@tauri-apps/api/event";
import { useCallback, useEffect, useLayoutEffect, useRef, useState, type UIEvent } from "react";
import { api } from "./lib/api";
import { useEngine } from "./lib/engine";
import type { Navigate, View } from "./lib/navigation";
import { clearSelection, dropPageHabits } from "./lib/pageHabits";
import { scrollKeyTarget } from "./lib/scrollKeys";
import { initTheme, syncAppearance } from "./lib/theme";
import { useApi, useRefresh } from "./lib/useApi";
import { useWindow } from "./lib/useWindow";
import { Sidebar } from "./components/Sidebar";
import { TitleBar } from "./components/TitleBar";
import { ToastProvider } from "./components/Toast";
import Dashboard from "./screens/Dashboard";
import Devices from "./screens/Devices";
import Folders from "./screens/Folders";
import Conflicts from "./screens/Conflicts";
import Placeholder from "./screens/Placeholder";
import Settings from "./screens/Settings";
import Transfers from "./screens/Transfers";
import Versions from "./screens/Versions";

initTheme();

interface Place {
  view: View;
  section?: string;
  /** Counts every move, so that opening another section starts the screen again. */
  visit: number;
}

async function loadShell() {
  const [status, conflicts, requests] = await Promise.all([
    api.status(),
    api.conflicts(),
    // Only a number in the sidebar, so the rest does not depend on it.
    api.friendRequests().then((list) => list.length, () => 0),
  ]);
  return { deviceId: status.device_id, conflicts: conflicts.length, requests };
}

function screenFor({ view, section }: Place, onNavigate: Navigate) {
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
      return (
        <Placeholder
          title="History"
          icon="history"
          emptyTitle="History isn't available yet"
          emptyHint="Syncy doesn't keep a record of past syncs yet. Conflicts and Versions show what it kept."
        />
      );
    case "versions":
      return <Versions onNavigate={onNavigate} />;
    case "conflicts":
      return <Conflicts onNavigate={onNavigate} />;
    case "logs":
      return (
        <Placeholder
          title="Logs"
          icon="logs"
          emptyTitle="Logs aren't available yet"
          emptyHint="The sync engine's messages will show up here in a later version."
        />
      );
    case "settings":
      return <Settings onNavigate={onNavigate} initialSection={section} />;
  }
}

/** Keeps the counts and the engine state in the sidebar fresh. */
function useShell() {
  const engine = useEngine();
  const shell = useApi(loadShell, "shell");
  useRefresh(shell, !shell.data ? 1500 : engine === "offline" ? 5000 : 15000);
  return { engine, data: shell.data };
}

const dialogOpen = () => document.querySelector("dialog[open]") !== null;

export default function App() {
  const { platform } = useWindow();
  const { engine, data: shell } = useShell();
  const [place, setPlace] = useState<Place>({ view: "dashboard", visit: 0 });
  const panel = useRef<HTMLElement>(null);

  const navigate = useCallback<Navigate>((view, section) => {
    clearSelection();
    setPlace((p) =>
      p.view === view && (!section || p.section === section)
        ? p
        : { view, section, visit: p.visit + 1 },
    );
  }, []);

  // The window starts hidden. This shows it, now that there is something to see.
  useEffect(() => void syncAppearance(), []);

  useEffect(() => dropPageHabits(platform, import.meta.env.PROD), [platform]);

  // On macOS this is in the app menu, with its key; see lib.rs.
  useEffect(() => {
    const stop = listen("open-settings", () => {
      if (!dialogOpen()) navigate("settings");
    });
    return () => void stop.then((off) => off()).catch(() => {});
  }, [navigate]);

  useEffect(() => {
    function onKeyDown(e: KeyboardEvent) {
      if (e.defaultPrevented || dialogOpen()) return;
      if (platform !== "macos" && e.key === "," && e.ctrlKey) {
        e.preventDefault();
        navigate("settings");
        return;
      }
      // The panel scrolls and not the page, so without this the keys do nothing
      // until something inside the panel has the focus.
      const top = panel.current && scrollKeyTarget(e, panel.current);
      if (top == null) return;
      e.preventDefault();
      const calm =
        !e.repeat &&
        !e.key.startsWith("Arrow") &&
        !window.matchMedia("(prefers-reduced-motion: reduce)").matches;
      panel.current?.scrollTo({ top, behavior: calm ? "smooth" : "instant" });
    }
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [platform, navigate]);

  const lastVisit = useRef(place.visit);
  useLayoutEffect(() => {
    if (place.visit === lastVisit.current) return;
    lastVisit.current = place.visit;
    if (panel.current) panel.current.scrollTop = 0;
    // The button that led here is gone with the old screen, and the focus with it.
    const focused = document.activeElement;
    if (!focused || focused === document.body) {
      panel.current?.querySelector<HTMLElement>("h1")?.focus();
    }
  }, [place.visit]);

  function onScroll(e: UIEvent<HTMLElement>) {
    if (e.target !== panel.current) return;
    panel.current.toggleAttribute("data-scrolled", panel.current.scrollTop > 0);
  }

  return (
    <ToastProvider>
      <div className="app" data-tauri-drag-region>
        <Sidebar
          view={place.view}
          onNavigate={navigate}
          engine={engine}
          deviceId={shell?.deviceId}
          conflicts={shell?.conflicts ?? 0}
          requests={shell?.requests ?? 0}
        />
        <main className="panel" ref={panel} onScroll={onScroll}>
          <div key={place.visit}>
            {screenFor(place, navigate)}
          </div>
        </main>
        {/* Shown on top, but last for the Tab key: see .strip. */}
        <TitleBar />
      </div>
    </ToastProvider>
  );
}
