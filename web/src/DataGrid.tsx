import { useMemo, useState } from "react";
import {
  attrToDisplay,
  discoverColumns,
  formatEpochTooltip,
  isEpochNumberAttr,
  type ItemJSON,
} from "./dynamoJson";
import { downloadJSON, exportItems } from "./itemEdit";

interface Props {
  items: ItemJSON[];
  pkName?: string;
  skName?: string;
  ttlAttribute?: string;
  tableName: string;
  readOnly: boolean;
  onNewItem?: () => void;
  onImport?: () => void;
  onRowClick: (item: ItemJSON, index: number) => void;
}

export function DataGrid({
  items,
  pkName,
  skName,
  ttlAttribute,
  tableName,
  readOnly,
  onNewItem,
  onImport,
  onRowClick,
}: Props) {
  const pin = useMemo(() => {
    const p: string[] = [];
    if (pkName) p.push(pkName);
    if (skName) p.push(skName);
    return p;
  }, [pkName, skName]);

  const allColumns = useMemo(() => discoverColumns(items, pin), [items, pin]);
  const [hidden, setHidden] = useState<Set<string>>(() => new Set());
  const [popoverOpen, setPopoverOpen] = useState(false);

  const visible = allColumns.filter((c) => !hidden.has(c));

  return (
    <div className="grid-wrap">
      <div className="grid-toolbar">
        <span className="grid-toolbar-label">{items.length} row(s)</span>
        <button
          type="button"
          className="btn btn-ghost"
          onClick={() =>
            downloadJSON(`${tableName}-export-dynamo.json`, exportItems(items, false))
          }
        >
          Export DynamoDB JSON
        </button>
        <button
          type="button"
          className="btn btn-ghost"
          onClick={() =>
            downloadJSON(`${tableName}-export.json`, exportItems(items, true))
          }
        >
          Export plain JSON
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
          hidden={hidden}
          onToggleColumn={(col: string) => {
            setHidden((h) => {
              const next = new Set(h);
              if (next.has(col)) next.delete(col);
              else next.add(col);
              return next;
            });
          }}
        />
      </div>
      <div className="grid-scroll">
        <table className="data-table grid-table">
          <thead>
            <tr>
              {visible.map((col) => (
                <th key={col} className={pin.includes(col) ? "col-pinned" : undefined}>
                  {col}
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {items.map((item, i) => (
              <tr key={i} onClick={() => onRowClick(item, i)} className="grid-row">
                {visible.map((col) => {
                  const attr = item[col];
                  const isTtl = ttlAttribute && col === ttlAttribute && isEpochNumberAttr(attr);
                  const display = attr ? attrToDisplay(attr) : "—";
                  const title =
                    isTtl && attr && "N" in attr
                      ? formatEpochTooltip(String(attr.N))
                      : display;
                  return (
                    <td
                      key={col}
                      className={[
                        pin.includes(col) ? "col-pinned" : undefined,
                        !attr ? "cell-empty" : undefined,
                      ]
                        .filter(Boolean)
                        .join(" ")}
                      title={title}
                    >
                      {display}
                    </td>
                  );
                })}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}

function ColumnPopover({
  open,
  onToggle,
  columns,
  hidden,
  onToggleColumn,
}: {
  open: boolean;
  onToggle: () => void;
  columns: string[];
  hidden: Set<string>;
  onToggleColumn: (col: string) => void;
}) {
  return (
    <div className="column-popover-wrap">
      <button type="button" className="btn btn-ghost" onClick={onToggle}>
        Columns
      </button>
      {open && (
        <div className="column-popover" role="dialog" aria-label="Column visibility">
          {columns.map((col) => (
            <label key={col} className="col-toggle">
              <input
                type="checkbox"
                checked={!hidden.has(col)}
                onChange={() => onToggleColumn(col)}
              />
              {col}
            </label>
          ))}
        </div>
      )}
    </div>
  );
}