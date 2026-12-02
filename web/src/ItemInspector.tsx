import { useState } from "react";
import { itemToPlain, type ItemJSON } from "./dynamoJson";

interface Props {
  item: ItemJSON | null;
  onClose: () => void;
}

export function ItemInspector({ item, onClose }: Props) {
  const [plain, setPlain] = useState(false);
  const [copied, setCopied] = useState(false);

  if (!item) return null;

  const jsonObj = plain ? itemToPlain(item) : item;
  const text = JSON.stringify(jsonObj, null, 2);

  async function copy() {
    await navigator.clipboard.writeText(text);
    setCopied(true);
    setTimeout(() => setCopied(false), 1500);
  }

  return (
    <div className="drawer-backdrop" onClick={onClose} role="presentation">
      <div className="drawer inspector-drawer" onClick={(e) => e.stopPropagation()} role="dialog" aria-label="Item inspector">
        <header className="inspector-header">
          <h2>Item</h2>
          <button type="button" className="btn btn-ghost" onClick={onClose}>
            Close
          </button>
        </header>
        <JsonFormatTabs plain={plain} onPlain={setPlain} />
        <pre className="json-preview">{text}</pre>
        <button type="button" className="btn btn-primary" onClick={copy}>
          {copied ? "Copied" : "Copy JSON"}
        </button>
      </div>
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