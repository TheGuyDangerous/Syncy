import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useRef,
  useState,
  type ReactNode,
} from "react";
import { Icon } from "./Icon";

const SHOW_MS = 4000;
const LEAVE_MS = 160;

const ToastContext = createContext<(message: string) => void>(() => {});

/** Tells the user that something they did is finished. Never for errors. */
export function useToast(): (message: string) => void {
  return useContext(ToastContext);
}

export function ToastProvider({ children }: { children: ReactNode }) {
  const [toast, setToast] = useState<{ id: number; message: string } | null>(null);
  const [leaving, setLeaving] = useState(false);
  const [held, setHeld] = useState(false);
  const count = useRef(0);

  const show = useCallback((message: string) => {
    setToast({ id: ++count.current, message });
    setLeaving(false);
    setHeld(false);
  }, []);

  // One at a time, the newest wins. While the pointer is on it, it stays.
  useEffect(() => {
    if (!toast || held) return;
    const t = leaving
      ? window.setTimeout(() => setToast(null), LEAVE_MS)
      : window.setTimeout(() => setLeaving(true), SHOW_MS);
    return () => window.clearTimeout(t);
  }, [toast, leaving, held]);

  return (
    <ToastContext value={show}>
      {children}
      <div className="toast-area" role="status">
        {toast ? (
          <div
            key={toast.id}
            className="toast"
            data-leaving={leaving || undefined}
            onMouseEnter={() => {
              setHeld(true);
              setLeaving(false);
            }}
            onMouseLeave={() => setHeld(false)}
          >
            <Icon name="check" size={18} />
            <p>{toast.message}</p>
          </div>
        ) : null}
      </div>
    </ToastContext>
  );
}
