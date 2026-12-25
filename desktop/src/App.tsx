import { useCallback, useEffect, useLayoutEffect, useRef, useState, type UIEvent } from "react";
import { api } from "./lib/api";
import { useEngine } from "./lib/engine";
import type { Navigate, View } from "./lib/navigation";
import { initTheme, syncAppearance } from "./lib/theme";
import { useApi } from "./lib/useApi";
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
  const { data, busy, reload } = useApi(loadShell, "shell");
  const pause = !data ? 1500 : engine === "offline" ? 5000 : 15000;
  useEffect(() => {
    // A request that never gets an answer must not stop the refresh for good.
    const t = window.setTimeout(reload, busy ? 15000 : pause);
    return () => window.clearTimeout(t);
  }, [busy, pause, reload]);
  return { engine, data };
}

/** The webview's own menu offers Reload, Back and Print. That is a web page, not an app. */
function hidePageMenu(e: MouseEvent) {
  const onField = e.target instanceof Element && e.target.closest("input, textarea");
  if (!onField && !window.getSelection()?.toString()) e.preventDefault();
}

export default function App() {
  const { platform } = useWindow();
  const { engine, data: shell } = useShell();
  const [place, setPlace] = useState<Place>({ view: "dashboard", visit: 0 });
  const panel = useRef<HTMLElement>(null);

  const navigate = useCallback<Navigate>((view, section) => {
    setPlace((p) =>
      p.view === view && (!section || p.section === section)
        ? p
        : { view, section, visit: p.visit + 1 },
    );
  }, []);

  // The window starts hidden. This shows it, now that there is something to see.
  useEffect(() => void syncAppearance(), []);

  useEffect(() => {
    if (!import.meta.env.PROD) return;
    document.addEventListener("contextmenu", hidePageMenu);
    return () => document.removeEventListener("contextmenu", hidePageMenu);
  }, []);

  useEffect(() => {
    function onKeyDown(e: KeyboardEvent) {
      const mod = platform === "macos" ? e.metaKey : e.ctrlKey;
      if (e.key !== "," || !mod || document.querySelector("dialog[open]")) return;
      e.preventDefault();
      navigate("settings");
    }
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [platform, navigate]);

  useLayoutEffect(() => {
    if (panel.current) panel.current.scrollTop = 0;
  }, [place.visit]);

  function onScroll(e: UIEvent<HTMLElement>) {
    if (e.target !== panel.current) return;
    panel.current.toggleAttribute("data-scrolled", panel.current.scrollTop > 0);
  }

  return (
    <ToastProvider>
      <div className="app" data-tauri-drag-region>
        <TitleBar />
        <Sidebar
          view={place.view}
          onNavigate={navigate}
          engine={engine}
          deviceId={shell?.deviceId}
          conflicts={shell?.conflicts ?? 0}
          requests={shell?.requests ?? 0}
        />
        <main className="panel" ref={panel} onScroll={onScroll}>
          <div key={place.visit} className="screen">
            {screenFor(place, navigate)}
          </div>
        </main>
      </div>
    </ToastProvider>
  );
}
