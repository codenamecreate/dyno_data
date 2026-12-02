import type { TableDescription } from "./types";

function formatBytes(n?: number) {
  if (n === undefined) return "—";
  if (n < 1024) return `${n} B`;
  if (n < 1024 * 1024) return `${(n / 1024).toFixed(1)} KB`;
  return `${(n / (1024 * 1024)).toFixed(2)} MB`;
}

interface Props {
  table?: TableDescription;
  loading: boolean;
}

export function TableOverview({ table, loading }: Props) {
  if (loading) {
    return <div className="empty-state">Loading table metadata…</div>;
  }
  if (!table) {
    return (
      <div className="empty-state">
        Select a table from the sidebar or connect to an endpoint to list tables.
      </div>
    );
  }

  const pk = table.keySchema.find((k) => k.keyType === "HASH");
  const sk = table.keySchema.find((k) => k.keyType === "RANGE");

  return (
    <div className="panel">
      <h2>{table.tableName}</h2>
      <p style={{ margin: 0, color: "var(--text-muted)", fontSize: 13 }}>
        {table.tableStatus ?? "UNKNOWN"} · {table.billingMode ?? "—"}
      </p>

      <div className="meta-grid">
        <div className="meta-card">
          <label>Partition key</label>
          <span>{pk?.attributeName ?? "—"}</span>
        </div>
        <div className="meta-card">
          <label>Sort key</label>
          <span>{sk?.attributeName ?? "—"}</span>
        </div>
        <div className="meta-card">
          <label>Item count</label>
          <span>{table.itemCount?.toLocaleString() ?? "—"}</span>
        </div>
        <div className="meta-card">
          <label>Table size</label>
          <span>{formatBytes(table.tableSizeBytes)}</span>
        </div>
        <div className="meta-card">
          <label>TTL</label>
          <span>
            {table.ttl?.enabled
              ? `On (${table.ttl.attributeName ?? "?"})`
              : "Off"}
          </span>
        </div>
        <div className="meta-card">
          <label>Streams</label>
          <span>{table.streamEnabled ? "Enabled" : "Off"}</span>
        </div>
      </div>

      {(table.globalSecondaryIndexes?.length ?? 0) > 0 && (
        <>
          <h3 style={{ fontSize: 14, margin: "24px 0 8px" }}>Global secondary indexes</h3>
          <IndexTable indexes={table.globalSecondaryIndexes!} />
        </>
      )}

      {(table.localSecondaryIndexes?.length ?? 0) > 0 && (
        <>
          <h3 style={{ fontSize: 14, margin: "24px 0 8px" }}>Local secondary indexes</h3>
          <IndexTable indexes={table.localSecondaryIndexes!} />
        </>
      )}
    </div>
  );
}

function IndexTable({ indexes }: { indexes: TableDescription["globalSecondaryIndexes"] }) {
  if (!indexes?.length) return null;
  return (
    <table className="data-table">
      <thead>
        <tr>
          <th>Name</th>
          <th>Status</th>
          <th>Keys</th>
          <th>Projection</th>
          <th>Items</th>
          <th>Size</th>
        </tr>
      </thead>
      <tbody>
        {indexes.map((idx) => (
          <tr key={idx.indexName}>
            <td style={{ fontFamily: "var(--mono)" }}>{idx.indexName}</td>
            <td>{idx.indexStatus ?? "—"}</td>
            <td>
              {idx.keySchema.map((k) => `${k.attributeName} (${k.keyType})`).join(", ")}
            </td>
            <td>{idx.projection ?? "—"}</td>
            <td>{idx.itemCount?.toLocaleString() ?? "—"}</td>
            <td>{formatBytes(idx.sizeBytes)}</td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}