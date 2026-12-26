import { EmptyState } from "../../components/empty/EmptyState";
import { Notice } from "../../components/Notice";
import { Found } from "./Found";
import { countOf, fileName, type Result } from "./result";

export function VersionResult({
  result,
  pageError,
}: {
  result: Result | null;
  pageError: string | null;
}) {
  if (result && "error" in result) {
    return result.error === pageError ? null : (
      <Notice title="Couldn't look up versions" message={result.error} />
    );
  }
  if (result && result.list.length > 0) return <Found {...result} />;
  if (result) {
    return (
      <EmptyState
        icon="versions"
        title={countOf(result.list)}
        hint={
          <span className="versions-none" title={result.path}>
            Nothing is kept for <bdi>{fileName(result.path)}</bdi> yet.
          </span>
        }
      />
    );
  }
  return pageError ? null : (
    <EmptyState
      icon="versions"
      title="Look up a file"
      hint="Pick a folder and type the path of a file. Its earlier copies are listed here."
    />
  );
}
