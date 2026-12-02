import { useCallback, useEffect, useMemo, useState } from "react";

import { ConnectionDrawer } from "./ConnectionDrawer";
import { TableWorkspace } from "./TableWorkspace";
import { WorkspaceTabBar } from "./WorkspaceTabBar";
import { describeTable, listTables, seedLocalSample, SSOAuthError } from "./api";
import { environmentLabel, resolveEnvironment } from "./environment";
import {
  connectionFromPreferences,
  loadPreferences,
  preferencesFromConnection,
  savePreferences,
} from "./preferences";
import {
  loadWorkspaceTabNames,
  saveWorkspaceTabNames,
  tabsFromStoredNames,
  type WorkspaceTab,
} from "./workspaceStorage";
import type { ConnectionSpec, ConnectionTestResult, TableDescription } from "./types";

async function loadDefaults(): Promise<{ localEndpoint?: string; region?: string }> {
  try {
    const res = await fetch("/api/defaults");
    if (!res.ok) return {};
    return res.json();
  } catch {
    return {};
  }
}

function isLocalConnection(c: ConnectionSpec) {
  return c.mode === "local" || Boolean(c.endpointUrl);
}

const defaultConnection: ConnectionSpec = {
  mode: "local",
  region: "us-east-1",
  endpointUrl: "http://localhost:8000",
};

