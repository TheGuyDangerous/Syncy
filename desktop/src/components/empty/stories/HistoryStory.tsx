export function HistoryStory() {
  return (
    <g transform="translate(52 50)">
      <g className="art-in history-clock">
        <path
          className="art-body"
          d="M-30.25 0A30.25 30.25 0 1 0 0-30.25C-8.6-30.25-16.3-26.75-22.5-20.6L-30-13.5"
        />
        <path className="history-hour" d="M0 0l11.6 6.7" />
        <path className="history-minute" d="M0 0v-17" />
      </g>
      <path className="art-note art-draw art-late" pathLength="100" d="M-30-27v13h13" />
    </g>
  );
}
