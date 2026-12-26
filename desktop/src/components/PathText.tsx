import { Fragment } from "react";
import { splitPath } from "../lib/format";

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

export function PathText({
  path,
  title = path,
}: {
  path: string;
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
