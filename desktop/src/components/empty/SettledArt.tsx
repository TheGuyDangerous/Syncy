const RINGS = [184, 252, 328];

function Sheet({ side }: { side: "left" | "right" }) {
  return (
    <g className={`settled-sheet settled-sheet--${side}`}>
      <path d="M34 16h22l16 16v40a8 8 0 0 1-8 8H34a8 8 0 0 1-8-8V24a8 8 0 0 1 8-8Z" />
      <path className="settled-fold" d="M56 16v10a6 6 0 0 0 6 6h10" />
      <path className="settled-lines" d="M36 44h24M36 54h24M36 64h12" />
    </g>
  );
}

export function SettledArt() {
  return (
    <>
      <div className="settled-field" aria-hidden="true">
        {RINGS.map((r) => (
          <span key={r} className="settled-ring" style={{ width: r * 2, height: r * 2 }} />
        ))}
      </div>
      <svg className="settled" viewBox="4 0 96 96" aria-hidden="true">
        <Sheet side="right" />
        <Sheet side="left" />
        <g className="settled-check">
          <circle cx="71" cy="75" r="14" />
          <path d="m64.8 75.4 4.3 4.3 8.2-8.8" />
        </g>
      </svg>
    </>
  );
}
