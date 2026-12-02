import type {
  ConnectionSpec,
  ConnectionTestResult,
  DeleteItemRequest,
  ImportItemsRequest,
  BatchDeleteRequest,
  BatchDeleteResult,
  ImportResult,
  ListTablesPage,
  MutationResult,
  ProfileSummary,
  PutItemRequest,
  QueryRequest,
  ReadPage,
  SSOErrorBody,
  ScanRequest,
  SeedLocalResult,
  TableDescription,
  UpdateItemRequest,
  PartiQLRequest,
  PartiQLResult,
  TableExportRequest,
  ConditionFailedErrorBody,
} from "./types";

function apiHeaders(connection: ConnectionSpec): HeadersInit {
  const h: Record<string, string> = { "Content-Type": "application/json" };
  if (connection.readOnly) {
    h["X-Dyno-Read-Only"] = "true";
  }
  return h;
}

export class ConditionConflictError extends Error {
  code = "condition_failed" as const;
  constructor(message: string) {
    super(message);
    this.name = "ConditionConflictError";
  }
}

async function parseJSON<T>(res: Response): Promise<T> {
  const data = await res.json();
  if (!res.ok) {
    const err = data as { error?: string | SSOErrorBody["error"] | ConditionFailedErrorBody["error"] };
    if (typeof err.error === "object" && err.error && "code" in err.error) {
      if (err.error.code === "sso_token_expired") {
        throw new SSOAuthError(err.error as SSOErrorBody["error"]);
      }
      if (err.error.code === "condition_failed") {
        throw new ConditionConflictError(err.error.message);
      }
    }
    const msg =
      typeof err.error === "string"
        ? err.error
        : (err as { message?: string }).message ?? res.statusText;
    throw new Error(msg);
  }
  return data as T;
}

export class SSOAuthError extends Error {
  remediation: string;
  profile?: string;
  constructor(body: SSOErrorBody["error"]) {
    super(body.message);
    this.name = "SSOAuthError";
    this.remediation = body.remediation;
    this.profile = body.profile;
  }
}

export async function fetchProfiles(): Promise<ProfileSummary[]> {
  const res = await fetch("/api/profiles");
  const data = await parseJSON<{ profiles: ProfileSummary[] }>(res);
  return data.profiles ?? [];
}

export async function testConnection(
  connection: ConnectionSpec,
): Promise<ConnectionTestResult> {
  const res = await fetch("/api/connection/test", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ connection }),
  });
  return parseJSON(res);
}

export async function listTables(
  connection: ConnectionSpec,
  exclusiveStartTableName?: string,
): Promise<ListTablesPage> {
  const res = await fetch("/api/tables", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({
      connection,
      pagination: exclusiveStartTableName
        ? { exclusiveStartTableName, limit: 100 }
        : { limit: 100 },
    }),
  });
  return parseJSON(res);
}

export async function describeTable(
  connection: ConnectionSpec,
  tableName: string,
): Promise<TableDescription> {
  const res = await fetch(`/api/tables/${encodeURIComponent(tableName)}/describe`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ connection }),
  });
  return parseJSON(res);
}

export async function queryTable(
  connection: ConnectionSpec,
  tableName: string,
  query: QueryRequest,
  signal?: AbortSignal,
): Promise<ReadPage> {
  const res = await fetch(`/api/tables/${encodeURIComponent(tableName)}/query`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ connection, query }),
    signal,
  });
  return parseJSON(res);
}

export async function scanTable(
  connection: ConnectionSpec,
  tableName: string,
  scan: ScanRequest,
  signal?: AbortSignal,
): Promise<ReadPage> {
  const res = await fetch(`/api/tables/${encodeURIComponent(tableName)}/scan`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ connection, scan }),
    signal,
  });
  return parseJSON(res);
}

export async function seedLocalSample(connection: ConnectionSpec): Promise<SeedLocalResult> {
  const res = await fetch("/api/local/seed", {
    method: "POST",
    headers: apiHeaders(connection),
    body: JSON.stringify({ connection }),
  });
  return parseJSON(res);
}

