export const PAGE = 100;

export interface Page<T> {
  filter: string;
  items: T[];
}

export interface Known<T> extends Page<T> {
  end: boolean;
}

export const lastOf = <T>(items: T[]): T | undefined => items[items.length - 1];

export function joinPage<T extends { id: number }>(old: Known<T> | null, page: Page<T>): Known<T> {
  const { filter, items } = page;
  const last = lastOf(items)?.id ?? 0;
  const newest = old?.items[0]?.id ?? 0;
  if (items.length < PAGE || old?.filter !== filter || last > newest) {
    return { filter, items, end: items.length < PAGE };
  }
  return { filter, items: [...items, ...old.items.filter((i) => i.id < last)], end: old.end };
}

export function byDay<T extends { time: string }>(items: T[]): { day: string; items: T[] }[] {
  const days: { day: string; items: T[] }[] = [];
  for (const item of items) {
    const day = new Date(item.time).toDateString();
    const last = lastOf(days);
    if (last?.day === day) last.items.push(item);
    else days.push({ day, items: [item] });
  }
  return days;
}
