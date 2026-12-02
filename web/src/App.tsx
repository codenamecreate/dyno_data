import { useCallback, useEffect, useMemo, useState } from "react";

async function loadDefaults(): Promise<{ localEndpoint?: string; region?: string }> {
  try {
    const res = await fetch("/api/defaults");
    if (!res.ok) return {};
    return res.json();
  } catch {
    return {};
  }
}
import { ConnectionDrawer } from "./ConnectionDrawer";
import { TableOverview } from "./TableOverview";
import { describeTable, listTables } from "./api";
import type { ConnectionSpec, ConnectionTestResult, TableDescription } from "./types";

function isLocalConnection(c: ConnectionSpec) {
  return c.mode === "local" || Boolean(c.endpointUrl);
}

export default function App() {
  const [drawerOpen, setDrawerOpen] = useState(true);
  const [connected, setConnected] = useState(false);
  const [connection, setConnection] = useState<ConnectionSpec>({
    mode: "local",
    region: "us-east-1",
    endpointUrl: "http://localhost:8000",
  });

  useEffect(() => {
    loadDefaults().then((d) => {
      if (d.localEndpoint) {
        setConnection((c) => ({
          ...c,
          mode: "local",
          endpointUrl: d.localEndpoint,
          region: d.region ?? c.region,
        }));
      }
    });
  }, []);
  const [testInfo, setTestInfo] = useState<ConnectionTestResult | null>(null);
  const [readOnly, setReadOnly] = useState(true);
  const [customRegion, setCustomRegion] = useState("");
  const [tables, setTables] = useState<string[]>([]);
  const [filter, setFilter] = useState("");
  const [selected, setSelected] = useState<string | null>(null);
  const [overview, setOverview] = useState<TableDescription | undefined>();
  const [loadingTables, setLoadingTables] = useState(false);
  const [loadingOverview, setLoadingOverview] = useState(false);
  const [listError, setListError] = useState<string | null>(null);

  const activeRegion = customRegion || connection.region;

  const connectionWithRegion = useMemo(
    () => ({ ...connection, region: activeRegion }),
    [connection, activeRegion],
  );

  const loadTables = useCallback(async () => {
    if (!connected) return;
    setLoadingTables(true);
    setListError(null);
    try {
      const page = await listTables(connectionWithRegion);
      setTables(page.tableNames);
    } catch (e) {
      setListError(e instanceof Error ? e.message : String(e));
      setTables([]);
    } finally {
      setLoadingTables(false);
    }
  }, [connected, connectionWithRegion]);

  useEffect(() => {
    loadTables();
  }, [loadTables]);

  useEffect(() => {
    if (!selected || !connected) {
      setOverview(undefined);
      return;
    }
    let cancelled = false;
    setLoadingOverview(true);
    describeTable(connectionWithRegion, selected)
      .then((d) => {
        if (!cancelled) setOverview(d);
      })
      .catch(() => {
        if (!cancelled) setOverview(undefined);
      })
      .finally(() => {
        if (!cancelled) setLoadingOverview(false);
      });
    return () => {
      cancelled = true;
    };
  }, [selected, connected, connectionWithRegion]);

  function handleConnect(spec: ConnectionSpec, test: ConnectionTestResult | null) {
    setConnection(spec);
    setTestInfo(test);
    setConnected(true);
    setReadOnly(!isLocalConnection(spec));
    setDrawerOpen(false);
    setSelected(null);
  }

  const filtered = useMemo(() => {
    const q = filter.trim().toLowerCase();
    if (!q) return tables;
    return tables.filter((t) => t.toLowerCase().includes(q));
  }, [tables, filter]);

  const local = isLocalConnection(connection);

  return (
    <div className="app-shell">
      <header className="top-bar">
        <span className="logo">dyno_data</span>
        <span
          className={`badge ${!connected ? "disconnected" : local ? "local" : "aws"}`}
        >
          {connected
            ? local
              ? "Local"
              : testInfo?.accountId
                ? `AWS · ${testInfo.accountId}`
                : "AWS"
            : "Not connected"}
        </span>

        <label className="toggle" htmlFor="ro">
          <input
            id="ro"
            type="checkbox"
            checked={readOnly}
            onChange={(e) => setReadOnly(e.target.checked)}
          />
          Read-only lock
        </label>

        <select
          className="region-select"
          value={customRegion || connection.region}
          onChange={(e) => {
            const v = e.target.value;
            if (v === "__custom__") return;
            setCustomRegion("");
            setConnection((c) => ({ ...c, region: v }));
          }}
        >
          {[
            "us-east-1",
            "us-east-2",
            "us-west-1",
            "us-west-2",
            "eu-west-1",
            "eu-central-1",
            "ap-southeast-1",
            "ap-northeast-1",
          ].map((r) => (
            <option key={r} value={r}>
              {r}
            </option>
          ))}
        </select>
        <input
          className="search-input"
          style={{ width: 140 }}
          placeholder="Custom region"
          value={customRegion}
          onChange={(e) => setCustomRegion(e.target.value)}
        />

        <div className="spacer" />
        <button type="button" className="btn" onClick={() => loadTables()} disabled={!connected}>
          Refresh tables
        </button>
        <button type="button" className="btn btn-primary" onClick={() => setDrawerOpen(true)}>
          Connection
        </button>
      </header>

      <div className="main">
        <aside className="sidebar">
          <div className="sidebar-header">
            <input
              className="search-input"
              placeholder="Filter tables…"
              value={filter}
              onChange={(e) => setFilter(e.target.value)}
              disabled={!connected}
            />
          </div>
          {listError && (
            <p style={{ color: "var(--danger)", padding: "0 12px", fontSize: 12 }}>{listError}</p>
          )}
          {loadingTables && <p style={{ padding: "8px 12px", color: "var(--text-muted)" }}>Loading…</p>}
          <ul className="table-list">
            {filtered.map((name) => (
              <li key={name}>
                <button
                  type="button"
                  className={selected === name ? "active" : ""}
                  onClick={() => setSelected(name)}
                >
                  {name}
                </button>
              </li>
            ))}
          </ul>
        </aside>
        <main className="content">
          <TableOverview table={overview} loading={loadingOverview} />
        </main>
      </div>

      <ConnectionDrawer
        open={drawerOpen}
        onClose={() => setDrawerOpen(false)}
        connection={connection}
        onConnect={handleConnect}
      />
    </div>
  );
}