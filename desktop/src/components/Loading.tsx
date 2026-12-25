/** For the first load only. It stays hidden for a moment, so a fast answer shows nothing. */
export function Loading({ label = "Loading…" }: { label?: string }) {
  return (
    <div className="loading" role="status">
      <span className="loading-ring" aria-hidden="true" />
      {label}
    </div>
  );
}
