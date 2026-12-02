const TABS_KEY = "dyno_data.workspace.tabs.v1";
const COL_PREFIX = "dyno_data.grid.columns.v1.";

export interface WorkspaceTab {
  id: string;
  tableName: string;
}

export interface ColumnPrefs {
  order: string[];
  hidden: string[];
}

export function loadWorkspaceTabNames(): string[] {
  try {
    const raw = localStorage.getItem(TABS_KEY);
    if (!raw) return [];
    const parsed = JSON.parse(raw) as unknown;
    if (!Array.isArray(parsed)) return [];
    return parsed.filter((x): x is string => typeof x === "string");
  } catch {
    return [];
  }
}

export function saveWorkspaceTabNames(names: string[]): void {
  localStorage.setItem(TABS_KEY, JSON.stringify(names));
}

export function tabsFromStoredNames(names: string[]): WorkspaceTab[] {
  return names.map((tableName) => ({
    id: crypto.randomUUID(),
    tableName,
  }));
}

export function loadColumnPrefs(tableName: string): ColumnPrefs {
  try {
    const raw = localStorage.getItem(COL_PREFIX + tableName);
    if (!raw) return { order: [], hidden: [] };
    const parsed = JSON.parse(raw) as ColumnPrefs;
    return {
      order: Array.isArray(parsed.order) ? parsed.order : [],
      hidden: Array.isArray(parsed.hidden) ? parsed.hidden : [],
    };
  } catch {
    return { order: [], hidden: [] };
  }
}

export function saveColumnPrefs(tableName: string, prefs: ColumnPrefs): void {
  localStorage.setItem(COL_PREFIX + tableName, JSON.stringify(prefs));
}

export function mergeColumnOrder(
  discovered: string[],
  pin: string[],
  savedOrder: string[],
): string[] {
  const pinSet = new Set(pin);
  const pinned = pin.filter((c) => discovered.includes(c) || pinSet.has(c));
  const restDiscovered = discovered.filter((c) => !pinSet.has(c));
  const ordered: string[] = [];
  for (const col of savedOrder) {
    if (pinSet.has(col)) continue;
    if (restDiscovered.includes(col) && !ordered.includes(col)) ordered.push(col);
  }
  for (const col of restDiscovered) {
    if (!ordered.includes(col)) ordered.push(col);
  }
  return [...pinned, ...ordered];
}