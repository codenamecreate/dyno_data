export interface SSOStartResult {
  loginId: string;
  verificationUri: string;
  verificationUriComplete: string;
  userCode: string;
  expiresIn: number;
  interval: number;
}

export interface SSOPollResult {
  status: "pending" | "authorized";
  cacheWritten?: boolean;
  profile?: string;
}

export interface SSOAccount {
  accountId: string;
  accountName: string;
  email?: string;
}

export interface SSORole {
  roleName: string;
  accountId: string;
}

export interface SSORoleCredentials {
  accessKeyId: string;
  secretAccessKey: string;
  sessionToken: string;
  expiration: string;
}

async function postJSON<T>(path: string, body: unknown): Promise<T> {
  const res = await fetch(path, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
  const data = await res.json();
  if (!res.ok) {
    const msg = typeof data.error === "string" ? data.error : res.statusText;
    throw new Error(msg);
  }
  return data as T;
}

export function ssoStart(body: { profile?: string; startUrl?: string; ssoRegion?: string }) {
  return postJSON<SSOStartResult>("/api/sso/start", body);
}

export function ssoPoll(loginId: string) {
  return postJSON<SSOPollResult>("/api/sso/poll", { loginId });
}

export function ssoAccounts(loginId: string) {
  return postJSON<{ accounts: SSOAccount[] }>("/api/sso/accounts", { loginId });
}

export function ssoRoles(loginId: string, accountId: string) {
  return postJSON<{ roles: SSORole[] }>("/api/sso/roles", { loginId, accountId });
}

export function ssoRoleCredentials(loginId: string, accountId: string, roleName: string) {
  return postJSON<SSORoleCredentials>("/api/sso/role-credentials", {
    loginId,
    accountId,
    roleName,
  });
}