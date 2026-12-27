export function shortId(id: string): string {
  return id.length > 7 ? id.slice(0, 7) : id;
}

export function deviceName({ id, name }: { id: string; name?: string }): string {
  return name || shortId(id);
}

export function timeAgo(iso: string): string {
  const t = Date.parse(iso);
  if (Number.isNaN(t)) return "unknown";
  const s = Math.max(0, Math.floor((Date.now() - t) / 1000));
  if (s < 60) return "just now";
  const m = Math.floor(s / 60);
  if (m < 60) return `${m}m ago`;
  const h = Math.floor(m / 60);
  if (h < 24) return `${h}h ago`;
  const d = Math.floor(h / 24);
  if (d < 30) return `${d}d ago`;
  if (d < 365) return `${Math.floor(d / 30)}mo ago`;
  return `${Math.floor(d / 365)}y ago`;
}

export function isZeroTime(iso: string): boolean {
  const t = Date.parse(iso);
  return Number.isNaN(t) || t <= 0;
}

export function isRecent(iso: string, withinMs = 5 * 60 * 1000): boolean {
  const t = Date.parse(iso);
  return !Number.isNaN(t) && Date.now() - t < withinMs;
}

export function formatBytes(n: number): string {
  if (!Number.isFinite(n) || n < 0) return "Unknown size";
  if (n < 1024) return `${n} B`;
  const units = ["KB", "MB", "GB", "TB"];
  let v = n / 1024;
  let i = 0;
  while (v >= 1024 && i < units.length - 1) {
    v /= 1024;
    i += 1;
  }
  return `${v >= 100 ? Math.round(v) : v.toFixed(1)} ${units[i]}`;
}

export function formatDateTime(iso: string): string {
  const t = Date.parse(iso);
  if (Number.isNaN(t)) return "Unknown time";
  return new Intl.DateTimeFormat(undefined, { dateStyle: "medium", timeStyle: "short" }).format(t);
}

export function formatSyncTime(iso: string): string {
  const when = new Date(iso);
  if (when.toDateString() !== new Date().toDateString()) return `on ${formatDateTime(iso)}`;
  return `today at ${new Intl.DateTimeFormat(undefined, { timeStyle: "short" }).format(when)}`;
}

export function formatDay(iso: string, now = new Date()): string {
  const day = new Date(iso);
  const yesterday = new Date(now.getFullYear(), now.getMonth(), now.getDate() - 1);
  if (day.toDateString() === now.toDateString()) return "Today";
  if (day.toDateString() === yesterday.toDateString()) return "Yesterday";
  return new Intl.DateTimeFormat(undefined, { dateStyle: "long" }).format(day);
}

export function formatTime(iso: string, timeStyle: "short" | "medium" = "short"): string {
  return new Intl.DateTimeFormat(undefined, { timeStyle }).format(new Date(iso));
}

export function splitPath(path: string): { head: string; tail: string } {
  const end = path.replace(/[\\/]+$/, "").length;
  const at = Math.max(path.lastIndexOf("/", end - 1), path.lastIndexOf("\\", end - 1));
  return at > 0 ? { head: path.slice(0, at), tail: path.slice(at) } : { head: "", tail: path };
}

export interface ConflictName {
  file: string;
  when: string;
  device: string;
}

const CONFLICT = /^(.*)\.sync-conflict-(\d{8})-(\d{6})-([A-Z0-9]+)(\.[^.\/\\]+)?$/;

export function parseConflict(path: string): ConflictName | null {
  const m = CONFLICT.exec(path);
  if (!m) return null;
  const [, stem, day, time, device, ext = ""] = m;
  const when =
    `${day.slice(0, 4)}-${day.slice(4, 6)}-${day.slice(6)}` +
    `T${time.slice(0, 2)}:${time.slice(2, 4)}:${time.slice(4)}Z`;
  if (Number.isNaN(Date.parse(when))) return null;
  return { file: stem + ext, when, device };
}
