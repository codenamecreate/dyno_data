/** DynamoDB typed JSON attribute (`{"S":"x"}`, `{"N":"123"}`, …). */
export type AttrJSON = Record<string, unknown>;

export type ItemJSON = Record<string, AttrJSON>;

export function attrToDisplay(attr: AttrJSON | undefined): string {
  if (!attr) return "";
  const [type, val] = Object.entries(attr)[0] ?? [];
  if (!type) return "";
  switch (type) {
    case "S":
      return String(val);
    case "N":
      return String(val);
    case "BOOL":
      return val ? "true" : "false";
    case "NULL":
      return "∅";
    case "B":
      return `[B:${String(val).slice(0, 12)}…]`;
    case "SS":
    case "NS":
    case "BS":
      return Array.isArray(val) ? (val as unknown[]).join(", ") : String(val);
    case "L":
      return `[L:${Array.isArray(val) ? val.length : 0}]`;
    case "M":
      return `{M:${val && typeof val === "object" ? Object.keys(val as object).length : 0}}`;
    default:
      return JSON.stringify(val);
  }
}

export function attrToPlain(attr: AttrJSON): unknown {
  const [type, val] = Object.entries(attr)[0] ?? [];
  switch (type) {
    case "S":
    case "N":
      return val;
    case "BOOL":
      return val;
    case "NULL":
      return null;
    case "B":
      return val;
    case "SS":
    case "NS":
    case "BS":
      return val;
    case "L":
      return Array.isArray(val)
        ? (val as AttrJSON[]).map((el) => attrToPlain(el))
        : [];
    case "M":
      if (!val || typeof val !== "object") return {};
      return Object.fromEntries(
        Object.entries(val as Record<string, AttrJSON>).map(([k, v]) => [k, attrToPlain(v)]),
      );
    default:
      return val;
  }
}

export function itemToPlain(item: ItemJSON): Record<string, unknown> {
  return Object.fromEntries(Object.entries(item).map(([k, v]) => [k, attrToPlain(v)]));
}

export function isEpochNumberAttr(attr: AttrJSON | undefined): boolean {
  if (!attr || !("N" in attr)) return false;
  const n = String(attr.N);
  return /^\d{9,12}$/.test(n);
}

export function formatEpochTooltip(n: string): string {
  const ms = Number(n) * 1000;
  if (!Number.isFinite(ms)) return n;
  return new Date(ms).toISOString().replace("T", " ").replace(".000Z", " UTC");
}

export function buildScalarAttr(type: string, raw: string): AttrJSON {
  if (type === "BOOL") {
    return { BOOL: raw === "true" || raw === "1" };
  }
  if (type === "NULL") {
    return { NULL: true };
  }
  if (type === "N") {
    return { N: raw };
  }
  if (type === "S") {
    return { S: raw };
  }
  return { S: raw };
}

export function discoverColumns(items: ItemJSON[], pinLeft: string[]): string[] {
  const set = new Set<string>();
  for (const item of items) {
    for (const k of Object.keys(item)) {
      set.add(k);
    }
  }
  const rest = [...set].filter((c) => !pinLeft.includes(c)).sort();
  const pinned = pinLeft.filter((c) => set.has(c) || pinLeft.includes(c));
  return [...pinned, ...rest];
}