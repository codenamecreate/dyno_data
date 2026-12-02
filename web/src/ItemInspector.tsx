import { useEffect, useMemo, useState } from "react";
import { ConditionConflictError, deleteItem, putItem, updateItem } from "./api";
import { itemToPlain, type ItemJSON } from "./dynamoJson";
import { ItemJsonEditor } from "./ItemJsonEditor";
import {
  buildExpectedValues,
  buildUpdateChanges,
  diffItems,
  itemKey,
  parseDynamoItemJSON,
} from "./itemEdit";
import type { ConnectionSpec, CustomConditionInput, TableDescription } from "./types";
import { WriteConditionFields } from "./WriteConditionFields";

interface Props {
  item: ItemJSON | null;
  table?: TableDescription;
  tableName: string;
  connection: ConnectionSpec;
  readOnly: boolean;
  localConnection: boolean;
  onClose: () => void;
  onChanged: () => void;
  onDeleted: () => void;
  onClone?: (item: ItemJSON) => void;
}

export function ItemInspector({
  item,
  table,
  tableName,
  connection,
  readOnly,
  localConnection,
  onClose,
  onChanged,
  onDeleted,
  onClone,
}: Props) {
  const pk = table?.keySchema.find((k) => k.keyType === "HASH")?.attributeName;
  const sk = table?.keySchema.find((k) => k.keyType === "RANGE")?.attributeName;
  const locked = useMemo(() => [pk, sk].filter(Boolean) as string[], [pk, sk]);

  const [plain, setPlain] = useState(false);
  const [editMode, setEditMode] = useState(false);
  const [draft, setDraft] = useState<ItemJSON | null>(null);
  const [rawDraft, setRawDraft] = useState("");
  const [editTab, setEditTab] = useState<"structured" | "raw">("structured");
  const [commitMode, setCommitMode] = useState<"update" | "replace">("update");
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [showDelete, setShowDelete] = useState(false);
  const [copied, setCopied] = useState(false);
  const [guardEdits, setGuardEdits] = useState(true);
  const [customCondition, setCustomCondition] = useState<CustomConditionInput | undefined>();
  const [conflict, setConflict] = useState<string | null>(null);

  useEffect(() => {
    if (item) {
      setDraft(structuredClone(item));
      setRawDraft(JSON.stringify(item, null, 2));
      setEditMode(false);
      setError(null);
    }
  }, [item]);

  if (!item || !draft) return null;

  const jsonObj = plain ? itemToPlain(item) : item;
  const text = JSON.stringify(jsonObj, null, 2);
  const diff = diffItems(item, resolveEditedItem(draft, rawDraft, editTab) ?? draft);

  async function copy() {
    await navigator.clipboard.writeText(text);
    setCopied(true);
    setTimeout(() => setCopied(false), 1500);
  }

  async function commit() {
    if (readOnly || !pk || !item || !draft) return;
    const after = resolveEditedItem(draft, rawDraft, editTab);
    if (!after) {
      setError("Fix JSON errors before committing");
      return;
    }
    setSaving(true);
    setError(null);
    setConflict(null);
    const condition =
      guardEdits || customCondition?.conditionExpression
        ? {
            expectedValues: guardEdits ? buildExpectedValues(item, after, locked) : undefined,
            custom: customCondition?.conditionExpression?.trim() ? customCondition : undefined,
          }
        : undefined;
    try {
      if (commitMode === "replace") {
        await putItem(connection, tableName, {
          item: after,
          partitionKeyAttribute: pk,
          sortKeyAttribute: sk,
          condition,
        });
      } else {
        const changes = buildUpdateChanges(item, after, locked);
        await updateItem(connection, tableName, {
          key: itemKey(item, pk, sk),
          changes,
          condition,
        });
      }
      onChanged();
      setEditMode(false);
    } catch (e) {
      if (e instanceof ConditionConflictError) {
        setConflict(e.message);
        setError(null);
      } else {
        setError(e instanceof Error ? e.message : String(e));
      }
    } finally {
      setSaving(false);
    }
  }

  return (
    <div className="drawer-backdrop" onClick={onClose} role="presentation">
      <div className="drawer inspector-drawer" onClick={(e) => e.stopPropagation()} role="dialog" aria-label="Item inspector">
        <header className="inspector-header">
          <h2>Item</h2>
          <div style={{ display: "flex", gap: 8 }}>
            {!editMode && (
              <>
                <button
                  type="button"
                  className="btn"
                  disabled={readOnly}
                  title={readOnly ? "Read-only lock is ON" : "Edit item"}
                  onClick={() => setEditMode(true)}
                >
                  Edit
                </button>
                {onClone && (
                  <button
                    type="button"
                    className="btn"
                    disabled={readOnly}
                    title={readOnly ? "Read-only lock is ON" : "Clone as new item"}
                    onClick={() => onClone(item)}
                  >
                    Clone
                  </button>
                )}
              </>
            )}
            <button
              type="button"
              className="btn btn-danger"
              disabled={readOnly}
              title={readOnly ? "Read-only lock is ON" : "Delete item"}
              onClick={() => setShowDelete(true)}
            >
              Delete
            </button>
            <button type="button" className="btn btn-ghost" onClick={onClose}>
              Close
            </button>
          </div>
        </header>

        {!editMode ? (
          <>
            <JsonFormatTabs plain={plain} onPlain={setPlain} />
            <pre className="json-preview">{text}</pre>
            <button type="button" className="btn btn-primary" onClick={copy}>
              {copied ? "Copied" : "Copy JSON"}
            </button>
          </>
        ) : (
          <>
            <div className="tabs" style={{ marginBottom: 12 }}>
              <button
                type="button"
                className={editTab === "structured" ? "active" : ""}
                onClick={() => setEditTab("structured")}
              >
                Structured
              </button>
              <button
                type="button"
                className={editTab === "raw" ? "active" : ""}
                onClick={() => setEditTab("raw")}
              >
                DynamoDB JSON
              </button>
            </div>
            {editTab === "structured" ? (
              <ItemJsonEditor item={draft} lockedKeys={locked} onChange={setDraft} />
            ) : (
              <textarea
                className="json-editor"
                value={rawDraft}
                onChange={(e) => setRawDraft(e.target.value)}
                rows={14}
                spellCheck={false}
              />
            )}
            <DiffPreview diff={diff} />
            <WriteConditionFields
              guardEnabled={guardEdits}
              onGuardEnabled={setGuardEdits}
              custom={customCondition}
              onCustomChange={setCustomCondition}
            />
            {conflict && (
              <div className="alert error conflict-banner">
                {conflict}
                <button type="button" className="btn btn-ghost" onClick={onChanged}>
                  Reload latest item
                </button>
              </div>
            )}
            <fieldset className="commit-mode">
              <legend>Commit as</legend>
              <label>
                <input
                  type="radio"
                  name="commit"
                  checked={commitMode === "update"}
                  onChange={() => setCommitMode("update")}
                />
                Update (partial UpdateItem)
              </label>
              <label>
                <input
                  type="radio"
                  name="commit"
                  checked={commitMode === "replace"}
                  onChange={() => setCommitMode("replace")}
                />
                Replace (full PutItem)
              </label>
            </fieldset>
            {error && <div className="alert error">{error}</div>}
            <div style={{ display: "flex", gap: 8, marginTop: 12 }}>
              <button type="button" className="btn btn-primary" disabled={saving} onClick={commit}>
                {saving ? "Saving…" : "Commit"}
              </button>
              <button
                type="button"
                className="btn"
                onClick={() => {
                  setDraft(structuredClone(item));
                  setRawDraft(JSON.stringify(item, null, 2));
                  setEditMode(false);
                }}
              >
                Discard
              </button>
            </div>
          </>
        )}
      </div>

      {showDelete && (
        <DeleteConfirmModal
          tableName={tableName}
          item={item}
          pk={pk}
          sk={sk}
          localConnection={localConnection}
          onCancel={() => setShowDelete(false)}
          onConfirm={async () => {
            if (!pk) return;
            await deleteItem(connection, tableName, { key: itemKey(item, pk, sk) });
            setShowDelete(false);
            onDeleted();
            onClose();
          }}
        />
      )}
    </div>
  );
}

