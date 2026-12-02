import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { ConditionConflictError, batchDeleteItems, updateItem } from "./api";
import {
  attrToDisplay,
  buildScalarAttr,
  discoverColumns,
  formatEpochTooltip,
  isEpochNumberAttr,
  type AttrJSON,
  type ItemJSON,
} from "./dynamoJson";
import { ExportModal } from "./ExportModal";
import {
  buildExpectedValues,
  buildUpdateChanges,
  itemKey,
} from "./itemEdit";
import type { ConnectionSpec, CustomConditionInput, ScanRequest } from "./types";
import { WriteConditionFields } from "./WriteConditionFields";
import {
  loadColumnPrefs,
  mergeColumnOrder,
  saveColumnPrefs,
} from "./workspaceStorage";

interface Props {
  items: ItemJSON[];
  pkName?: string;
  skName?: string;
  ttlAttribute?: string;
  tableName: string;
  connection: ConnectionSpec;
  readOnly: boolean;
  localConnection: boolean;
  onNewItem?: () => void;
  onImport?: () => void;
  onCloneItem?: (item: ItemJSON) => void;
  onRowClick: (item: ItemJSON, index: number) => void;
  onItemsUpdated: (items: ItemJSON[]) => void;
  onBulkDeleted: () => void;
  exportScan?: ScanRequest;
  onReloadAfterConflict?: () => void;
}

type ScalarType = "S" | "N" | "BOOL";

function isScalarEditable(attr: AttrJSON | undefined): attr is AttrJSON {
  if (!attr) return false;
  const t = Object.keys(attr)[0];
  return t === "S" || t === "N" || t === "BOOL";
}

function scalarType(attr: AttrJSON): ScalarType {
  return Object.keys(attr)[0] as ScalarType;
}

