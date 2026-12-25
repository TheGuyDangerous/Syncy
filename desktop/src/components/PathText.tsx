import { Fragment } from "react";
import { splitPath } from "../lib/format";

// Each name on its own, so that a right-to-left folder does not reorder the path.
function parts(text: string) {
  return text
    .split(/([\\/])/)
    .map((p, i) =>
      p === "" || p === "/" || p === "\\" ? (
        <Fragment key={i}>{p}</Fragment>
      ) : (
        <bdi key={i}>{p}</bdi>
      ),
    );
}

/** A path on one line. When it is too long the middle goes, not the last name. */
export function PathText({
  path,
  title = path,
}: {
  path: string;
  /** The tooltip, when `path` is only a part of the whole. */
  title?: string;
}) {
  const { head, tail } = splitPath(path);
  return (
    <span className="path" title={title}>
      {head ? <span className="path-head">{parts(head)}</span> : null}
      <span className="path-tail">{parts(tail)}</span>
    </span>
  );
}
