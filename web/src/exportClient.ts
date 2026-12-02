import { attrToDisplay, itemToPlain, type ItemJSON } from "./dynamoJson";

function csvEscapeField(s: string): string {
  if (/[",\n\r]/.test(s)) {
    return `"${s.replace(/"/g, '""')}"`;
  }
  return s;
}

export function exportItemsToCSV(items: ItemJSON[], columns: string[]): string {
  const cols = columns.length > 0 ? columns : discoverColumnsFromItems(items);
  const lines = [cols.map(csvEscapeField).join(",")];
  for (const item of items) {
    const row = cols.map((c) => {
      const attr = item[c];
      if (!attr) return "";
      const display = attrToDisplay(attr);
      if (Object.keys(attr).some((t) => t === "M" || t === "L" || t === "SS" || t === "NS" || t === "BS" || t === "B")) {
        return JSON.stringify(attr);
      }
      return display;
    });
    lines.push(row.map(csvEscapeField).join(","));
  }
  return `${lines.join("\n")}\n`;
}

function discoverColumnsFromItems(items: ItemJSON[]): string[] {
  const seen = new Set<string>();
  const out: string[] = [];
  for (const item of items) {
    for (const k of Object.keys(item)) {
      if (!seen.has(k)) {
        seen.add(k);
        out.push(k);
      }
    }
  }
  return out;
}

export function exportItemsToNdjson(items: ItemJSON[], plain: boolean): string {
  return items
    .map((it) => JSON.stringify(plain ? itemToPlain(it) : it))
    .join("\n")
    .concat("\n");
}