export function DataGrid({
  items,
  pkName,
  skName,
  ttlAttribute,
  tableName,
  connection,
  readOnly,
  localConnection,
  onNewItem,
  onImport,
  onCloneItem,
  onRowClick,
  onItemsUpdated,
  onBulkDeleted,
  exportScan,
  onReloadAfterConflict,
}: Props) {
  const pin = useMemo(() => {
    const p: string[] = [];
    if (pkName) p.push(pkName);
    if (skName) p.push(skName);
    return p;
  }, [pkName, skName]);

  const discovered = useMemo(() => discoverColumns(items, pin), [items, pin]);
  const [columnOrder, setColumnOrder] = useState<string[]>([]);
  const [hidden, setHidden] = useState<Set<string>>(() => new Set());
  const [popoverOpen, setPopoverOpen] = useState(false);
  const [dragCol, setDragCol] = useState<string | null>(null);
  const [selected, setSelected] = useState<Set<number>>(() => new Set());
  const [showBulkDelete, setShowBulkDelete] = useState(false);
  const [bulkBusy, setBulkBusy] = useState(false);

  const [draftItems, setDraftItems] = useState<ItemJSON[]>(items);
  useEffect(() => {
    setDraftItems(items);
    setSelected(new Set());
  }, [items]);

  const prefsLoaded = useRef(false);
  useEffect(() => {
    const prefs = loadColumnPrefs(tableName);
    setHidden(new Set(prefs.hidden));
    setColumnOrder(mergeColumnOrder(discovered, pin, prefs.order));
    prefsLoaded.current = true;
  }, [tableName, discovered, pin]);

  useEffect(() => {
    if (!prefsLoaded.current) return;
    saveColumnPrefs(tableName, {
      order: columnOrder.filter((c) => !pin.includes(c)),
      hidden: [...hidden],
    });
  }, [columnOrder, hidden, tableName, pin]);

  const allColumns = useMemo(() => {
    if (columnOrder.length === 0) return discovered;
    return mergeColumnOrder(discovered, pin, columnOrder);
  }, [discovered, pin, columnOrder]);

  const visible = allColumns.filter((c) => !hidden.has(c));

  const dirtyCells = useMemo(() => {
    const cells = new Set<string>();
    draftItems.forEach((row, i) => {
      const orig = items[i];
      if (!orig) return;
      for (const col of Object.keys(row)) {
        if (JSON.stringify(row[col]) !== JSON.stringify(orig[col])) {
          cells.add(`${i}:${col}`);
        }
      }
    });
    return cells;
  }, [draftItems, items]);

  const dirtyRowCount = useMemo(() => {
    const rows = new Set<number>();
    for (const key of dirtyCells) {
      const [ri] = key.split(":");
      rows.add(Number(ri));
    }
    return rows.size;
  }, [dirtyCells]);

  const [editing, setEditing] = useState<{ row: number; col: string } | null>(null);
  const [editValue, setEditValue] = useState("");
  const [showReview, setShowReview] = useState(false);
  const [saving, setSaving] = useState(false);
  const [gridError, setGridError] = useState<string | null>(null);
  const [conflict, setConflict] = useState<string | null>(null);
  const [guardEdits, setGuardEdits] = useState(true);
  const [customCondition, setCustomCondition] = useState<CustomConditionInput | undefined>();
  const [exportOpen, setExportOpen] = useState(false);

  const lockedKeys = useMemo(() => pin, [pin]);

  const toggleRow = (index: number) => {
    setSelected((prev) => {
      const next = new Set(prev);
      if (next.has(index)) next.delete(index);
      else next.add(index);
      return next;
    });
  };

  const allPageSelected = items.length > 0 && selected.size === items.length;

  const toggleAllPage = () => {
    if (allPageSelected) setSelected(new Set());
    else setSelected(new Set(items.map((_, i) => i)));
  };

  const commitStaging = useCallback(async () => {
    if (readOnly || !pkName) return;
    setSaving(true);
    setGridError(null);
    try {
      const next = [...items];
      for (let i = 0; i < draftItems.length; i++) {
        const before = items[i];
        const after = draftItems[i];
        if (!before || JSON.stringify(before) === JSON.stringify(after)) continue;
        const changes = buildUpdateChanges(before, after, lockedKeys);
        const condition =
          guardEdits || customCondition?.conditionExpression
            ? {
                expectedValues: guardEdits
                  ? buildExpectedValues(before, after, lockedKeys)
                  : undefined,
                custom: customCondition?.conditionExpression?.trim()
                  ? customCondition
                  : undefined,
              }
            : undefined;
        const res = await updateItem(connection, tableName, {
          key: itemKey(before, pkName, skName),
          changes,
          condition,
        });
        next[i] = res.item ?? after;
      }
      onItemsUpdated(next);
      setDraftItems(next);
      setShowReview(false);
      setConflict(null);
    } catch (e) {
      if (e instanceof ConditionConflictError) {
        setConflict(e.message);
        setGridError(null);
      } else {
        setGridError(e instanceof Error ? e.message : String(e));
      }
    } finally {
      setSaving(false);
    }
  }, [
    readOnly,
    pkName,
    skName,
    items,
    draftItems,
    dirtyCells.size,
    lockedKeys,
    connection,
    tableName,
    onItemsUpdated,
    guardEdits,
    customCondition,
  ]);

  const discardStaging = () => {
    setDraftItems(items);
    setShowReview(false);
    setGridError(null);
  };

  useEffect(() => {
    function onKey(e: KeyboardEvent) {
      if ((e.metaKey || e.ctrlKey) && e.key === "s" && dirtyRowCount > 0 && !readOnly) {
        e.preventDefault();
        void commitStaging();
      }
    }
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [commitStaging, dirtyRowCount, readOnly]);

  function startEdit(row: number, col: string, attr: AttrJSON) {
    if (readOnly || pin.includes(col)) return;
    if (!isScalarEditable(attr)) return;
    setEditing({ row, col });
    const t = scalarType(attr);
    if (t === "BOOL") setEditValue(attr.BOOL ? "true" : "false");
    else if (t === "N") setEditValue(String(attr.N));
    else setEditValue(String(attr.S));
  }

  function applyEdit() {
    if (!editing) return;
    const { row, col } = editing;
    const attr = draftItems[row]?.[col];
    const t = attr && isScalarEditable(attr) ? scalarType(attr) : "S";
    const updated = buildScalarAttr(t, editValue);
    setDraftItems((prev) => {
      const copy = prev.map((it) => ({ ...it }));
      copy[row] = { ...copy[row], [col]: updated };
      return copy;
    });
    setEditing(null);
  }

  function moveColumn(col: string, dir: -1 | 1) {
    if (pin.includes(col)) return;
    setColumnOrder((order) => {
      const cols = order.length ? [...order] : allColumns.filter((c) => !pin.includes(c));
      const idx = cols.indexOf(col);
      if (idx < 0) return order;
      const swap = idx + dir;
      if (swap < 0 || swap >= cols.length) return order;
      const next = [...cols];
      [next[idx], next[swap]] = [next[swap], next[idx]];
      return next;
    });
  }

  function onDragStart(col: string) {
    if (pin.includes(col)) return;
    setDragCol(col);
  }

  function onDrop(target: string) {
    if (!dragCol || dragCol === target || pin.includes(target)) return;
    setColumnOrder((order) => {
      const cols = order.length ? [...order] : allColumns.filter((c) => !pin.includes(c));
      const from = cols.indexOf(dragCol);
      const to = cols.indexOf(target);
      if (from < 0 || to < 0) return order;
      const next = cols.filter((c) => c !== dragCol);
      next.splice(to, 0, dragCol);
      return next;
    });
    setDragCol(null);
  }

  async function runBulkDelete() {
    if (!pkName || selected.size === 0) return;
    setBulkBusy(true);
    try {
      const keys = [...selected].map((i) => itemKey(items[i], pkName, skName));
      await batchDeleteItems(connection, tableName, { keys });
      setShowBulkDelete(false);
      setSelected(new Set());
      onBulkDeleted();
    } finally {
      setBulkBusy(false);
    }
  }

  return (
    <div className="grid-wrap">
      {dirtyRowCount > 0 && !readOnly && (
        <div className="staged-bar">
          <span>
            {dirtyRowCount} unsaved change{dirtyRowCount === 1 ? "" : "s"}
          </span>
          <button type="button" className="btn" onClick={() => setShowReview(true)}>
            Review &amp; Save
          </button>
          <button type="button" className="btn btn-ghost" onClick={discardStaging}>
            Discard
          </button>
        </div>
      )}
      {selected.size > 0 && (
        <div className="bulk-bar">
          <span>{selected.size} selected</span>
          <button
            type="button"
            className="btn btn-danger"
            disabled={readOnly}
            onClick={() => setShowBulkDelete(true)}
          >
            Delete {selected.size} selected
          </button>
        </div>
      )}
      {conflict && (
        <div className="alert error conflict-banner">
          {conflict}
          <button type="button" className="btn btn-ghost" onClick={() => onReloadAfterConflict?.()}>
            Reload latest items
          </button>
        </div>
      )}
      <div className="grid-toolbar">
        <span className="grid-toolbar-label">{items.length} row(s)</span>
        <button type="button" className="btn btn-ghost" onClick={() => setExportOpen(true)}>
          Export…
        </button>
        <button
          type="button"
          className="btn btn-primary"
          disabled={readOnly}
          title={readOnly ? "Read-only lock is ON" : "Create a new item"}
          onClick={onNewItem}
        >
          New item
        </button>
        <button
          type="button"
          className="btn"
          disabled={readOnly}
          title={readOnly ? "Read-only lock is ON" : "Bulk import JSON"}
          onClick={onImport}
        >
          Import JSON
        </button>
        <ColumnPopover
          open={popoverOpen}
          onToggle={() => setPopoverOpen((o) => !o)}
          columns={allColumns}
          pin={pin}
          hidden={hidden}
          onToggleColumn={(col: string) => {
            setHidden((h) => {
              const next = new Set(h);
              if (next.has(col)) next.delete(col);
              else next.add(col);
              return next;
            });
          }}
          onMove={moveColumn}
        />
      </div>
      {gridError && <div className="alert error">{gridError}</div>}
      <div className="grid-scroll">
        <table className="data-table grid-table">
          <thead>
            <tr>
              <th className="col-select">
                <input
                  type="checkbox"
                  aria-label="Select all on page"
                  checked={allPageSelected}
                  onChange={toggleAllPage}
                />
              </th>
              {visible.map((col) => (
                <th
                  key={col}
                  className={pin.includes(col) ? "col-pinned" : "col-draggable"}
                  draggable={!pin.includes(col)}
                  onDragStart={() => onDragStart(col)}
                  onDragOver={(e) => e.preventDefault()}
                  onDrop={() => onDrop(col)}
                >
                  {col}
                </th>
              ))}
              <th className="col-actions" aria-label="Row actions" />
            </tr>
          </thead>
          <tbody>
            {draftItems.map((item, i) => (
              <tr key={i} className={`grid-row ${selected.has(i) ? "row-selected" : ""}`}>
                <td className="col-select" onClick={(e) => e.stopPropagation()}>
                  <input
                    type="checkbox"
                    checked={selected.has(i)}
                    onChange={() => toggleRow(i)}
                    aria-label={`Select row ${i + 1}`}
                  />
                </td>
                {visible.map((col) => {
                  const attr = item[col];
                  const isTtl = ttlAttribute && col === ttlAttribute && isEpochNumberAttr(attr);
                  const display = attr ? attrToDisplay(attr) : "—";
                  const title =
                    isTtl && attr && "N" in attr
                      ? formatEpochTooltip(String(attr.N))
                      : display;
                  const dirty = dirtyCells.has(`${i}:${col}`);
                  const isEditing = editing?.row === i && editing.col === col;
                  return (
                    <td
                      key={col}
                      className={[
                        pin.includes(col) ? "col-pinned" : undefined,
                        !attr ? "cell-empty" : undefined,
                        dirty ? "cell-dirty" : undefined,
                      ]
                        .filter(Boolean)
                        .join(" ")}
                      title={title}
                      onDoubleClick={(e) => {
                        e.stopPropagation();
                        if (attr) startEdit(i, col, attr);
                      }}
                      onClick={() => onRowClick(item, i)}
                    >
                      {isEditing ? (
                        <input
                          className="cell-inline-input"
                          value={editValue}
                          autoFocus
                          onChange={(e) => setEditValue(e.target.value)}
                          onBlur={applyEdit}
                          onKeyDown={(e) => {
                            if (e.key === "Enter") applyEdit();
                            if (e.key === "Escape") setEditing(null);
                          }}
                          onClick={(e) => e.stopPropagation()}
                        />
                      ) : (
                        display
                      )}
                    </td>
                  );
                })}
                <td className="col-actions" onClick={(e) => e.stopPropagation()}>
                  {onCloneItem && (
                    <button
                      type="button"
                      className="btn btn-ghost btn-xs"
                      disabled={readOnly}
                      onClick={() => onCloneItem(item)}
                    >
                      Clone
                    </button>
                  )}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      {showReview && (
        <div className="modal-overlay" role="presentation" onClick={() => setShowReview(false)}>
          <div className="modal" onClick={(e) => e.stopPropagation()} role="dialog">
            <h3>Review staged changes</h3>
            <WriteConditionFields
              guardEnabled={guardEdits}
              onGuardEnabled={setGuardEdits}
              custom={customCondition}
              onCustomChange={setCustomCondition}
            />
            <ul className="staged-review-list">
              {[...dirtyCells].map((key) => {
                const [ri, col] = key.split(":");
                const idx = Number(ri);
                return (
                  <li key={key}>
                    Row {idx + 1} · <strong>{col}</strong>
                  </li>
                );
              })}
            </ul>
            <div style={{ display: "flex", gap: 8, marginTop: 16 }}>
              <button type="button" className="btn btn-primary" disabled={saving} onClick={() => void commitStaging()}>
                {saving ? "Saving…" : "Save all"}
              </button>
              <button type="button" className="btn" onClick={() => setShowReview(false)}>
                Cancel
              </button>
            </div>
          </div>
        </div>
      )}

      <ExportModal
        open={exportOpen}
        onClose={() => setExportOpen(false)}
        tableName={tableName}
        connection={connection}
        items={draftItems}
        visibleColumns={visible}
        scanFilters={exportScan?.filters}
        indexName={exportScan?.indexName}
      />

      {showBulkDelete && (
        <BulkDeleteModal
          tableName={tableName}
          count={selected.size}
          localConnection={localConnection}
          busy={bulkBusy}
          onCancel={() => setShowBulkDelete(false)}
          onConfirm={() => void runBulkDelete()}
        />
      )}
    </div>
  );
}

function ColumnPopover({
  open,
  onToggle,
  columns,
  pin,
  hidden,
  onToggleColumn,
  onMove,
}: {
  open: boolean;
  onToggle: () => void;
  columns: string[];
  pin: string[];
  hidden: Set<string>;
  onToggleColumn: (col: string) => void;
  onMove: (col: string, dir: -1 | 1) => void;
}) {
  return (
    <div className="column-popover-wrap">
      <button type="button" className="btn btn-ghost" onClick={onToggle}>
        Columns
      </button>
      {open && (
        <div className="column-popover" role="dialog" aria-label="Column visibility">
          {columns.map((col) => (
            <div key={col} className="col-popover-row">
              <label className="col-toggle">
                <input
                  type="checkbox"
                  checked={!hidden.has(col)}
                  onChange={() => onToggleColumn(col)}
                />
                {col}
              </label>
              {!pin.includes(col) && (
                <span className="col-move-btns">
                  <button type="button" className="btn btn-ghost btn-xs" onClick={() => onMove(col, -1)} aria-label="Move left">
                    ←
                  </button>
                  <button type="button" className="btn btn-ghost btn-xs" onClick={() => onMove(col, 1)} aria-label="Move right">
                    →
                  </button>
                </span>
              )}
            </div>
          ))}
        </div>
      )}
    </div>
  );
}

function BulkDeleteModal({
  tableName,
  count,
  localConnection,
  busy,
  onCancel,
  onConfirm,
}: {
  tableName: string;
  count: number;
  localConnection: boolean;
  busy: boolean;
  onCancel: () => void;
  onConfirm: () => void;
}) {
  const [confirmName, setConfirmName] = useState("");
  const canDelete = localConnection || confirmName === tableName;

  return (
    <div className="modal-overlay" role="presentation" onClick={onCancel}>
      <div className="modal" onClick={(e) => e.stopPropagation()} role="dialog">
        <h3>Delete {count} item{count === 1 ? "" : "s"}?</h3>
        <p>This will permanently remove the selected keys from <strong>{tableName}</strong>.</p>
        {!localConnection && (
          <div className="field">
            <label>{`Type table name "${tableName}" to confirm`}</label>
            <input value={confirmName} onChange={(e) => setConfirmName(e.target.value)} autoComplete="off" />
          </div>
        )}
        <div style={{ display: "flex", gap: 8, marginTop: 16 }}>
          <button type="button" className="btn btn-danger" disabled={!canDelete || busy} onClick={onConfirm}>
            {busy ? "Deleting…" : "Delete"}
          </button>
          <button type="button" className="btn" onClick={onCancel}>
            Cancel
          </button>
        </div>
      </div>
    </div>
  );
}