import React from "react";
import ReactDOM from "react-dom/client";
import App from "./App";
import { TitleBar } from "./components/TitleBar";
import { syncAppearance } from "./lib/theme";
import "./styles/index.css";

interface BoundaryState {
  error: Error | null;
}

class ErrorBoundary extends React.Component<React.PropsWithChildren, BoundaryState> {
  state: BoundaryState = { error: null };

  static getDerivedStateFromError(error: Error): BoundaryState {
    return { error };
  }

  componentDidCatch() {
    // The app itself may not have come far enough to show the window.
    void syncAppearance();
  }

  render() {
    if (this.state.error) return <Crash error={this.state.error} />;
    return this.props.children;
  }
}

function Crash({ error }: { error: Error }) {
  return (
    <div className="crash">
      <div className="crash-top" data-tauri-drag-region="deep" />
      <main className="crash-body">
        <h1 className="head-title">Syncy ran into a problem</h1>
        <p>
          This is a problem with the window. The sync engine runs separately. Reload to try again.
        </p>
        <button type="button" className="btn btn--primary" onClick={() => window.location.reload()}>
          Reload
        </button>
        <details className="crash-details">
          <summary>Technical details</summary>
          <pre tabIndex={0}>
            {error.message}
            {"\n"}
            {error.stack}
          </pre>
        </details>
      </main>
      <TitleBar />
    </div>
  );
}

ReactDOM.createRoot(document.getElementById("root") as HTMLElement).render(
  <React.StrictMode>
    <ErrorBoundary>
      <App />
    </ErrorBoundary>
  </React.StrictMode>,
);