function resolveEditedItem(
  draft: ItemJSON,
  raw: string,
  tab: "structured" | "raw",
): ItemJSON | null {
  if (tab === "structured") return draft;
  const parsed = parseDynamoItemJSON(raw);
  return parsed.item ?? null;
}

function DiffPreview({ diff }: { diff: ReturnType<typeof diffItems> }) {
  const has =
    diff.added.length > 0 || diff.modified.length > 0 || diff.removed.length > 0;
  if (!has) return <p className="diff-empty">No changes yet.</p>;
  return (
    <div className="diff-preview">
      <h3>Staged diff</h3>
      {diff.added.length > 0 && (
        <p>
          <span className="diff-added">+ Added</span>: {diff.added.join(", ")}
        </p>
      )}
      {diff.modified.length > 0 && (
        <p>
          <span className="diff-mod">~ Modified</span>: {diff.modified.join(", ")}
        </p>
      )}
      {diff.removed.length > 0 && (
        <p>
          <span className="diff-removed">− Removed</span>: {diff.removed.join(", ")}
        </p>
      )}
    </div>
  );
}

function DeleteConfirmModal({
  tableName,
  item,
  pk,
  sk,
  localConnection,
  onCancel,
  onConfirm,
}: {
  tableName: string;
  item: ItemJSON;
  pk?: string;
  sk?: string;
  localConnection: boolean;
  onCancel: () => void;
  onConfirm: () => Promise<void>;
}) {
  const [confirmName, setConfirmName] = useState("");
  const [busy, setBusy] = useState(false);
  const canDelete = localConnection || confirmName === tableName;
  const pkVal = pk ? JSON.stringify(item[pk]) : "—";
  const skVal = sk && item[sk] ? JSON.stringify(item[sk]) : null;

  return (
    <div className="modal-overlay" role="presentation" onClick={onCancel}>
      <div className="modal" onClick={(e) => e.stopPropagation()} role="dialog">
        <h3>Delete item?</h3>
        <p>
          <strong>{pk}</strong>: {pkVal}
          {skVal && (
            <>
              <br />
              <strong>{sk}</strong>: {skVal}
            </>
          )}
        </p>
        {!localConnection && (
          <ConfirmNameField
            label={`Type table name "${tableName}" to confirm`}
            value={confirmName}
            onChange={setConfirmName}
          />
        )}
        <div style={{ display: "flex", gap: 8, marginTop: 16 }}>
          <button type="button" className="btn btn-danger" disabled={!canDelete || busy} onClick={async () => {
            setBusy(true);
            try {
              await onConfirm();
            } finally {
              setBusy(false);
            }
          }}>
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

function ConfirmNameField({
  label,
  value,
  onChange,
}: {
  label: string;
  value: string;
  onChange: (v: string) => void;
}) {
  return (
    <div className="field">
      <label>{label}</label>
      <input value={value} onChange={(e) => onChange(e.target.value)} autoComplete="off" />
    </div>
  );
}

function JsonFormatTabs({
  plain,
  onPlain,
}: {
  plain: boolean;
  onPlain: (p: boolean) => void;
}) {
  return (
    <div className="tabs" style={{ marginBottom: 12 }}>
      <button type="button" className={!plain ? "active" : ""} onClick={() => onPlain(false)}>
        DynamoDB JSON
      </button>
      <button type="button" className={plain ? "active" : ""} onClick={() => onPlain(true)}>
        Plain JSON
      </button>
    </div>
  );
}