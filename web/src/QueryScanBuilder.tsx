import { useMemo, useState } from "react";
import { buildScalarAttr } from "./dynamoJson";
import type {
  AttrJSON,
  FilterOperator,
  FilterRule,
  IndexDescription,
  QueryRequest,
  ReadPage,
  ScanRequest,
  SortKeyOperator,
  TableDescription,
} from "./types";

import { SavedQueriesBar } from "./SavedQueriesBar";
import type { SavedQuery } from "./savedQueriesStorage";
import type { ReadMode } from "./ReadModeTabs";

export type { ReadMode };

interface Props {
  table: TableDescription;
  tableName: string;
  mode: ReadMode;
  onRun: (body: { mode: ReadMode; query?: QueryRequest; scan?: ScanRequest }) => void;
  loading: boolean;
  onCancel?: () => void;
  lastMetrics?: ReadPage;
  onLoadMore?: () => void;
  hasMore: boolean;
}

type IndexOption = {
  id: string;
  label: string;
  keySchema: IndexDescription["keySchema"];
};

const FILTER_OPS: FilterOperator[] = [
  "=",
  "!=",
  "<",
  "<=",
  ">",
  ">=",
  "contains",
  "begins_with",
  "attribute_exists",
  "attribute_not_exists",
];

const SK_OPS: SortKeyOperator[] = ["=", "<", "<=", ">", ">=", "begins_with", "between"];

