import { itemToPlain, type AttrJSON, type ItemJSON } from "./dynamoJson";
import type { DynamoAttrType } from "./types";

export function itemKey(item: ItemJSON, pk?: string, sk?: string): ItemJSON {
  const key: ItemJSON = {};
  if (pk && item[pk]) key[pk] = item[pk];
  if (sk && item[sk]) key[sk] = item[sk];
  return key;
}

export interface ItemDiff {
  added: string[];
  modified: string[];
  removed: string[];
}

export function diffItems(before: ItemJSON, after: ItemJSON): ItemDiff {
  const added: string[] = [];
  const modified: string[] = [];
  const removed: string[] = [];
  const keys = new Set([...Object.keys(before), ...Object.keys(after)]);
  for (const k of keys) {
    const a = before[k];
    const b = after[k];
    if (a === undefined && b !== undefined) added.push(k);
    else if (a !== undefined && b === undefined) removed.push(k);
    else if (a !== undefined && b !== undefined) {
      if (JSON.stringify(a) !== JSON.stringify(b)) modified.push(k);
    }
  }
  return { added, modified, removed };
}

export function buildExpectedValues(
  before: ItemJSON,
  after: ItemJSON,
  lockedKeys: string[],
): Record<string, { value?: AttrJSON; absent?: boolean }> {
  const d = diffItems(before, after);
  const attrs = new Set([...d.added, ...d.modified, ...d.removed]);
  const expected: Record<string, { value?: AttrJSON; absent?: boolean }> = {};
  for (const k of attrs) {
    if (lockedKeys.includes(k)) continue;
    if (before[k] === undefined) {
      expected[k] = { absent: true };
    } else {
      expected[k] = { value: before[k] };
    }
  }
  return expected;
}

export function buildUpdateChanges(
  before: ItemJSON,
  after: ItemJSON,
  lockedKeys: string[],
): { set: Record<string, AttrJSON>; remove: string[] } {
  const d = diffItems(before, after);
  const set: Record<string, AttrJSON> = {};
  for (const k of [...d.added, ...d.modified]) {
    if (lockedKeys.includes(k)) continue;
    if (after[k]) set[k] = after[k];
  }
  const remove = d.removed.filter((k) => !lockedKeys.includes(k));
  return { set, remove };
}

export function emptyItemFromSchema(
  pk?: string,
  pkType?: string,
  sk?: string,
  skType?: string,
): ItemJSON {
  const item: ItemJSON = {};
  if (pk) item[pk] = defaultAttrForSchemaType(pkType ?? "S");
  if (sk) item[sk] = defaultAttrForSchemaType(skType ?? "S");
  return item;
}

function defaultAttrForSchemaType(t: string): AttrJSON {
  switch (t) {
    case "N":
      return { N: "0" };
    case "B":
      return { B: "" };
    default:
      return { S: "" };
  }
}

export function parseDynamoItemJSON(text: string): { item?: ItemJSON; error?: string } {
  try {
    const parsed = JSON.parse(text) as unknown;
    if (!parsed || typeof parsed !== "object" || Array.isArray(parsed)) {
      return { error: "Item must be a JSON object" };
    }
    const item = parsed as ItemJSON;
    for (const [k, v] of Object.entries(item)) {
      if (!v || typeof v !== "object" || Array.isArray(v)) {
        return { error: `Attribute ${k} must be a typed DynamoDB value object` };
      }
      const types = Object.keys(v);
      if (types.length !== 1) {
        return { error: `Attribute ${k} must have exactly one type key` };
      }
    }
    return { item };
  } catch (e) {
    return { error: e instanceof Error ? e.message : String(e) };
  }
}

export function attrTypeLabel(attr: AttrJSON | undefined): DynamoAttrType | "?" {
  if (!attr) return "?";
  return (Object.keys(attr)[0] as DynamoAttrType) ?? "?";
}

export function downloadBlob(filename: string, blob: Blob) {
  const url = URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = url;
  a.download = filename;
  a.click();
  URL.revokeObjectURL(url);
}

export function downloadJSON(filename: string, data: unknown) {
  downloadBlob(filename, new Blob([JSON.stringify(data, null, 2)], { type: "application/json" }));
}

export function exportItems(items: ItemJSON[], plain: boolean): unknown[] {
  if (plain) return items.map((it) => itemToPlain(it));
  return items;
}