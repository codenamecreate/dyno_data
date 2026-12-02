import { useState } from "react";
import { importItems } from "./api";
import type { ConnectionSpec } from "./types";

interface Props {
  open: boolean;
  onClose: () => void;
  tableName: string;
  connection: ConnectionSpec;
  readOnly: boolean;
  onImported: () => void;
}

export function ImportModal({ open, onClose, tableName, connection, readOnly, onImported }: Props) {
  const [plain, setPlain] = useState(false);
  const [text, setText] = useState("[]");
  const [loading, setLoading] = useState(false);
  const [summary, setSummary] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  if (!open) return null;

  async function runImport(items: unknown[]) {
    setLoading(true);
    setError(null);
    setSummary(null);
    try {
      const res = await importItems(connection, tableName, {
        items,
        format: plain ? "plain" : "dynamodb",
      });
      setSummary(
        `Imported ${res.importedCount}, failed ${res.failedCount}, unprocessed ${res.unprocessedCount} (${res.durationMs}ms)`,
      );
      onImported();
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setLoading(false);
    }
  }

  async function handlePaste() {
    let parsed: unknown;
    try {
      parsed = JSON.parse(text);
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
      return;
    }
    if (!Array.isArray(parsed)) {
      setError("JSON must be an array of items");
      return;
    }
    await runImport(parsed);
  }

  function handleFile(file: File) {
    const reader = new FileReader();
    reader.onload = () => {
      const raw = String(reader.result ?? "");
      setText(raw);
      try {
        const parsed = JSON.parse(raw);
        if (!Array.isArray(parsed)) {
          setError("JSON must be an array of items");
          return;
        }
        setError(null);
      } catch (e) {
        setError(e instanceof Error ? e.message : String(e));
      }
    };
    reader.readAsText(file);
  }

  let previewCount = 0;
  try {
    const p = JSON.parse(text);
    if (Array.isArray(p)) previewCount = p.length;
  } catch {
    previewCount = 0;
  }

  return (
    <div className="drawer-backdrop" onClick={onClose} role="presentation">
      <div className="drawer" onClick={(e) => e.stopPropagation()} role="dialog">
        <h2>Import JSON</h2>
        <div className="tabs">
          <button type="button" className={!plain ? "active" : ""} onClick={() => setPlain(false)}>
            DynamoDB JSON
          </button>
          <button type="button" className={plain ? "active" : ""} onClick={() => setPlain(true)}>
            Plain JSON
          </button>
        </div>
        <p style={{ fontSize: 12, color: "var(--text-muted)" }}>{previewCount} item(s) in buffer</p>
        <input
          type="file"
          accept=".json,application/json"
          disabled={readOnly}
          onChange={(e) => {
            const f = e.target.files?.[0];
            if (f) handleFile(f);
          }}
        />
        <textarea
          className="json-editor"
          value={text}
          onChange={(e) => setText(e.target.value)}
          rows={12}
          spellCheck={false}
        />
        {summary && <div className="alert success">{summary}</div>}
        {error && <div className="alert error">{error}</div>}
        <div style={{ display: "flex", gap: 8, marginTop: 12 }}>
          <button
            type="button"
            className="btn btn-primary"
            disabled={loading || readOnly || previewCount === 0}
            title={readOnly ? "Read-only lock is ON" : undefined}
            onClick={handlePaste}
          >
            {loading ? "Importing…" : "Import"}
          </button>
          <button type="button" className="btn" onClick={onClose}>
            Close
          </button>
        </div>
      </div>
    </div>
  );
}