export default function App() {
  const [drawerOpen, setDrawerOpen] = useState(true);
  const [connected, setConnected] = useState(false);
  const [connection, setConnection] = useState<ConnectionSpec>(() => {
    const prefs = loadPreferences();
    return connectionFromPreferences(prefs, defaultConnection);
  });
  const [readOnly, setReadOnly] = useState(() => loadPreferences().readOnly ?? true);

  useEffect(() => {
    loadDefaults().then((d) => {
      setConnection((c) => {
        const prefs = loadPreferences();
        const base = connectionFromPreferences(prefs, c);
        if (d.localEndpoint && !prefs.endpointUrl) {
          return {
            ...base,
            mode: "local",
            endpointUrl: d.localEndpoint,
            region: d.region ?? base.region,
          };
        }
        return base;
      });
    });
  }, []);

  const [testInfo, setTestInfo] = useState<ConnectionTestResult | null>(null);
  const [customRegion, setCustomRegion] = useState("");
  const [tables, setTables] = useState<string[]>([]);
  const [filter, setFilter] = useState("");
  const [tabs, setTabs] = useState<WorkspaceTab[]>([]);
  const [activeTabId, setActiveTabId] = useState<string | null>(null);
  const [overviews, setOverviews] = useState<Record<string, TableDescription | null>>({});
  const [loadingOverview, setLoadingOverview] = useState<Record<string, boolean>>({});
  const [loadingTables, setLoadingTables] = useState(false);
  const [listError, setListError] = useState<string | null>(null);
  const [ssoHintProfile, setSsoHintProfile] = useState<string | undefined>();
  const [seeding, setSeeding] = useState(false);
  const [seedMessage, setSeedMessage] = useState<string | null>(null);

  const activeRegion = customRegion || connection.region;

  const connectionWithRegion = useMemo(
    () => ({ ...connection, region: activeRegion, readOnly }),
    [connection, activeRegion, readOnly],
  );

  const activeTab = tabs.find((t) => t.id === activeTabId) ?? null;

  const environment = useMemo(
    () => resolveEnvironment(connectionWithRegion, activeTab?.tableName),
    [connectionWithRegion, activeTab?.tableName],
  );

  const persistPrefs = useCallback(
    (spec: ConnectionSpec, ro: boolean) => {
      savePreferences(preferencesFromConnection(spec, ro));
    },
    [],
  );

  useEffect(() => {
    persistPrefs(connection, readOnly);
  }, [connection.mode, connection.profile, connection.region, connection.endpointUrl, readOnly, persistPrefs]);

  const persistTabs = useCallback((next: WorkspaceTab[]) => {
    saveWorkspaceTabNames(next.map((t) => t.tableName));
  }, []);

  const openTable = useCallback(
    (tableName: string, opts?: { newTab?: boolean }) => {
      if (!connected) return;
      if (!opts?.newTab) {
        const existing = tabs.find((t) => t.tableName === tableName);
        if (existing) {
          setActiveTabId(existing.id);
          return;
        }
      }
      const tab: WorkspaceTab = { id: crypto.randomUUID(), tableName };
      setTabs((prev) => {
        const next = [...prev, tab];
        persistTabs(next);
        return next;
      });
      setActiveTabId(tab.id);
    },
    [connected, tabs, persistTabs],
  );

  const closeTab = useCallback(
    (id: string) => {
      setTabs((prev) => {
        const next = prev.filter((t) => t.id !== id);
        persistTabs(next);
        setActiveTabId((current) => {
          if (current !== id) return current;
          return next.length ? next[next.length - 1].id : null;
        });
        return next;
      });
    },
    [persistTabs],
  );

  const loadTables = useCallback(async () => {
    if (!connected) return;
    setLoadingTables(true);
    setListError(null);
    try {
      const page = await listTables(connectionWithRegion);
      setTables(page.tableNames);
      setSsoHintProfile(undefined);
    } catch (e) {
      if (e instanceof SSOAuthError) {
        setListError(`${e.message} — open Connection to sign in with AWS SSO.`);
        setSsoHintProfile(e.profile ?? connectionWithRegion.profile);
        setDrawerOpen(true);
      } else {
        setListError(e instanceof Error ? e.message : String(e));
      }
      setTables([]);
    } finally {
      setLoadingTables(false);
    }
  }, [connected, connectionWithRegion]);

  useEffect(() => {
    loadTables();
  }, [loadTables]);

  useEffect(() => {
    if (!connected) return;
    const stored = loadWorkspaceTabNames();
    if (stored.length > 0) {
      const restored = tabsFromStoredNames(stored);
      setTabs(restored);
      setActiveTabId(restored[0]?.id ?? null);
    }
  }, [connected]);

  useEffect(() => {
    if (!connected) return;
    for (const tab of tabs) {
      if (tab.tableName in overviews || loadingOverview[tab.tableName]) continue;
      setLoadingOverview((m) => ({ ...m, [tab.tableName]: true }));
      describeTable(connectionWithRegion, tab.tableName)
        .then((d) => setOverviews((o) => ({ ...o, [tab.tableName]: d })))
        .catch(() => setOverviews((o) => ({ ...o, [tab.tableName]: null })))
        .finally(() => setLoadingOverview((m) => ({ ...m, [tab.tableName]: false })));
    }
  }, [tabs, connected, connectionWithRegion, overviews, loadingOverview]); // overviews gate one fetch per table

  function handleConnect(spec: ConnectionSpec, test: ConnectionTestResult | null) {
    setConnection(spec);
    setTestInfo(test);
    setConnected(true);
    const ro = loadPreferences().readOnly ?? !isLocalConnection(spec);
    setReadOnly(ro);
    persistPrefs(spec, ro);
    setDrawerOpen(false);
    setTabs([]);
    setActiveTabId(null);
    setOverviews({});
    saveWorkspaceTabNames([]);
  }

  async function handleSeed() {
    setSeeding(true);
    setSeedMessage(null);
    try {
      const res = await seedLocalSample(connectionWithRegion);
      setSeedMessage(
        res.createdTable
          ? `Created ${res.tableName} and seeded ${res.itemsSeeded} items.`
          : `Seeded ${res.itemsSeeded} items into ${res.tableName}.`,
      );
      await loadTables();
      openTable(res.tableName);
    } catch (e) {
      setSeedMessage(e instanceof Error ? e.message : String(e));
    } finally {
      setSeeding(false);
    }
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
            onChange={(e) => {
              setReadOnly(e.target.checked);
              persistPrefs(connection, e.target.checked);
            }}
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
        {local && connected && (
          <button type="button" className="btn" disabled={seeding} onClick={handleSeed}>
            {seeding ? "Seeding…" : "Seed sample table"}
          </button>
        )}
        <button type="button" className="btn" onClick={() => loadTables()} disabled={!connected}>
          Refresh tables
        </button>
        <button type="button" className="btn btn-primary" onClick={() => setDrawerOpen(true)}>
          Connection
        </button>
      </header>

      {connected && (
        <div className={`env-banner env-${environment}`} role="status">
          Environment: {environmentLabel(environment)}
        </div>
      )}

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
          {local && connected && (
            <div className="sidebar-actions">
              <button type="button" className="btn btn-primary" disabled={seeding} onClick={handleSeed}>
                Seed sample table
              </button>
            </div>
          )}
          {seedMessage && (
            <p style={{ padding: "0 12px", fontSize: 12, color: "var(--text-muted)" }}>{seedMessage}</p>
          )}
          {listError && (
            <p style={{ color: "var(--danger)", padding: "0 12px", fontSize: 12 }}>{listError}</p>
          )}
          {loadingTables && <p style={{ padding: "8px 12px", color: "var(--text-muted)" }}>Loading…</p>}
          <ul className="table-list">
            {filtered.map((name) => (
              <li key={name}>
                <button
                  type="button"
                  className={activeTab?.tableName === name ? "active" : ""}
                  onClick={(e) => openTable(name, { newTab: e.metaKey || e.ctrlKey })}
                  title="Click to focus tab · Ctrl/Cmd+click opens another tab"
                >
                  {name}
                </button>
              </li>
            ))}
          </ul>
        </aside>
        <main className="content workspace-content">
          <WorkspaceTabBar
            tabs={tabs}
            activeId={activeTabId}
            onSelect={setActiveTabId}
            onClose={closeTab}
          />
          {!connected ? (
            <div className="empty-state">
              Connect to DynamoDB Local, LocalStack, or an AWS profile to list tables.
            </div>
          ) : tabs.length === 0 ? (
            <div className="empty-state">
              Select a table from the sidebar (Ctrl/Cmd+click for a second tab on the same table).
              {local && (
                <p style={{ marginTop: 16 }}>
                  <button type="button" className="btn btn-primary" disabled={seeding} onClick={handleSeed}>
                    Seed sample table
                  </button>
                </p>
              )}
            </div>
          ) : (
            tabs.map((tab) => (
              <div
                key={tab.id}
                className="workspace-panel"
                hidden={tab.id !== activeTabId}
                aria-hidden={tab.id !== activeTabId}
              >
                <TableWorkspace
                  tableName={tab.tableName}
                  table={overviews[tab.tableName] ?? undefined}
                  loadingMeta={
                    Boolean(loadingOverview[tab.tableName]) || !(tab.tableName in overviews)
                  }
                  connection={connectionWithRegion}
                  readOnly={readOnly}
                  localConnection={local}
                />
              </div>
            ))
          )}
        </main>
      </div>

      <ConnectionDrawer
        open={drawerOpen}
        onClose={() => setDrawerOpen(false)}
        connection={connection}
        onConnect={handleConnect}
        ssoProfileHint={ssoHintProfile}
      />
    </div>
  );
}