export function QueryScanBuilder({
  table,
  tableName,
  mode,
  onRun,
  loading,
  onCancel,
  lastMetrics,
  onLoadMore,
  hasMore,
}: Props) {
  const indexes = useMemo<IndexOption[]>(() => {
    const base: IndexOption = {
      id: "",
      label: "Base table",
      keySchema: table.keySchema,
    };
    const gsis = (table.globalSecondaryIndexes ?? []).map((g) => ({
      id: g.indexName,
      label: `GSI · ${g.indexName}`,
      keySchema: g.keySchema,
    }));
    const lsis = (table.localSecondaryIndexes ?? []).map((l) => ({
      id: l.indexName,
      label: `LSI · ${l.indexName}`,
      keySchema: l.keySchema,
    }));
    return [base, ...gsis, ...lsis];
  }, [table]);

  const [indexId, setIndexId] = useState("");
  const selectedIndex = indexes.find((i) => i.id === indexId) ?? indexes[0];
  const pk = selectedIndex.keySchema.find((k) => k.keyType === "HASH");
  const sk = selectedIndex.keySchema.find((k) => k.keyType === "RANGE");

  const attrType = (name?: string) =>
    table.attributeDefinitions.find((a) => a.attributeName === name)?.attributeType ?? "S";

  const [pkValue, setPkValue] = useState("");
  const [pkType, setPkType] = useState("S");
  const [skOp, setSkOp] = useState<SortKeyOperator>("=");
  const [skValue, setSkValue] = useState("");
  const [skValueTo, setSkValueTo] = useState("");
  const [skType, setSkType] = useState("S");
  const [scanForward, setScanForward] = useState(true);
  const [limit, setLimit] = useState(50);
  const [filters, setFilters] = useState<FilterRule[]>([]);

  function addFilter() {
    setFilters((f) => [...f, { attribute: "", operator: "=", value: { S: "" } }]);
  }

  function buildFilters(): FilterRule[] {
    return filters.filter((f) => f.attribute.trim() !== "");
  }

  const [lastQuery, setLastQuery] = useState<QueryRequest | undefined>();
  const [lastScan, setLastScan] = useState<ScanRequest | undefined>();

  function handleRun() {
    if (mode === "scan") {
      const scan: ScanRequest = {
        indexName: indexId || undefined,
        filters: buildFilters(),
        limit,
      };
      setLastScan(scan);
      onRun({ mode: "scan", scan });
      return;
    }
    if (!pk?.attributeName || !pkValue.trim()) return;
    const query: QueryRequest = {
      indexName: indexId || undefined,
      key: {
        partitionKeyAttribute: pk.attributeName,
        partitionKeyValue: buildScalarAttr(pkType, pkValue),
      },
      filters: buildFilters(),
      scanIndexForward: scanForward,
      limit,
    };
    if (sk?.attributeName && skValue.trim() && skOp !== "between") {
      query.key.sortKey = {
        attribute: sk.attributeName,
        operator: skOp,
        value: buildScalarAttr(skType, skValue),
      };
    }
    if (sk?.attributeName && skOp === "between" && skValue.trim() && skValueTo.trim()) {
      query.key.sortKey = {
        attribute: sk.attributeName,
        operator: "between",
        value: buildScalarAttr(skType, skValue),
        valueTo: buildScalarAttr(skType, skValueTo),
      };
    }
    setLastQuery(query);
    onRun({ mode: "query", query });
  }

  function loadSaved(q: SavedQuery) {
    if (q.kind === "scan" && q.scan) {
      onRun({ mode: "scan", scan: q.scan });
      return;
    }
    if (q.kind === "query" && q.query) {
      onRun({ mode: "query", query: q.query });
    }
  }

  const scannedVsReturned =
    lastMetrics && lastMetrics.scannedCount > lastMetrics.count ? (
      <span className="metric-warn">
        Scanned {lastMetrics.scannedCount} → returned {lastMetrics.count}
      </span>
    ) : null;

  const canSave = mode === "scan" ? Boolean(lastScan) : Boolean(lastQuery);

  return (
    <section className="builder-panel">
      <SavedQueriesBar
        tableName={tableName}
        kind={mode === "scan" ? "scan" : "query"}
        canSave={canSave}
        currentQuery={lastQuery}
        currentScan={lastScan}
        onLoad={loadSaved}
      />
      {mode === "scan" && (
        <div className="alert scan-warning">
          Scan reads every item in the index segment (up to your limit). It can consume many RCUs
          and throttle busy tables—prefer Query when you have a partition key.
        </div>
      )}

      <div className="field-row">
        <label className="field compact">
          <span>Index</span>
          <select
            value={indexId}
            onChange={(e) => {
              setIndexId(e.target.value);
              const idx = indexes.find((i) => i.id === e.target.value) ?? indexes[0];
              const pkEl = idx.keySchema.find((k) => k.keyType === "HASH");
              setPkType(attrType(pkEl?.attributeName));
              const skEl = idx.keySchema.find((k) => k.keyType === "RANGE");
              setSkType(attrType(skEl?.attributeName));
            }}
          >
            {indexes.map((i) => (
              <option key={i.id || "base"} value={i.id}>
                {i.label}
              </option>
            ))}
          </select>
        </label>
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
        {mode === "query" && (
          <label className="toggle compact">
            <input
              type="checkbox"
              checked={scanForward}
              onChange={(e) => setScanForward(e.target.checked)}
            />
            Sort ascending (ScanIndexForward)
          </label>
        )}
      </div>

      {mode === "query" && pk && (
        <KeyInputs
          pkLabel={`${pk.attributeName} (${attrType(pk.attributeName)})`}
          pkValue={pkValue}
          pkType={pkType}
          onPkValue={setPkValue}
          sk={sk}
          skType={skType}
          skOp={skOp}
          skValue={skValue}
          skValueTo={skValueTo}
          onSkOp={setSkOp}
          onSkValue={setSkValue}
          onSkValueTo={setSkValueTo}
        />
      )}

      <FilterBuilder filters={filters} onChange={setFilters} onAdd={addFilter} />

      <div style={{ marginTop: 12, display: "flex", gap: 8 }}>
        <button type="button" className="btn btn-primary" disabled={loading} onClick={handleRun}>
          {loading ? "Running…" : "Run"}
        </button>
        {loading && onCancel && (
          <button type="button" className="btn" onClick={onCancel}>
            Cancel
          </button>
        )}
      </div>

      {lastMetrics && (
        <div className="metrics-bar">
          <span>Returned {lastMetrics.count}</span>
          <span>Scanned {lastMetrics.scannedCount}</span>
          {scannedVsReturned}
          <span>
            RCU{" "}
            {lastMetrics.consumedCapacity?.readCapacityUnits?.toFixed(2) ??
              lastMetrics.consumedCapacity?.capacityUnits?.toFixed(2) ??
              "—"}
          </span>
          <span>{lastMetrics.durationMs} ms</span>
          {hasMore && onLoadMore && (
            <button type="button" className="btn btn-primary" disabled={loading} onClick={onLoadMore}>
              Load more
            </button>
          )}
        </div>
      )}
    </section>
  );
}

