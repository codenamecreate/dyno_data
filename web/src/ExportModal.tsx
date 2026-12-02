import { useState } from "react";
import { streamTableExport } from "./api";
import { exportItemsToCSV, exportItemsToNdjson } from "./exportClient";
import type { ItemJSON } from "./dynamoJson";
import { downloadBlob } from "./itemEdit";
import type { ConnectionSpec, ExportFormat, FilterRule, TableExportRequest } from "./types";

type Scope = "page" | "full";

interface Props {
  open: boolean;
  onClose: () => void;
  tableName: string;
  connection: ConnectionSpec;
  items: ItemJSON[];
  visibleColumns: string[];
  scanFilters?: FilterRule[];
  indexName?: string;
}

export function ExportModal({
  open,
  onClose,
  tableName,
  connection,
  items,
  visibleColumns,
  scanFilters,
  indexName,
}: Props) {
  const [scope, setScope] = useState<Scope>("page");
  const [format, setFormat] = useState<ExportFormat>("csv");
  const [maxItems, setMaxItems] = useState(10000);
  const [busy, setBusy] = useState(false);
  const [progress, setProgress] = useState(0);
  const [error, setError] = useState<string | null>(null);
  const [controller, setController] = useState<AbortController | null>(null);

  if (!open) return null;

  function ext(fmt: ExportFormat): string {
    if (fmt === "csv") return "csv";
    return "ndjson";
  }

  async function runExport() {
    setError(null);
    if (scope === "page") {
      try {
        if (format === "csv") {
          const csv = exportItemsToCSV(items, visibleColumns);
          downloadBlob(`${tableName}-page.csv`, new Blob([csv], { type: "text/csv" }));
        } else if (format === "dynamodb_json") {
          const body = exportItemsToNdjson(items, false);
          downloadBlob(`${tableName}-page-dynamo.ndjson`, new Blob([body], { type: "application/x-ndjson" }));
        } else {
          const body = exportItemsToNdjson(items, true);
          downloadBlob(`${tableName}-page-plain.ndjson`, new Blob([body], { type: "application/x-ndjson" }));
        }
        onClose();
      } catch (e) {
        setError(e instanceof Error ? e.message : String(e));
      }
      return;
    }

    const ac = new AbortController();
    setController(ac);
    setBusy(true);
    setProgress(0);
    const exp: TableExportRequest = {
      format,
      columns: format === "csv" ? visibleColumns : undefined,
      filters: scanFilters,
      indexName,
      maxItems,
    };
    try {
      const blob = await streamTableExport(connection, tableName, exp, ac.signal, (p) => {
        setProgress(p.bytesReceived);
      });
      downloadBlob(`${tableName}-export.${ext(format)}`, blob);
      onClose();
    } catch (e) {
      if (e instanceof DOMException && e.name === "AbortError") {
        setError("Export cancelled.");
      } else {
        setError(e instanceof Error ? e.message : String(e));
      }
    } finally {
      setBusy(false);
      setController(null);
    }
  }

  return (
    <div className="modal-overlay" role="presentation" onClick={onClose}>
      <div className="modal export-modal" onClick={(e) => e.stopPropagation()} role="dialog">
        <h3>Export data</h3>
        <fieldset>
          <legend>Scope</legend>
          <label>
            <input
              type="radio"
              name="scope"
              checked={scope === "page"}
              onChange={() => setScope("page")}
            />
            Current page ({items.length} row(s))
          </label>
          <label>
            <input
              type="radio"
              name="scope"
              checked={scope === "full"}
              onChange={() => setScope("full")}
            />
            Full table / filtered scan
          </label>
        </fieldset>
        <div className="field">
          <label>Format</label>
          <select value={format} onChange={(e) => setFormat(e.target.value as ExportFormat)}>
            <option value="csv">CSV</option>
            <option value="dynamodb_json">DynamoDB JSON (NDJSON)</option>
            <option value="plain_json">Plain JSON (NDJSON)</option>
          </select>
        </div>
        {scope === "full" && (
          <div className="field">
            <label>Max rows (safety cap)</label>
            <input
              type="number"
              min={1}
              max={100000}
              value={maxItems}
              onChange={(e) => setMaxItems(Number(e.target.value) || 10000)}
            />
          </div>
        )}
        {busy && (
          <p className="hint">
            Streaming export… {progress > 0 ? `${Math.round(progress / 1024)} KB received` : ""}
          </p>
        )}
        {error && <div className="alert error">{error}</div>}
        <div style={{ display: "flex", gap: 8, marginTop: 16 }}>
          <button type="button" className="btn btn-primary" disabled={busy} onClick={() => void runExport()}>
            {busy ? "Exporting…" : "Download"}
          </button>
          {busy && controller && (
            <button type="button" className="btn btn-danger" onClick={() => controller.abort()}>
              Cancel
            </button>
          )}
          <button type="button" className="btn" onClick={onClose}>
            Close
          </button>
        </div>
      </div>
    </div>
  );
}