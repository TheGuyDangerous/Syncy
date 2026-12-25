import { getCurrentWindow } from "@tauri-apps/api/window";
import { useWindow } from "../lib/useWindow";
import { BrandMark } from "./BrandMark";

/**
 * Minimize, maximize or restore, and close. Windows and Linux only: macOS keeps
 * its own buttons. `inDialog` leaves them out of the tab order of the dialog.
 */
export function CaptionButtons({ inDialog = false }: { inDialog?: boolean }) {
  const { platform, maximized } = useWindow();
  if (platform === "macos") return null;
  const tabIndex = inDialog ? -1 : undefined;
  const resizeLabel = maximized ? "Restore" : "Maximize";
  return (
    <div className="caption">
      <button
        type="button"
        className="caption-btn"
        tabIndex={tabIndex}
        aria-label="Minimize"
        title="Minimize"
        onClick={() => void getCurrentWindow().minimize()}
      >
        <svg width="10" height="10" viewBox="0 0 10 10" aria-hidden="true">
          <path d="M0 5.5h10" />
        </svg>
      </button>
      <button
        type="button"
        className="caption-btn"
        tabIndex={tabIndex}
        aria-label={resizeLabel}
        title={resizeLabel}
        onClick={() => void getCurrentWindow().toggleMaximize()}
      >
        <svg width="10" height="10" viewBox="0 0 10 10" aria-hidden="true">
          {maximized ? (
            <>
              <rect x="0.5" y="2.5" width="7" height="7" rx="1" />
              <path d="M2.5 2.5v-1a1 1 0 0 1 1-1h5a1 1 0 0 1 1 1v5a1 1 0 0 1-1 1h-1" />
            </>
          ) : (
            <rect x="0.5" y="0.5" width="9" height="9" rx="1" />
          )}
        </svg>
      </button>
      <button
        type="button"
        className="caption-btn caption-btn--close"
        tabIndex={tabIndex}
        aria-label="Close"
        title="Close"
        onClick={() => void getCurrentWindow().close()}
      >
        <svg width="10" height="10" viewBox="0 0 10 10" aria-hidden="true">
          <path d="m0.5 0.5 9 9M9.5 0.5l-9 9" />
        </svg>
      </button>
    </div>
  );
}

/**
 * The strip at the top of the window on Windows and Linux, where the app draws
 * its own title bar. On macOS the system draws it and this renders nothing.
 */
export function TitleBar() {
  const { platform } = useWindow();
  if (platform === "macos") return null;
  return (
    <header className="strip" data-tauri-drag-region="deep">
      <BrandMark size={16} />
      <span className="strip-name">Syncy</span>
      <CaptionButtons />
    </header>
  );
}

/**
 * Everything outside an open dialog is inert, the title bar too. A dialog puts
 * this on top of it, so that the window can still be moved, minimized and closed.
 */
export function DialogTitleBar() {
  const { platform } = useWindow();
  if (platform === "macos") {
    return <div className="dialog-drag" data-tauri-drag-region="deep" />;
  }
  return (
    <div className="strip strip--dialog" data-tauri-drag-region="deep">
      <CaptionButtons inDialog />
    </div>
  );
}