function FilterBuilder({
  filters,
  onChange,
  onAdd,
}: {
  filters: FilterRule[];
  onChange: (f: FilterRule[]) => void;
  onAdd: () => void;
}) {
  return (
    <div className="filter-builder">
      <div className="filter-builder-head">
        <strong>Filters</strong>
        <button type="button" className="btn btn-ghost" onClick={onAdd}>
          + Add filter
        </button>
      </div>
      {filters.length === 0 && (
        <p style={{ color: "var(--text-muted)", fontSize: 12, margin: "4px 0" }}>
          Optional filter expressions (applied after key condition).
        </p>
      )}
      {filters.map((rule, i) => (
        <div key={i} className="filter-row">
          <input
            className="search-input"
            placeholder="Attribute"
            value={rule.attribute}
            onChange={(e) => {
              const next = [...filters];
              next[i] = { ...rule, attribute: e.target.value };
              onChange(next);
            }}
          />
          <select
            value={rule.operator}
            onChange={(e) => {
              const next = [...filters];
              next[i] = { ...rule, operator: e.target.value as FilterOperator };
              onChange(next);
            }}
          >
            {FILTER_OPS.map((op) => (
              <option key={op} value={op}>
                {op}
              </option>
            ))}
          </select>
          {!rule.operator.startsWith("attribute_") && (
            <>
              <select
                value={filterValueType(rule.value)}
                onChange={(e) => {
                  const next = [...filters];
                  next[i] = {
                    ...rule,
                    value: buildScalarAttr(e.target.value, filterValueRaw(rule.value)),
                  };
                  onChange(next);
                }}
              >
                {["S", "N", "BOOL"].map((t) => (
                  <option key={t} value={t}>
                    {t}
                  </option>
                ))}
              </select>
              <input
                className="search-input"
                placeholder="Value"
                value={filterValueRaw(rule.value)}
                onChange={(e) => {
                  const next = [...filters];
                  next[i] = {
                    ...rule,
                    value: buildScalarAttr(filterValueType(rule.value), e.target.value),
                  };
                  onChange(next);
                }}
              />
            </>
          )}
          <button
            type="button"
            className="btn btn-ghost"
            onClick={() => onChange(filters.filter((_, j) => j !== i))}
          >
            ×
          </button>
        </div>
      ))}
    </div>
  );
}

function filterValueType(v?: AttrJSON): string {
  if (!v) return "S";
  if ("N" in v) return "N";
  if ("BOOL" in v) return "BOOL";
  return "S";
}

function filterValueRaw(v?: AttrJSON): string {
  if (!v) return "";
  if ("S" in v) return String(v.S);
  if ("N" in v) return String(v.N);
  if ("BOOL" in v) return v.BOOL ? "true" : "false";
  return "";
}

function KeyInputs({
  pkLabel,
  pkValue,
  pkType,
  onPkValue,
  sk,
  skType,
  skOp,
  skValue,
  skValueTo,
  onSkOp,
  onSkValue,
  onSkValueTo,
}: {
  pkLabel: string;
  pkValue: string;
  pkType: string;
  onPkValue: (v: string) => void;
  sk?: { attributeName: string; keyType: string };
  skType: string;
  skOp: SortKeyOperator;
  skValue: string;
  skValueTo: string;
  onSkOp: (o: SortKeyOperator) => void;
  onSkValue: (v: string) => void;
  onSkValueTo: (v: string) => void;
}) {
  return (
    <div className="key-inputs">
      <label className="field">
        <span>{pkLabel} *</span>
        <input className="search-input" value={pkValue} onChange={(e) => onPkValue(e.target.value)} />
        <span className="type-hint">type {pkType}</span>
      </label>
      {sk && (
        <div className="sk-block">
          <label className="field">
            <span>
              {sk.attributeName} (sort, {skType})
            </span>
            <select value={skOp} onChange={(e) => onSkOp(e.target.value as SortKeyOperator)}>
              {SK_OPS.map((op) => (
                <option key={op} value={op}>
                  {op}
                </option>
              ))}
            </select>
          </label>
          <input
            className="search-input"
            value={skValue}
            onChange={(e) => onSkValue(e.target.value)}
            placeholder="Sort key value"
          />
          {skOp === "between" && (
            <input
              className="search-input"
              value={skValueTo}
              onChange={(e) => onSkValueTo(e.target.value)}
              placeholder="Sort key upper bound"
            />
          )}
        </div>
      )}
    </div>
  );
}