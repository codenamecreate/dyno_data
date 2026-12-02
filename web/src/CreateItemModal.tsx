import { useEffect, useMemo, useState } from "react";
import { putItem } from "./api";
import type { ItemJSON } from "./dynamoJson";
import { emptyItemFromSchema, parseDynamoItemJSON } from "./itemEdit";
import { ItemJsonEditor } from "./ItemJsonEditor";
import type { ConnectionSpec, TableDescription } from "./types";

interface Props {
  open: boolean;
  onClose: () => void;
  table: TableDescription;
  connection: ConnectionSpec;
  readOnly: boolean;
  onCreated: () => void;
  initialItem?: ItemJSON;
  title?: string;
}

export function CreateItemModal({
  open,
  onClose,
  table,
  connection,
  readOnly,
  onCreated,
  initialItem,
  title,
}: Props) {
  const pk = table.keySchema.find((k) => k.keyType === "HASH")?.attributeName;
  const sk = table.keySchema.find((k) => k.keyType === "RANGE")?.attributeName;
  const pkType = table.attributeDefinitions.find((a) => a.attributeName === pk)?.attributeType;
  const skType = table.attributeDefinitions.find((a) => a.attributeName === sk)?.attributeType;

  const [tab, setTab] = useState<"structured" | "raw">("structured");
  const [item, setItem] = useState<ItemJSON>(() => emptyItemFromSchema(pk, pkType, sk, skType));
  const [raw, setRaw] = useState(() => JSON.stringify(emptyItemFromSchema(pk, pkType, sk, skType), null, 2));
  const [onlyIfNotExists, setOnlyIfNotExists] = useState(true);

  useEffect(() => {
    if (!open) return;
    let seed = initialItem
      ? structuredClone(initialItem)
      : emptyItemFromSchema(pk, pkType, sk, skType);
    if (initialItem) {
      seed = { ...seed, ...emptyItemFromSchema(pk, pkType, sk, skType) };
    }
    setItem(seed);
    setRaw(JSON.stringify(seed, null, 2));
    setOnlyIfNotExists(true);
    setError(null);
    setTab("structured");
  }, [open, initialItem, pk, pkType, sk, skType]);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const locked = useMemo(() => [pk, sk].filter(Boolean) as string[], [pk, sk]);

  if (!open) return null;

  async function save() {
    if (readOnly || !pk) return;
    setSaving(true);
    setError(null);
    let payload: ItemJSON;
    if (tab === "raw") {
      const parsed = parseDynamoItemJSON(raw);
      if (parsed.error || !parsed.item) {
        setError(parsed.error ?? "Invalid JSON");
        setSaving(false);
        return;
      }
      payload = parsed.item;
    } else {
      payload = item;
    }
    try {
      await putItem(connection, table.tableName, {
        item: payload,
        onlyIfNotExists,
        partitionKeyAttribute: pk!,
        sortKeyAttribute: sk,
      });
      onCreated();
      onClose();
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setSaving(false);
    }
  }

  return (
    <div className="drawer-backdrop" onClick={onClose} role="presentation">
      <div className="drawer inspector-drawer" onClick={(e) => e.stopPropagation()} role="dialog">
        <header className="inspector-header">
          <h2>{title ?? (initialItem ? "Clone item" : "New item")}</h2>
          <button type="button" className="btn btn-ghost" onClick={onClose}>
            Close
          </button>
        </header>
        <label className="col-toggle">
          <input
            type="checkbox"
            checked={onlyIfNotExists}
            onChange={(e) => setOnlyIfNotExists(e.target.checked)}
            disabled={readOnly}
          />
          Only create if partition key does not exist (no overwrite)
        </label>
        <div className="tabs" style={{ margin: "12px 0" }}>
          <button type="button" className={tab === "structured" ? "active" : ""} onClick={() => setTab("structured")}>
            Structured
          </button>
          <button type="button" className={tab === "raw" ? "active" : ""} onClick={() => setTab("raw")}>
            DynamoDB JSON
          </button>
        </div>
        {tab === "structured" ? (
          <ItemJsonEditor item={item} lockedKeys={locked} onChange={setItem} />
        ) : (
          <textarea
            className="json-editor"
            value={raw}
            onChange={(e) => setRaw(e.target.value)}
            rows={16}
            spellCheck={false}
          />
        )}
        {error && <div className="alert error">{error}</div>}
        <div style={{ display: "flex", gap: 8, marginTop: 12 }}>
          <button
            type="button"
            className="btn btn-primary"
            disabled={saving || readOnly}
            title={readOnly ? "Read-only lock is ON" : undefined}
            onClick={save}
          >
            {saving ? "Creating…" : "Create item"}
          </button>
        </div>
      </div>
    </div>
  );
}