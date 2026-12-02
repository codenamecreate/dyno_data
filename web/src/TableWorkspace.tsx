import { useCallback, useRef, useState } from "react";
import { queryTable, scanTable } from "./api";
import type { ItemJSON } from "./dynamoJson";
import { DataGrid } from "./DataGrid";
import { ItemInspector } from "./ItemInspector";
import { QueryScanBuilder, type ReadMode } from "./QueryScanBuilder";
import { TableOverview } from "./TableOverview";
import type {
  ConnectionSpec,
  QueryRequest,
  ReadPage,
  ScanRequest,
  TableDescription,
} from "./types";

interface Props {
  tableName: string;
  table?: TableDescription;
  loadingMeta: boolean;
  connection: ConnectionSpec;
}

export function TableWorkspace({ tableName, table, loadingMeta, connection }: Props) {
  const [view, setView] = useState<"data" | "overview">("data");
  const [mode, setMode] = useState<ReadMode>("query");
  const [items, setItems] = useState<ItemJSON[]>([]);
  const [metrics, setMetrics] = useState<ReadPage | undefined>();
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [inspectorItem, setInspectorItem] = useState<ItemJSON | null>(null);
  const lastRequest = useRef<{
    mode: ReadMode;
    query?: QueryRequest;
    scan?: ScanRequest;
  } | null>(null);
  const pk = table?.keySchema.find((k) => k.keyType === "HASH")?.attributeName;
  const sk = table?.keySchema.find((k) => k.keyType === "RANGE")?.attributeName;

  const run = useCallback(
    async (body: { mode: ReadMode; query?: QueryRequest; scan?: ScanRequest }, append?: boolean) => {
      if (!table) return;
      setLoading(true);
      setError(null);
      try {
        let page: ReadPage;
        if (body.mode === "scan" && body.scan) {
          const scan = { ...body.scan };
          if (append && metrics?.lastEvaluatedKey) {
            scan.exclusiveStartKey = metrics.lastEvaluatedKey;
          }
          page = await scanTable(connection, tableName, scan);
        } else if (body.query) {
          const query = { ...body.query };
          if (append && metrics?.lastEvaluatedKey) {
            query.exclusiveStartKey = metrics.lastEvaluatedKey;
          }
          page = await queryTable(connection, tableName, query);
        } else {
          return;
        }
        lastRequest.current = body;
        setMetrics(page);
        setItems((prev) => (append ? [...prev, ...page.items] : page.items));
      } catch (e) {
        setError(e instanceof Error ? e.message : String(e));
        if (!append) {
          setItems([]);
          setMetrics(undefined);
        }
      } finally {
        setLoading(false);
      }
    },
    [connection, table, tableName, metrics?.lastEvaluatedKey],
  );

  function loadMore() {
    if (lastRequest.current) {
      run(lastRequest.current, true);
    }
  }

  if (loadingMeta || !table) {
    return <div className="empty-state">Loading table metadata…</div>;
  }

  return (
    <div className="workspace">
      <WorkspaceHeader view={view} onView={setView} tableName={tableName} />
      {view === "overview" ? (
        <TableOverview table={table} loading={false} />
      ) : (
        <>
          <QueryScanBuilder
            table={table}
            mode={mode}
            onModeChange={setMode}
            onRun={(body) => run(body, false)}
            loading={loading}
            lastMetrics={metrics}
            onLoadMore={loadMore}
            hasMore={Boolean(metrics?.lastEvaluatedKey)}
          />
          {error && <div className="alert error">{error}</div>}
          {items.length > 0 ? (
            <DataGrid
              items={items}
              pkName={pk}
              skName={sk}
              ttlAttribute={table.ttl?.enabled ? table.ttl.attributeName : undefined}
              onRowClick={(item) => setInspectorItem(item)}
            />
          ) : (
            !loading && (
              <div className="empty-state">
                Run a query or scan to load items. For keyed access, fill in the partition key and choose
                Query.
              </div>
            )
          )}
        </>
      )}
      <ItemInspector item={inspectorItem} onClose={() => setInspectorItem(null)} />
    </div>
  );
}

function WorkspaceHeader({
  view,
  onView,
  tableName,
}: {
  view: "data" | "overview";
  onView: (v: "data" | "overview") => void;
  tableName: string;
}) {
  return (
    <header className="workspace-header">
      <h2>{tableName}</h2>
      <div className="tabs sub-tabs">
        <button
          type="button"
          className={view === "data" ? "active" : ""}
          onClick={() => onView("data")}
        >
          Data
        </button>
        <button
          type="button"
          className={view === "overview" ? "active" : ""}
          onClick={() => onView("overview")}
        >
          Overview
        </button>
      </div>
    </header>
  );
}