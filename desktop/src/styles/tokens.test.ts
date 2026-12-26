import { describe, expect, it } from "vitest";
import tokens from "./tokens.css?raw";
import librs from "../../src-tauri/src/lib.rs?raw";

const styles = import.meta.glob<string>("./**/*.css", {
  query: "?raw",
  import: "default",
  eager: true,
});

type Tokens = Record<string, string>;

function read(block: string): Tokens {
  return Object.fromEntries(
    [...block.matchAll(/(--[\w-]+):\s*([^;]+);/g)].map((m) => [m[1], m[2].trim()]),
  );
}

function blockAfter(text: string, marker: string): string {
  const at = text.indexOf(marker);
  if (at < 0) throw new Error(`not in tokens.css: ${marker}`);
  return text.slice(at + marker.length, text.indexOf("}", at));
}

const contrastAt = tokens.indexOf("@media (prefers-contrast: more) {");
const normal = tokens.slice(0, contrastAt);
const strong = tokens.slice(contrastAt);

const light = read(blockAfter(normal, ":root {"));
const darkChosen = read(blockAfter(normal, ':root[data-theme="dark"] {'));
const darkSystem = read(
  blockAfter(normal, '@media (prefers-color-scheme: dark) {\n  :root:not([data-theme="light"]) {'),
);
const strongLight = read(blockAfter(strong, ":root {"));
const strongDark = read(blockAfter(strong, ':root[data-theme="dark"] {'));
const strongDarkSystem = read(blockAfter(strong, ':root:not([data-theme="light"]) {'));

const themes: Record<string, Tokens> = {
  light,
  dark: { ...light, ...darkChosen },
  "light, more contrast": { ...light, ...strongLight },
  "dark, more contrast": { ...light, ...darkChosen, ...strongDark },
};

function luminance(hex: string): number {
  const [r, g, b] = [1, 3, 5]
    .map((i) => parseInt(hex.slice(i, i + 2), 16) / 255)
    .map((c) => (c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4));
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

function contrast(a: string, b: string): number {
  const [hi, lo] = [luminance(a), luminance(b)].sort((x, y) => y - x);
  return (hi + 0.05) / (lo + 0.05);
}

const RESTING = ["--chrome", "--panel", "--group", "--float"];
const CONTROLS = ["--fill", "--fill-hover", "--up", "--up-hover"];

const TEXT: [string, string[]][] = [
  ["--text", [...RESTING, ...CONTROLS, "--raised", "--nav-active", "--danger-tint"]],
  ["--text-2", [...RESTING, ...CONTROLS, "--nav-hover", "--nav-active", "--danger-tint"]],
  ["--text-3", [...RESTING, "--fill", "--nav-hover", "--nav-active"]],
  ["--on-ink", ["--ink", "--ink-hover"]],
  ["--accent", RESTING],
  ["--ok", ["--panel", "--group", "--float"]],
  ["--warn", ["--warn-tint"]],
  ["--danger", ["--panel", "--group", "--float", "--danger-tint"]],
  ["--on-fill", ["--danger-fill", "--danger-fill-hover"]],
  ...["slate", "blue", "teal", "sand", "rose", "plum"].map(
    (tone): [string, string[]] => [`--tone-${tone}-ink`, [`--tone-${tone}`]],
  ),
];

const MARKS: [string, string[]][] = [
  ["--ok-dot", RESTING],
  ["--idle", RESTING],
  ["--warn", RESTING],
  ["--chrome", ["--ok-dot", "--idle", "--warn"]],
  ["--accent-fill", RESTING],
  ["--on-fill", ["--idle", "--accent-fill"]],
];

describe.each(Object.entries(themes))("contrast, %s", (_name, theme) => {
  it.each(TEXT.flatMap(([text, on]) => on.map((s) => [text, s])))(
    "%s on %s is readable",
    (text, surface) => {
      expect(contrast(theme[text], theme[surface])).toBeGreaterThanOrEqual(4.5);
    },
  );

  it.each(MARKS.flatMap(([mark, on]) => on.map((s) => [mark, s])))(
    "%s on %s can be seen",
    (mark, surface) => {
      expect(contrast(theme[mark], theme[surface])).toBeGreaterThanOrEqual(3);
    },
  );
});

it("has the same dark theme for a choice in the app and for the system", () => {
  expect(darkSystem).toEqual(darkChosen);
  expect(strongDarkSystem).toEqual(strongDark);
});

it("gives every colour and shadow of the light theme a dark value", () => {
  const same = ["--line-group", "--on-fill", "--shadow-raised", "--shadow-thumb"];
  expect(Object.keys(light).filter((k) => !(k in darkChosen))).toEqual(same);
});

it("uses the chrome colour as the background of the native window", () => {
  const rgb = (hex: string) =>
    [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16)).join(", ");
  expect(librs).toContain(`CHROME_LIGHT: Color = Color(${rgb(light["--chrome"])}, 255)`);
  expect(librs).toContain(`CHROME_DARK: Color = Color(${rgb(darkChosen["--chrome"])}, 255)`);
});

it("keeps fixed colours in tokens.css, except the Windows close button", () => {
  const found = Object.entries(styles)
    .filter(([file]) => file !== "./tokens.css")
    .flatMap(([, css]) => css.match(/#[0-9a-f]{3,8}\b|\b(?:rgb|hsl)a?\(/gi) ?? []);
  expect(found).toEqual(["#c42b1c", "#b3271a"]);
});
