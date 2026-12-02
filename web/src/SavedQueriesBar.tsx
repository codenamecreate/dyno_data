import { useMemo, useState } from "react";
import {
  addSavedQuery,
  deleteSavedQuery,
  loadSavedQueries,
  type SavedQuery,
  type SavedQueryKind,
} from "./savedQueriesStorage";
import type { QueryRequest, ScanRequest } from "./types";

interface Props {
  tableName: string;
  kind: SavedQueryKind;
  canSave: boolean;
  currentQuery?: QueryRequest;
  currentScan?: ScanRequest;
  currentPartiql?: string;
  onLoad: (q: SavedQuery) => void;
}

export function SavedQueriesBar({
  tableName,
  kind,
  canSave,
  currentQuery,
  currentScan,
  currentPartiql,
  onLoad,
}: Props) {
  const [queries, setQueries] = useState(() => loadSavedQueries(tableName));
  const [name, setName] = useState("");
  const filtered = useMemo(() => queries.filter((q) => q.kind === kind), [queries, kind]);

  function refresh() {
    setQueries(loadSavedQueries(tableName));
  }

  function save() {
    const label = name.trim() || `Saved ${kind} ${new Date().toLocaleString()}`;
    if (kind === "partiql" && currentPartiql?.trim()) {
      setQueries(addSavedQuery(tableName, { name: label, kind, partiqlStatement: currentPartiql }));
    } else if (kind === "query" && currentQuery) {
      setQueries(addSavedQuery(tableName, { name: label, kind, query: currentQuery }));
    } else if (kind === "scan" && currentScan) {
      setQueries(addSavedQuery(tableName, { name: label, kind, scan: currentScan }));
    }
    setName("");
    refresh();
  }

  return (
    <div className="saved-queries-bar">
      <span className="saved-queries-label">Saved</span>
      {filtered.length === 0 ? (
        <span className="text-muted">No saved {kind} queries yet</span>
      ) : (
        <div className="saved-queries-list">
          {filtered.map((q) => (
            <span key={q.id} className="saved-query-chip">
              <button type="button" className="btn btn-ghost btn-xs" onClick={() => onLoad(q)}>
                {q.name}
              </button>
              <button
                type="button"
                className="btn btn-ghost btn-xs"
                aria-label={`Delete ${q.name}`}
                onClick={() => {
                  setQueries(deleteSavedQuery(tableName, q.id));
                }}
              >
                ×
              </button>
            </span>
          ))}
        </div>
      )}
      {canSave && (
        <span className="saved-query-save">
          <input
            value={name}
            onChange={(e) => setName(e.target.value)}
            placeholder="Name to save…"
            aria-label="Saved query name"
          />
          <button type="button" className="btn btn-ghost btn-xs" onClick={save}>
            Save
          </button>
        </span>
      )}
    </div>
  );
}