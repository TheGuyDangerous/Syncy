function Sheet({ side }: { side: "left" | "right" }) {
  return (
    <g className={`art-body art-in conflicts-sheet--${side}`}>
      <path d="M34 16h22l16 16v40a8 8 0 0 1-8 8H34a8 8 0 0 1-8-8V24a8 8 0 0 1 8-8Z" />
      <path className="art-open" d="M56 16v10a6 6 0 0 0 6 6h10" />
      <path className="art-faint" d="M36 44h24M36 54h24M36 64h12" />
    </g>
  );
}

export function ConflictsStory() {
  return (
    <>
      <Sheet side="right" />
      <Sheet side="left" />
      <g className="conflicts-check art-pop">
        <circle cx="71" cy="75" r="14" />
        <path className="art-draw" pathLength="100" d="m64.8 75.4 4.3 4.3 8.2-8.8" />
      </g>
    </>
  );
}
