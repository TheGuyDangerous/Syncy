import { expect, it } from "vitest";
import { byDay, joinPage, PAGE } from "./pages";

const page = (from: number, size = PAGE) => Array.from({ length: size }, (_, i) => ({ id: from - i }));

it("keeps the older entries when new ones arrive", () => {
  const first = joinPage(null, { filter: "", items: page(300) });
  const known = { ...first, items: page(300, 200), end: true };
  const next = joinPage(known, { filter: "", items: page(303) });
  expect(next.items.map((i) => i.id)).toEqual(page(303, 203).map((i) => i.id));
  expect(next.end).toBe(true);
});

it("starts again after a gap, another filter or a short page", () => {
  const known = { filter: "", items: page(300, 200), end: true };
  expect(joinPage(known, { filter: "", items: page(500) })).toEqual({
    filter: "",
    items: page(500),
    end: false,
  });
  expect(joinPage(known, { filter: "error", items: page(300) }).items).toHaveLength(PAGE);
  expect(joinPage(known, { filter: "", items: page(301, 2) })).toEqual({
    filter: "",
    items: page(301, 2),
    end: true,
  });
});

it("puts the entries of one day together", () => {
  const at = (time: string) => ({ time: new Date(time).toISOString() });
  const [a, b, c] = [at("2026-03-18T10:00"), at("2026-03-18T00:01"), at("2026-03-17T23:59")];
  expect(byDay([a, b, c]).map((d) => d.items)).toEqual([[a, b], [c]]);
});
