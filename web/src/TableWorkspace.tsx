import { useCallback, useRef, useState } from "react";
import { queryTable, scanTable } from "./api";
import type { ItemJSON } from "./dynamoJson";
import { DataGrid } from "./DataGrid";
import { CreateItemModal } from "./CreateItemModal";
import { ImportModal } from "./ImportModal";
import { ItemInspector } from "./ItemInspector";
import { PartiQLPanel } from "./PartiQLPanel";
import { QueryScanBuilder, type ReadMode } from "./QueryScanBuilder";
import { ReadModeTabs } from "./ReadModeTabs";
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
  readOnly: boolean;
  localConnection: boolean;
}

export function TableWorkspace({
  tableName,
  table,
  loadingMeta,
  connection,
  readOnly,
  localConnection,
}: Props) {
  const [view, setView] = useState<"data" | "overview">("data");
  const [mode, setMode] = useState<ReadMode>("query");
  const [items, setItems] = useState<ItemJSON[]>([]);
  const [metrics, setMetrics] = useState<ReadPage | undefined>();
  const [partiqlToken, setPartiqlToken] = useState<string | undefined>();
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [inspectorItem, setInspectorItem] = useState<ItemJSON | null>(null);
  const [createOpen, setCreateOpen] = useState(false);
  const [cloneSeed, setCloneSeed] = useState<ItemJSON | undefined>();
  const [importOpen, setImportOpen] = useState(false);
  const lastRequest = useRef<{
    mode: ReadMode;
    query?: QueryRequest;
    scan?: ScanRequest;
  } | null>(null);
  const lastScanForExport = useRef<ScanRequest | undefined>();
  const abortRef = useRef<AbortController | null>(null);
  const pk = table?.keySchema.find((k) => k.keyType === "HASH")?.attributeName;
  const sk = table?.keySchema.find((k) => k.keyType === "RANGE")?.attributeName;

  const cancelRun = useCallback(() => {
    abortRef.current?.abort();
    abortRef.current = null;
    setLoading(false);
    setError("Request cancelled.");
  }, []);

  const run = useCallback(
    async (body: { mode: ReadMode; query?: QueryRequest; scan?: ScanRequest }, append?: boolean) => {
      if (!table) return;
      abortRef.current?.abort();
      const ac = new AbortController();
      abortRef.current = ac;
      setLoading(true);
      setError(null);
      try {
        let page: ReadPage;
        if (body.mode === "scan" && body.scan) {
          const scan = { ...body.scan };
          if (append && metrics?.lastEvaluatedKey) {
            scan.exclusiveStartKey = metrics.lastEvaluatedKey;
          }
          lastScanForExport.current = body.scan;
          page = await scanTable(connection, tableName, scan, ac.signal);
        } else if (body.query) {
          const query = { ...body.query };
          if (append && metrics?.lastEvaluatedKey) {
            query.exclusiveStartKey = metrics.lastEvaluatedKey;
          }
          page = await queryTable(connection, tableName, query, ac.signal);
        } else {
          return;
        }
        lastRequest.current = body;
        setPartiqlToken(undefined);
        setMetrics(page);
        setItems((prev) => (append ? [...prev, ...page.items] : page.items));
      } catch (e) {
        if (e instanceof DOMException && e.name === "AbortError") {
          setError("Request cancelled.");
        } else {
          setError(e instanceof Error ? e.message : String(e));
        }
        if (!append) {
          setItems([]);
          setMetrics(undefined);
        }
      } finally {
        if (abortRef.current === ac) {
          abortRef.current = null;
        }
        setLoading(false);
      }
    },
    [connection, table, tableName, metrics?.lastEvaluatedKey],
  );

  const handlePartiqlResult = useCallback((page: ReadPage, token?: string, append?: boolean) => {
    lastRequest.current = { mode: "partiql" };
    lastScanForExport.current = undefined;
    setMetrics(page);
    setPartiqlToken(token);
    setItems((prev) => (append ? [...prev, ...page.items] : page.items));
  }, []);

  function loadMore() {
    if (lastRequest.current && lastRequest.current.mode !== "partiql") {
      run(lastRequest.current, true);
    }
  }

  function refreshData() {
    if (!lastRequest.current) return;
    if (lastRequest.current.mode === "partiql") return;
    run(lastRequest.current, false);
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
          <ReadModeTabs mode={mode} onModeChange={setMode} />
          {mode === "partiql" ? (
            <PartiQLPanel
              tableName={tableName}
              connection={connection}
              readOnly={readOnly}
              onResult={handlePartiqlResult}
              loading={loading}
              setLoading={setLoading}
              setError={setError}
              lastMetrics={metrics}
              nextToken={partiqlToken}
              onCancel={cancelRun}
              abortRef={abortRef}
            />
          ) : (
            <QueryScanBuilder
              table={table}
              tableName={tableName}
              mode={mode}
              onRun={(body) => run(body, false)}
              loading={loading}
              onCancel={cancelRun}
              lastMetrics={metrics}
              onLoadMore={loadMore}
              hasMore={Boolean(metrics?.lastEvaluatedKey)}
            />
          )}
          {error && <div className="alert error">{error}</div>}
          {items.length > 0 ? (
            <DataGrid
              items={items}
              pkName={pk}
              skName={sk}
              ttlAttribute={table.ttl?.enabled ? table.ttl.attributeName : undefined}
              tableName={tableName}
              connection={connection}
              readOnly={readOnly}
              localConnection={localConnection}
              exportScan={lastScanForExport.current}
              onNewItem={() => {
                setCloneSeed(undefined);
                setCreateOpen(true);
              }}
              onImport={() => setImportOpen(true)}
              onCloneItem={(item) => {
                setCloneSeed(structuredClone(item));
                setCreateOpen(true);
              }}
              onRowClick={(item) => setInspectorItem(item)}
              onItemsUpdated={(next) => setItems(next)}
              onBulkDeleted={() => refreshData()}
              onReloadAfterConflict={refreshData}
            />
          ) : (
            !loading && (
              <div className="empty-state">
                Run a query, scan, or PartiQL statement to load items.
              </div>
            )
          )}
        </>
      )}
      <ItemInspector
        item={inspectorItem}
        table={table}
        tableName={tableName}
        connection={connection}
        readOnly={readOnly}
        localConnection={localConnection}
        onClose={() => setInspectorItem(null)}
        onChanged={() => refreshData()}
        onDeleted={() => {
          setInspectorItem(null);
          refreshData();
        }}
        onClone={(source) => {
          setCloneSeed(structuredClone(source));
          setCreateOpen(true);
        }}
      />
      <CreateItemModal
        open={createOpen}
        onClose={() => {
          setCreateOpen(false);
          setCloneSeed(undefined);
        }}
        table={table}
        connection={connection}
        readOnly={readOnly}
        initialItem={cloneSeed}
        onCreated={() => refreshData()}
      />
      <ImportModal
        open={importOpen}
        onClose={() => setImportOpen(false)}
        tableName={tableName}
        connection={connection}
        readOnly={readOnly}
        onImported={() => refreshData()}
      />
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