import type { QueryRequest, ScanRequest } from "./types";

const KEY_PREFIX = "dyno_data.saved_queries.";

export type SavedQueryKind = "query" | "scan" | "partiql";

export interface SavedQuery {
  id: string;
  name: string;
  kind: SavedQueryKind;
  query?: QueryRequest;
  scan?: ScanRequest;
  partiqlStatement?: string;
  createdAt: number;
}

function storageKey(tableName: string): string {
  return KEY_PREFIX + tableName;
}

export function loadSavedQueries(tableName: string): SavedQuery[] {
  try {
    const raw = localStorage.getItem(storageKey(tableName));
    if (!raw) return [];
    const parsed = JSON.parse(raw) as SavedQuery[];
    return Array.isArray(parsed) ? parsed : [];
  } catch {
    return [];
  }
}

function saveAll(tableName: string, queries: SavedQuery[]): void {
  localStorage.setItem(storageKey(tableName), JSON.stringify(queries));
}

export function addSavedQuery(tableName: string, entry: Omit<SavedQuery, "id" | "createdAt">): SavedQuery[] {
  const all = loadSavedQueries(tableName);
  const row: SavedQuery = {
    ...entry,
    id: crypto.randomUUID(),
    createdAt: Date.now(),
  };
  const next = [row, ...all];
  saveAll(tableName, next);
  return next;
}

export function deleteSavedQuery(tableName: string, id: string): SavedQuery[] {
  const next = loadSavedQueries(tableName).filter((q) => q.id !== id);
  saveAll(tableName, next);
  return next;
}