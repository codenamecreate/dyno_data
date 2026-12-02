import { useCallback, useEffect, useRef, useState } from "react";
import { executePartiQL } from "./api";
import { connectionEnvironmentKey } from "./environment";
import { isPartiQLReadOnly, isPartiQLWrite } from "./partiqlClassify";
import { loadPartiQLHistory, pushPartiQLHistory, type PartiQLHistoryEntry } from "./partiqlStorage";
import { SavedQueriesBar } from "./SavedQueriesBar";
import type { SavedQuery } from "./savedQueriesStorage";
import type { ConnectionSpec, PartiQLResult, ReadPage } from "./types";

interface Props {
  tableName: string;
  connection: ConnectionSpec;
  readOnly: boolean;
  onResult: (page: ReadPage, nextToken?: string, append?: boolean) => void;
  loading: boolean;
  setLoading: (v: boolean) => void;
  setError: (msg: string | null) => void;
  lastMetrics?: ReadPage;
  nextToken?: string;
  onCancel?: () => void;
  abortRef?: React.MutableRefObject<AbortController | null>;
}

export function PartiQLPanel({
  tableName,
  connection,
  readOnly,
  onResult,
  loading,
  setLoading,
  setError,
  lastMetrics,
  nextToken,
  onCancel,
  abortRef,
}: Props) {
  const connKey = connectionEnvironmentKey(connection);
  const [statement, setStatement] = useState(`SELECT * FROM "${tableName}"`);
  const [history, setHistory] = useState<PartiQLHistoryEntry[]>(() => loadPartiQLHistory(connKey));
  const [limit, setLimit] = useState(50);
  const textareaRef = useRef<HTMLTextAreaElement>(null);

  useEffect(() => {
    setHistory(loadPartiQLHistory(connKey));
  }, [connKey]);

  const run = useCallback(
    async (append: boolean, stmt: string, token?: string) => {
      const trimmed = stmt.trim();
      if (!trimmed) return;
      if (readOnly && !isPartiQLReadOnly(trimmed)) {
        setError("Read-only lock is ON — only SELECT statements are allowed.");
        return;
      }
      if (!readOnly && isPartiQLWrite(trimmed)) {
        const ok = window.confirm(
          "This statement may change data (INSERT/UPDATE/DELETE). Run it?",
        );
        if (!ok) return;
      }
      abortRef?.current?.abort();
      const ac = new AbortController();
      if (abortRef) abortRef.current = ac;
      setLoading(true);
      setError(null);
      try {
        const result: PartiQLResult = await executePartiQL(
          connection,
          {
            statement: trimmed,
            limit,
            nextToken: append ? token : undefined,
          },
          ac.signal,
        );
        pushPartiQLHistory(connKey, trimmed);
        setHistory(loadPartiQLHistory(connKey));
        const page: ReadPage = {
          items: result.items,
          count: result.count,
          scannedCount: result.count,
          consumedCapacity: result.consumedCapacity,
          durationMs: result.durationMs,
        };
        onResult(page, result.nextToken, append);
      } catch (e) {
        if (e instanceof DOMException && e.name === "AbortError") {
          setError("Request cancelled.");
        } else {
          setError(e instanceof Error ? e.message : String(e));
        }
      } finally {
        if (abortRef?.current === ac) {
          abortRef.current = null;
        }
        setLoading(false);
      }
    },
    [connection, connKey, limit, onResult, readOnly, setError, setLoading, abortRef],
  );

  function onKeyDown(e: React.KeyboardEvent<HTMLTextAreaElement>) {
    if ((e.metaKey || e.ctrlKey) && e.key === "Enter") {
      e.preventDefault();
      void run(false, statement);
    }
  }

  function loadSaved(q: SavedQuery) {
    if (q.partiqlStatement) setStatement(q.partiqlStatement);
  }

  return (
    <section className="builder-panel partiql-panel">
      {readOnly && (
        <div className="alert">
          Read-only lock is ON — mutating PartiQL is blocked by the server; you can run SELECT only.
        </div>
      )}
      <SavedQueriesBar
        tableName={tableName}
        kind="partiql"
        canSave={statement.trim().length > 0}
        currentPartiql={statement}
        onLoad={loadSaved}
      />
      <details className="partiql-history" open={history.length > 0}>
        <summary>Recent statements ({history.length})</summary>
        <ul>
          {history.map((h) => (
            <li key={h.at}>
              <button
                type="button"
                className="btn btn-ghost btn-xs history-line"
                onClick={() => setStatement(h.statement)}
              >
                {h.statement.length > 80 ? `${h.statement.slice(0, 80)}…` : h.statement}
              </button>
            </li>
          ))}
        </ul>
      </details>
      <div className="field-row">
        <button
          type="button"
          className="btn btn-ghost"
          onClick={() => setStatement(`SELECT * FROM "${tableName}"`)}
        >
          Starter SELECT
        </button>
        <label className="field compact">
          <span>Page size</span>
          <select value={limit} onChange={(e) => setLimit(Number(e.target.value))}>
            {[25, 50, 100].map((n) => (
              <option key={n} value={n}>
                {n}
              </option>
            ))}
          </select>
        </label>
      </div>
      <textarea
        ref={textareaRef}
        className="partiql-editor"
        value={statement}
        onChange={(e) => setStatement(e.target.value)}
        onKeyDown={onKeyDown}
        rows={8}
        spellCheck={false}
        aria-label="PartiQL statement"
      />
      <p className="hint">Run with {navigator.platform.includes("Mac") ? "⌘" : "Ctrl"}+Enter</p>
      <div className="builder-actions">
        <button
          type="button"
          className="btn btn-primary"
          disabled={loading}
          onClick={() => void run(false, statement)}
        >
          {loading ? "Running…" : "Run"}
        </button>
        {loading && onCancel && (
          <button type="button" className="btn" onClick={onCancel}>
            Cancel
          </button>
        )}
        {nextToken && (
          <button
            type="button"
            className="btn"
            disabled={loading}
            onClick={() => void run(true, statement, nextToken)}
          >
            Load more
          </button>
        )}
      </div>
      {lastMetrics && <PartiQLMetrics metrics={lastMetrics} />}
    </section>
  );
}

function PartiQLMetrics({ metrics }: { metrics: ReadPage }) {
  const cap = metrics.consumedCapacity;
  return (
    <div className="metrics-bar">
      <span>{metrics.count} item(s)</span>
      {metrics.scannedCount > metrics.count && (
        <span>
          Scanned {metrics.scannedCount} → returned {metrics.count}
        </span>
      )}
      {cap ? (
        <span>
          RCU {cap.readCapacityUnits ?? cap.capacityUnits} · latency {metrics.durationMs} ms
        </span>
      ) : (
        <span>Latency {metrics.durationMs} ms</span>
      )}
    </div>
  );
}