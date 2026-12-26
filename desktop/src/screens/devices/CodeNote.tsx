import { Icon } from "../../components/Icon";

export function CodeNote({ error, result }: { error: string | null; result: string | null }) {
  return (
    <div id="devices-code-note" className="devices-code-note">
      {error ? (
        <p className="form-error" role="alert" title={error}>
          {error}
        </p>
      ) : !result ? (
        <p className="field-help">
          Paste the code from their Devices screen. They'll get a request to approve.
        </p>
      ) : null}
      <div role="status">
        {result ? (
          <p className="form-ok devices-result">
            <Icon name="check" />
            <span>{result}</span>
          </p>
        ) : null}
      </div>
    </div>
  );
}
