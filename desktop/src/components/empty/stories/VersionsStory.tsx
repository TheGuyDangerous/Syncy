const SHEET =
  "M4.51-14.76l21.83 9.69c6.29 2.78 6.29 7.36 0 10.14l-21.83 9.69c-2.48 1.11-6.55 1.11-9.03 0l-21.83-9.69c-6.29-2.78-6.29-7.36 0-10.14l21.83-9.69c2.48-1.11 6.55-1.11 9.03 0Z";

export function VersionsStory() {
  return (
    <g transform="translate(52 50)">
      <g transform="translate(0 14)">
        <path className="art-body art-in versions-sheet" d={SHEET} />
      </g>
      <path className="art-body art-in versions-sheet versions-sheet--second" d={SHEET} />
      <path
        className="art-note art-draw art-late"
        pathLength="100"
        d="M-31.07 0c0 1.84 1.58 3.68 4.73 5.07l21.83 9.69c2.48 1.11 6.55 1.11 9.03 0l21.83-9.69C29.49 3.68 31.07 1.84 31.07 0"
      />
      <g transform="translate(0 -14)">
        <path className="art-body art-in versions-sheet versions-sheet--third" d={SHEET} />
      </g>
    </g>
  );
}
