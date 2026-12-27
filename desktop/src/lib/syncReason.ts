const MISSING = /no such file|cannot find the (file|path)|not a directory/i;
const FORBIDDEN = /permission denied|access is denied|operation not permitted/i;
const FULL = /no space left|not enough space|disk quota exceeded/i;
const REPLACED = /is not the folder that was added/;
const PORT_TAKEN = /address already in use|only one usage of each socket/i;
const LEFT_OUT = [
  /^files left out: (\d+), such as (.+?): ((?:(?:fsafe|session): )?[^:]+)$/s,
  /^files left out: (\d+), such as (.+?): (.+)$/s,
];
const CANNOT_READ = "cannot read the folder";

function sentence(text: string): string {
  const plain = text.replace(/^(fsafe|session|syncengine|protocol|transport|metadata): /, "").trim();
  const start = plain.charAt(0).toUpperCase() + plain.slice(1);
  return /[.!?]$/.test(start) ? start : `${start}.`;
}

function leftOut(count: string, name: string, reason: string): string {
  const files = count === "1" ? `${name} was left out.` : `${count} files were left out, such as ${name}.`;
  return `${files} ${syncReason(reason)}`;
}

export const isFolderFault = (error: string) => error.startsWith(CANNOT_READ);

export const isReplaced = (error: string) => isFolderFault(error) && REPLACED.test(error);

export function syncReason(error: string): string {
  const files = LEFT_OUT[0].exec(error) ?? LEFT_OUT[1].exec(error);
  if (files) return leftOut(files[1], files[2], files[3]);
  if (FULL.test(error)) return "The disk is full.";
  if (isReplaced(error)) {
    return "This is not the folder you added, or it was emptied. If its drive is away, connect it and Syncy goes on by itself.";
  }
  if (isFolderFault(error)) {
    if (MISSING.test(error)) return "The folder isn't there. Was it moved, or is its drive away?";
    if (FORBIDDEN.test(error)) return "Syncy isn't allowed to read everything in this folder.";
  }
  if (error.startsWith("lost the connection")) return "The connection was lost.";
  if (FORBIDDEN.test(error)) return "Syncy isn't allowed to open or change it.";
  return sentence(error);
}

export function portReason(error: string): string {
  return PORT_TAKEN.test(error)
    ? "Another program uses it. Close that program, then restart Syncy."
    : `${sentence(error)} Restart Syncy to try again.`;
}
