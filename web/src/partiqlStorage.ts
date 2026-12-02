const KEY_PREFIX = "dyno_data.partiql_history.";

export interface PartiQLHistoryEntry {
  statement: string;
  at: number;
}

const MAX_HISTORY = 30;

function historyKey(connectionKey: string): string {
  return KEY_PREFIX + connectionKey;
}

export function loadPartiQLHistory(connectionKey: string): PartiQLHistoryEntry[] {
  try {
    const raw = localStorage.getItem(historyKey(connectionKey));
    if (!raw) return [];
    const parsed = JSON.parse(raw) as PartiQLHistoryEntry[];
    return Array.isArray(parsed) ? parsed : [];
  } catch {
    return [];
  }
}

export function pushPartiQLHistory(connectionKey: string, statement: string): PartiQLHistoryEntry[] {
  const trimmed = statement.trim();
  if (!trimmed) return loadPartiQLHistory(connectionKey);
  const prev = loadPartiQLHistory(connectionKey).filter((e) => e.statement !== trimmed);
  const next: PartiQLHistoryEntry[] = [{ statement: trimmed, at: Date.now() }, ...prev].slice(
    0,
    MAX_HISTORY,
  );
  localStorage.setItem(historyKey(connectionKey), JSON.stringify(next));
  return next;
}