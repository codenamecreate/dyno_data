import type {
  ConnectionSpec,
  ConnectionTestResult,
  ListTablesPage,
  ProfileSummary,
  QueryRequest,
  ReadPage,
  SSOErrorBody,
  ScanRequest,
  SeedLocalResult,
  TableDescription,
} from "./types";

async function parseJSON<T>(res: Response): Promise<T> {
  const data = await res.json();
  if (!res.ok) {
    const err = data as { error?: string | SSOErrorBody["error"] };
    if (typeof err.error === "object" && err.error?.code === "sso_token_expired") {
      throw new SSOAuthError(err.error);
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
): Promise<ReadPage> {
  const res = await fetch(`/api/tables/${encodeURIComponent(tableName)}/query`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ connection, query }),
  });
  return parseJSON(res);
}

export async function scanTable(
  connection: ConnectionSpec,
  tableName: string,
  scan: ScanRequest,
): Promise<ReadPage> {
  const res = await fetch(`/api/tables/${encodeURIComponent(tableName)}/scan`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ connection, scan }),
  });
  return parseJSON(res);
}

export async function seedLocalSample(connection: ConnectionSpec): Promise<SeedLocalResult> {
  const res = await fetch("/api/local/seed", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ connection }),
  });
  return parseJSON(res);
}