import { buildScalarAttr, type AttrJSON, type ItemJSON } from "./dynamoJson";
import { attrTypeLabel } from "./itemEdit";
import type { DynamoAttrType } from "./types";

const ATTR_TYPES: DynamoAttrType[] = ["S", "N", "BOOL", "NULL", "SS", "NS", "B", "L", "M"];

interface Props {
  item: ItemJSON;
  lockedKeys?: string[];
  onChange: (item: ItemJSON) => void;
}

export function ItemJsonEditor({ item, lockedKeys = [], onChange }: Props) {
  const keys = Object.keys(item).sort((a, b) => {
    const ai = lockedKeys.includes(a) ? 0 : 1;
    const bi = lockedKeys.includes(b) ? 0 : 1;
    if (ai !== bi) return ai - bi;
    return a.localeCompare(b);
  });

  function updateAttr(name: string, attr: AttrJSON) {
    onChange({ ...item, [name]: attr });
  }

  function removeAttr(name: string) {
    const next = { ...item };
    delete next[name];
    onChange(next);
  }

  function addAttr() {
    const base = "attr";
    let n = base;
    let i = 1;
    while (item[n]) {
      n = `${base}${i++}`;
    }
    onChange({ ...item, [n]: { S: "" } });
  }

  return (
    <div className="attr-editor">
      {keys.map((name) => {
        const locked = lockedKeys.includes(name);
        const type = attrTypeLabel(item[name]);
        const scalar =
          type === "S" || type === "N" || type === "BOOL" || type === "NULL";
        return (
          <div key={name} className="attr-row">
            <input className="attr-name" value={name} readOnly={locked} disabled={locked} />
            <select
              value={type === "?" ? "S" : type}
              disabled={locked}
              onChange={(e) => {
                const t = e.target.value as DynamoAttrType;
                if (t === "NULL") updateAttr(name, { NULL: true });
                else if (t === "BOOL") updateAttr(name, { BOOL: false });
                else if (t === "N") updateAttr(name, { N: "0" });
                else if (t === "S") updateAttr(name, { S: "" });
                else updateAttr(name, { [t]: type === t ? item[name][t] : [] });
              }}
            >
              {ATTR_TYPES.map((t) => (
                <option key={t} value={t}>
                  {t}
                </option>
              ))}
            </select>
            {type === "BOOL" ? (
              <select
                className="attr-value"
                disabled={locked}
                value={item[name].BOOL ? "true" : "false"}
                onChange={(e) => updateAttr(name, { BOOL: e.target.value === "true" })}
              >
                <option value="true">true</option>
                <option value="false">false</option>
              </select>
            ) : scalar ? (
              <input
                className="attr-value"
                value={scalarValue(item[name], type)}
                disabled={locked || type === "NULL"}
                onChange={(e) => updateAttr(name, buildScalarAttr(type, e.target.value))}
              />
            ) : (
              <textarea
                className="attr-value"
                rows={2}
                disabled={locked}
                value={JSON.stringify(item[name][type as keyof AttrJSON] ?? "")}
                onChange={(e) => {
                  try {
                    const parsed = JSON.parse(e.target.value || '""');
                    updateAttr(name, { [type]: parsed } as AttrJSON);
                  } catch {
                    /* keep typing */
                  }
                }}
                spellCheck={false}
              />
            )}
            {!locked && (
              <button type="button" className="btn btn-ghost" onClick={() => removeAttr(name)}>
                ✕
              </button>
            )}
          </div>
        );
      })}
      <button type="button" className="btn" onClick={addAttr}>
        Add attribute
      </button>
    </div>
  );
}

function scalarValue(attr: AttrJSON, type: string): string {
  if (type === "BOOL") return attr.BOOL ? "true" : "false";
  if (type === "N") return String(attr.N ?? "");
  if (type === "S") return String(attr.S ?? "");
  return "";
}