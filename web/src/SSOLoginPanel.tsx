import { useCallback, useEffect, useRef, useState } from "react";
import {
  ssoAccounts,
  ssoPoll,
  ssoRoleCredentials,
  ssoRoles,
  ssoStart,
  type SSOAccount,
  type SSORole,
} from "./ssoApi";
import type { ConnectionSpec } from "./types";

interface Props {
  profile?: string;
  manual?: boolean;
  manualStartUrl?: string;
  manualRegion?: string;
  onConnected: (spec: ConnectionSpec) => void;
  onClose: () => void;
  requireAccountPick?: boolean;
  connectionRegion?: string;
}

export function SSOLoginPanel({
  profile,
  manual,
  manualStartUrl,
  manualRegion,
  onConnected,
  onClose,
  requireAccountPick,
  connectionRegion,
}: Props) {
  const [loginId, setLoginId] = useState<string | null>(null);
  const [userCode, setUserCode] = useState("");
  const [verifyUrl, setVerifyUrl] = useState("");
  const [status, setStatus] = useState<string>("Starting…");
  const [error, setError] = useState<string | null>(null);
  const [accounts, setAccounts] = useState<SSOAccount[]>([]);
  const [roles, setRoles] = useState<SSORole[]>([]);
  const [accountId, setAccountId] = useState("");
  const [roleName, setRoleName] = useState("");
  const pollRef = useRef<ReturnType<typeof setInterval> | null>(null);
  const intervalRef = useRef(5);

  const stopPoll = useCallback(() => {
    if (pollRef.current) {
      clearInterval(pollRef.current);
      pollRef.current = null;
    }
  }, []);

  useEffect(() => () => stopPoll(), [stopPoll]);

  useEffect(() => {
    if (manual && (!manualStartUrl || !manualRegion)) {
      return;
    }
    let cancelled = false;
    void (async () => {
      try {
        const start = await ssoStart(
          profile
            ? { profile }
            : { startUrl: manualStartUrl, ssoRegion: manualRegion },
        );
        if (cancelled) return;
        setLoginId(start.loginId);
        setUserCode(start.userCode);
        setVerifyUrl(start.verificationUriComplete || start.verificationUri);
        intervalRef.current = start.interval || 5;
        setStatus("Waiting for authorization in your browser…");
        const poll = async () => {
          try {
            const res = await ssoPoll(start.loginId);
            if (res.status === "pending") {
              setStatus("Waiting for authorization…");
              return;
            }
            stopPoll();
            setStatus(
              res.cacheWritten
                ? "Authorized — SSO token saved to cache."
                : "Authorized — cache not writable (use credentials pick below if needed).",
            );
            if (requireAccountPick || manual || !res.cacheWritten) {
              const acc = await ssoAccounts(start.loginId);
              setAccounts(acc.accounts);
            } else if (profile) {
              onConnected({
                mode: "profile",
                profile,
                region: connectionRegion || manualRegion || "us-east-1",
              });
            }
          } catch (e) {
            stopPoll();
            setError(e instanceof Error ? e.message : String(e));
          }
        };
        pollRef.current = setInterval(() => void poll(), intervalRef.current * 1000);
        void poll();
      } catch (e) {
        if (!cancelled) setError(e instanceof Error ? e.message : String(e));
      }
    })();
    return () => {
      cancelled = true;
      stopPoll();
    };
  }, [profile, manual, manualStartUrl, manualRegion, onConnected, requireAccountPick, stopPoll]);

  async function loadRoles(acc: string) {
    setAccountId(acc);
    setRoleName("");
    if (!loginId) return;
    const r = await ssoRoles(loginId, acc);
    setRoles(r.roles);
  }

  async function connectWithRole() {
    if (!loginId || !accountId || !roleName) return;
    const creds = await ssoRoleCredentials(loginId, accountId, roleName);
    onConnected({
      mode: "credentials",
      region: manualRegion || "us-east-1",
      accessKeyId: creds.accessKeyId,
      secretAccessKey: creds.secretAccessKey,
      sessionToken: creds.sessionToken,
    });
  }

  return (
    <div className="sso-panel">
      <div className="sso-panel-head">
        <strong>{manual ? "Manual AWS SSO" : `Sign in · ${profile}`}</strong>
        <button type="button" className="btn btn-ghost btn-xs" onClick={onClose}>
          Close
        </button>
      </div>
      {error && <div className="alert error">{error}</div>}
      {userCode && (
        <div className="sso-code-block">
          <p>
            User code: <code className="sso-code">{userCode}</code>
          </p>
          {verifyUrl && (
            <a className="btn btn-primary" href={verifyUrl} target="_blank" rel="noreferrer">
              Open verification link
            </a>
          )}
        </div>
      )}
      <p className="hint">{status}</p>
      {accounts.length > 0 && (
        <div className="field">
          <label htmlFor="sso-acct">AWS account</label>
          <select
            id="sso-acct"
            value={accountId}
            onChange={(e) => void loadRoles(e.target.value)}
          >
            <option value="">Select account…</option>
            {accounts.map((a) => (
              <option key={a.accountId} value={a.accountId}>
                {a.accountName} ({a.accountId})
              </option>
            ))}
          </select>
        </div>
      )}
      {roles.length > 0 && (
        <div className="field">
          <label htmlFor="sso-role">IAM role</label>
          <select id="sso-role" value={roleName} onChange={(e) => setRoleName(e.target.value)}>
            <option value="">Select role…</option>
            {roles.map((r) => (
              <option key={r.roleName} value={r.roleName}>
                {r.roleName}
              </option>
            ))}
          </select>
        </div>
      )}
      {(accounts.length > 0 || roles.length > 0) && (
        <button
          type="button"
          className="btn btn-primary"
          disabled={!accountId || !roleName}
          onClick={() => void connectWithRole()}
        >
          Connect with role
        </button>
      )}
    </div>
  );
}