export async function putItem(
  connection: ConnectionSpec,
  tableName: string,
  put: PutItemRequest,
): Promise<MutationResult> {
  const res = await fetch(`/api/tables/${encodeURIComponent(tableName)}/items/put`, {
    method: "POST",
    headers: apiHeaders(connection),
    body: JSON.stringify({ connection, put }),
  });
  return parseJSON(res);
}

export async function updateItem(
  connection: ConnectionSpec,
  tableName: string,
  update: UpdateItemRequest,
): Promise<MutationResult> {
  const res = await fetch(`/api/tables/${encodeURIComponent(tableName)}/items/update`, {
    method: "POST",
    headers: apiHeaders(connection),
    body: JSON.stringify({ connection, update }),
  });
  return parseJSON(res);
}

export async function deleteItem(
  connection: ConnectionSpec,
  tableName: string,
  del: DeleteItemRequest,
): Promise<MutationResult> {
  const res = await fetch(`/api/tables/${encodeURIComponent(tableName)}/items/delete`, {
    method: "POST",
    headers: apiHeaders(connection),
    body: JSON.stringify({ connection, delete: del }),
  });
  return parseJSON(res);
}

export async function batchDeleteItems(
  connection: ConnectionSpec,
  tableName: string,
  del: BatchDeleteRequest,
): Promise<BatchDeleteResult> {
  const res = await fetch(`/api/tables/${encodeURIComponent(tableName)}/items/batch-delete`, {
    method: "POST",
    headers: apiHeaders(connection),
    body: JSON.stringify({ connection, delete: del }),
  });
  return parseJSON(res);
}

export async function executePartiQL(
  connection: ConnectionSpec,
  body: PartiQLRequest,
  signal?: AbortSignal,
): Promise<PartiQLResult> {
  const res = await fetch("/api/partiql", {
    method: "POST",
    headers: apiHeaders(connection),
    body: JSON.stringify({
      connection,
      ...body,
    }),
    signal,
  });
  return parseJSON(res);
}

export interface TableExportProgress {
  bytesReceived: number;
}

export async function streamTableExport(
  connection: ConnectionSpec,
  tableName: string,
  exp: TableExportRequest,
  signal: AbortSignal,
  onProgress?: (p: TableExportProgress) => void,
): Promise<Blob> {
  const res = await fetch(`/api/tables/${encodeURIComponent(tableName)}/export`, {
    method: "POST",
    headers: apiHeaders(connection),
    body: JSON.stringify({ connection, export: exp }),
    signal,
  });
  if (!res.ok) {
    const data = await res.json().catch(() => ({}));
    const err = data as { error?: string };
    throw new Error(typeof err.error === "string" ? err.error : res.statusText);
  }
  if (!res.body) {
    const buf = await res.arrayBuffer();
    return new Blob([buf], { type: res.headers.get("Content-Type") ?? "application/octet-stream" });
  }
  const reader = res.body.getReader();
  const chunks: Uint8Array[] = [];
  let bytes = 0;
  for (;;) {
    const { done, value } = await reader.read();
    if (done) break;
    if (value) {
      chunks.push(value);
      bytes += value.length;
      onProgress?.({ bytesReceived: bytes });
    }
  }
  const merged = new Uint8Array(bytes);
  let offset = 0;
  for (const c of chunks) {
    merged.set(c, offset);
    offset += c.length;
  }
  return new Blob([merged], { type: res.headers.get("Content-Type") ?? "application/octet-stream" });
}

export async function importItems(
  connection: ConnectionSpec,
  tableName: string,
  imp: ImportItemsRequest,
): Promise<ImportResult> {
  const res = await fetch(`/api/tables/${encodeURIComponent(tableName)}/items/import`, {
    method: "POST",
    headers: apiHeaders(connection),
    body: JSON.stringify({
      connection,
      import: { items: imp.items, format: imp.format ?? "dynamodb" },
    }),
  });
  return parseJSON(res);
}