import { useEffect, useLayoutEffect, useRef, type UIEvent } from "react";
import { Sidebar } from "./components/Sidebar";
import { TitleBar } from "./components/TitleBar";
import { ToastProvider } from "./components/Toast";
import { followEngine } from "./lib/events";
import { dropPageHabits } from "./lib/pageHabits";
import { initTheme, syncAppearance } from "./lib/theme";
import { useWindow } from "./lib/useWindow";
import { PageFor } from "./shell/PageFor";
import { useAppKeys } from "./shell/useAppKeys";
import { usePlace } from "./shell/usePlace";
import { useShell } from "./shell/useShell";

initTheme();

export default function App() {
  const { platform } = useWindow();
  const shell = useShell();
  const { place, navigate } = usePlace();
  const panel = useRef<HTMLElement>(null);

  useEffect(() => void syncAppearance(), []);
  useEffect(followEngine, []);
  useEffect(() => dropPageHabits(platform, import.meta.env.PROD), [platform]);
  useAppKeys(platform, navigate, panel);

  const lastVisit = useRef(place.visit);
  useLayoutEffect(() => {
    if (place.visit === lastVisit.current) return;
    lastVisit.current = place.visit;
    if (panel.current) panel.current.scrollTop = 0;
    const focused = document.activeElement;
    if (!focused || focused === document.body) {
      panel.current?.querySelector<HTMLElement>("h1")?.focus();
    }
  }, [place.visit]);

  function onScroll(e: UIEvent<HTMLElement>) {
    if (e.target !== panel.current) return;
    const head = panel.current.querySelector<HTMLElement>(".head");
    panel.current.toggleAttribute("data-scrolled", !!head && head.offsetTop > 0);
  }

  return (
    <ToastProvider>
      <div className="app" data-tauri-drag-region>
        <Sidebar view={place.view} onNavigate={navigate} shell={shell} />
        <main className="panel" ref={panel} onScroll={onScroll}>
          <div className="page" key={place.visit}>
            <PageFor place={place} onNavigate={navigate} />
          </div>
        </main>
        <TitleBar />
      </div>
    </ToastProvider>
  );
}
