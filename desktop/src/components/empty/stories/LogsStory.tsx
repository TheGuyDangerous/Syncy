export function LogsStory() {
  return (
    <g transform="translate(52 50)">
      <g className="art-in logs-window">
        <path
          className="art-body"
          d="M-8.8 29.25H8.8C23.3 29.25 29.25 23.3 29.25 8.8V-8.8C29.25-23.3 23.3-29.25 8.8-29.25H-8.8C-23.3-29.25-29.25-23.3-29.25-8.8V8.8C-29.25 23.3-23.3 29.25-8.8 29.25Z"
        />
        <path className="art-faint art-draw logs-first" pathLength="100" d="M-15.25-14.75h30.5" />
        <path className="art-faint art-draw logs-second" pathLength="100" d="M-15.25-2.25h20" />
      </g>
      <path className="art-in logs-prompt" d="M-15.25 5.25l5 5-5 5" />
      <path className="art-faint art-draw logs-line" pathLength="100" d="M-3.75 10.25H8.5" />
      <g className="logs-cursor">
        <path className="art-note logs-blink" d="M15 4.5V16" />
      </g>
    </g>
  );
}
