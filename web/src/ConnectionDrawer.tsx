import { useEffect, useState } from "react";
import { fetchProfiles, testConnection, SSOAuthError } from "./api";
import { SSOLoginPanel } from "./SSOLoginPanel";
import {
  loadEnvironmentTag,
  saveEnvironmentTag,
  type EnvironmentTag,
} from "./environment";
import type { ConnectionSpec, ConnectionTestResult, ProfileSummary } from "./types";

const PRESETS = {
  dynamodbLocal: {
    label: "DynamoDB Local",
    endpointUrl: "http://localhost:8000",
  },
  localstack: {
    label: "LocalStack",
    endpointUrl: "http://localhost:4566",
  },
} as const;

const AWS_REGIONS = [
  "us-east-1",
  "us-east-2",
  "us-west-1",
  "us-west-2",
  "eu-west-1",
  "eu-central-1",
  "ap-southeast-1",
  "ap-northeast-1",
];

interface DefaultsInfo {
  localEndpoint?: string;
  region?: string;
  hasEnvCredentials?: boolean;
  hasSessionToken?: boolean;
}

interface Props {
  open: boolean;
  onClose: () => void;
  connection: ConnectionSpec;
  onConnect: (spec: ConnectionSpec, test: ConnectionTestResult | null) => void;
  ssoProfileHint?: string;
}

export function ConnectionDrawer({ open, onClose, connection, onConnect, ssoProfileHint }: Props) {
  const [tab, setTab] = useState<ConnectionSpec["mode"]>(connection.mode);
  const [draft, setDraft] = useState<ConnectionSpec>(connection);
  const [profiles, setProfiles] = useState<ProfileSummary[]>([]);
  const [defaults, setDefaults] = useState<DefaultsInfo>({});
  const [testing, setTesting] = useState(false);
  const [message, setMessage] = useState<{ kind: "success" | "error"; text: string } | null>(null);
  const [environmentTag, setEnvironmentTag] = useState<EnvironmentTag>("auto");
  const [ssoProfile, setSsoProfile] = useState<string | null>(null);
  const [manualSSO, setManualSSO] = useState(false);
  const [manualSsoStarted, setManualSsoStarted] = useState(false);
  const [manualStartUrl, setManualStartUrl] = useState("");
  const [manualSsoRegion, setManualSsoRegion] = useState("us-east-1");

  useEffect(() => {
    if (open) {
      setDraft(connection);
      setTab(connection.mode);
      setEnvironmentTag(loadEnvironmentTag(connection));
      setSsoProfile(null);
      setManualSSO(false);
      setManualSsoStarted(false);
      if (ssoProfileHint) {
        setDraft((d) => ({ ...d, profile: ssoProfileHint }));
        setTab("profile");
      }
      fetchProfiles()
        .then(setProfiles)
        .catch(() => setProfiles([]));
      fetch("/api/defaults")
        .then((r) => (r.ok ? r.json() : {}))
        .then((d: DefaultsInfo) => setDefaults(d))
        .catch(() => setDefaults({}));
    }
  }, [open, connection, ssoProfileHint]);

  if (!open) return null;

  async function handleTest() {
    setTesting(true);
    setMessage(null);
    const spec: ConnectionSpec = { ...draft, mode: tab };
    try {
      const result = await testConnection(spec);
      setMessage({
        kind: "success",
        text: result.local
          ? `Connected to local endpoint (${result.tableCount ?? 0} tables visible).`
          : `AWS account ${result.accountId ?? "—"} (${result.arn ?? result.source})`,
      });
      saveEnvironmentTag(spec, environmentTag);
      onConnect(spec, result);
    } catch (e) {
      if (e instanceof SSOAuthError) {
        setMessage({
          kind: "error",
          text: `${e.message}\nSign in with AWS SSO below or run: ${e.remediation}`,
        });
      } else {
        setMessage({ kind: "error", text: e instanceof Error ? e.message : String(e) });
      }
    } finally {
      setTesting(false);
    }
  }

  function applyLocalPreset(key: keyof typeof PRESETS) {
    const p = PRESETS[key];
    setDraft((d) => ({
      ...d,
      mode: "local",
      endpointUrl: p.endpointUrl,
      region: "us-east-1",
    }));
    setTab("local");
  }

  const tabs: ConnectionSpec["mode"][] = defaults.hasEnvCredentials
    ? ["profile", "credentials", "env", "local"]
    : ["profile", "credentials", "local"];

  const selectedSso = profiles.find((p) => p.name === draft.profile && p.sso);

  return (
    <div className="drawer-backdrop" onClick={onClose} role="presentation">
      <div className="drawer" onClick={(e) => e.stopPropagation()} role="dialog">
        <h2>Connection</h2>
        <div className="tabs">
          {tabs.map((m) => (
            <button
              key={m}
              type="button"
              className={tab === m ? "active" : ""}
              onClick={() => setTab(m)}
            >
              {m === "profile"
                ? "AWS Profile"
                : m === "credentials"
                  ? "Keys"
                  : m === "env"
                    ? "Environment"
                    : "Local"}
            </button>
          ))}
        </div>

        <div className="field">
          <label htmlFor="env-tag">Environment label</label>
          <select
            id="env-tag"
            value={environmentTag}
            onChange={(e) => setEnvironmentTag(e.target.value as EnvironmentTag)}
          >
            <option value="auto">Auto-detect</option>
            <option value="local">Local</option>
            <option value="staging">Staging / Dev</option>
            <option value="production">Production</option>
          </select>
          <p style={{ fontSize: 12, color: "var(--text-muted)", margin: "6px 0 0" }}>
            Controls the colour-coded environment banner (saved per connection in localStorage).
          </p>
        </div>

        <div className="field">
          <label htmlFor="region">Region</label>
          <select
            id="region"
            value={draft.region}
            onChange={(e) => setDraft({ ...draft, region: e.target.value })}
          >
            {AWS_REGIONS.map((r) => (
              <option key={r} value={r}>
                {r}
              </option>
            ))}
          </select>
        </div>

        {tab === "profile" && (
          <>
            <div className="field">
              <label htmlFor="profile">Profile</label>
              <select
                id="profile"
                value={draft.profile ?? ""}
                onChange={(e) =>
                  setDraft({
                    ...draft,
                    profile: e.target.value,
                    region:
                      profiles.find((p) => p.name === e.target.value)?.region ?? draft.region,
                  })
                }
              >
                <option value="">Select profile…</option>
                {profiles.map((p) => (
                  <option key={p.name} value={p.name}>
                    {p.name}
                    {p.isDefault ? " (default)" : ""}
                    {p.sso ? " · SSO" : ""}
                  </option>
                ))}
              </select>
              {selectedSso && (
                <div className="sso-actions">
                  <span className="sso-tag">SSO</span>
                  <button
                    type="button"
                    className="btn btn-primary btn-sm"
                    onClick={() => setSsoProfile(draft.profile ?? null)}
                  >
                    Sign in with AWS SSO
                  </button>
                </div>
              )}
            </div>
            {ssoProfile && (
              <SSOLoginPanel
                profile={ssoProfile}
                connectionRegion={draft.region}
                onClose={() => setSsoProfile(null)}
                requireAccountPick={false}
                onConnected={(spec) => {
                  const next = { ...spec, region: draft.region };
                  setDraft(next);
                  setSsoProfile(null);
                  void (async () => {
                    try {
                      const result = await testConnection(next);
                      onConnect(next, result);
                    } catch (e) {
                      setMessage({
                        kind: "error",
                        text: e instanceof Error ? e.message : String(e),
                      });
                    }
                  })();
                }}
              />
            )}
          </>
        )}

        {tab === "env" && (
          <p style={{ fontSize: 13, color: "var(--text-muted)" }}>
            Use container environment variables{" "}
            <code>AWS_ACCESS_KEY_ID</code> and <code>AWS_SECRET_ACCESS_KEY</code>
            {defaults.hasSessionToken ? " (with optional AWS_SESSION_TOKEN)" : ""}. Values are never
            sent to the browser — the API server reads them from its environment.
          </p>
        )}

        {tab === "credentials" && (
          <>
            <p style={{ fontSize: 12, color: "var(--text-muted)", marginBottom: 12 }}>
              Credentials stay in memory only for this session — never stored in localStorage.
            </p>
            <div className="field">
              <label htmlFor="ak">Access key ID</label>
              <input
                id="ak"
                autoComplete="off"
                value={draft.accessKeyId ?? ""}
                onChange={(e) => setDraft({ ...draft, accessKeyId: e.target.value })}
              />
            </div>
            <div className="field">
              <label htmlFor="sk">Secret access key</label>
              <input
                id="sk"
                type="password"
                autoComplete="off"
                value={draft.secretAccessKey ?? ""}
                onChange={(e) => setDraft({ ...draft, secretAccessKey: e.target.value })}
              />
            </div>
            <div className="field">
              <label htmlFor="st">Session token (optional)</label>
              <input
                id="st"
                type="password"
                autoComplete="off"
                value={draft.sessionToken ?? ""}
                onChange={(e) => setDraft({ ...draft, sessionToken: e.target.value })}
              />
            </div>
          </>
        )}

        {tab === "local" && (
          <>
            <div style={{ display: "flex", gap: 8, marginBottom: 12 }}>
              <button type="button" className="btn btn-ghost" onClick={() => applyLocalPreset("dynamodbLocal")}>
                DynamoDB Local
              </button>
              <button type="button" className="btn btn-ghost" onClick={() => applyLocalPreset("localstack")}>
                LocalStack
              </button>
            </div>
            <div className="field">
              <label htmlFor="endpoint">Endpoint URL</label>
              <input
                id="endpoint"
                value={draft.endpointUrl ?? ""}
                onChange={(e) => setDraft({ ...draft, endpointUrl: e.target.value })}
                placeholder="http://localhost:8000"
              />
            </div>
          </>
        )}

        <details className="manual-sso" style={{ marginTop: 12 }}>
          <summary>Manual AWS SSO (no ~/.aws/config)</summary>
          {!manualSSO ? (
            <button
              type="button"
              className="btn btn-ghost"
              style={{ marginTop: 8 }}
              onClick={() => setManualSSO(true)}
            >
              Enter SSO Start URL &amp; region
            </button>
          ) : (
            <>
              <div className="field">
                <label htmlFor="sso-url">SSO Start URL</label>
                <input
                  id="sso-url"
                  value={manualStartUrl}
                  onChange={(e) => setManualStartUrl(e.target.value)}
                  placeholder="https://my-org.awsapps.com/start"
                />
              </div>
              <div className="field">
                <label htmlFor="sso-reg">SSO Region</label>
                <select
                  id="sso-reg"
                  value={manualSsoRegion}
                  onChange={(e) => setManualSsoRegion(e.target.value)}
                >
                  {AWS_REGIONS.map((r) => (
                    <option key={r} value={r}>
                      {r}
                    </option>
                  ))}
                </select>
              </div>
              {!manualSsoStarted ? (
                <button
                  type="button"
                  className="btn btn-primary"
                  disabled={!manualStartUrl.trim()}
                  onClick={() => setManualSsoStarted(true)}
                >
                  Start device login
                </button>
              ) : (
              <SSOLoginPanel
                manual
                manualStartUrl={manualStartUrl}
                manualRegion={manualSsoRegion}
                requireAccountPick
                onClose={() => {
                  setManualSSO(false);
                  setManualSsoStarted(false);
                }}
                onConnected={(spec) => {
                  const next = { ...spec, region: draft.region || manualSsoRegion };
                  setDraft(next);
                  setTab("credentials");
                  void (async () => {
                    try {
                      const result = await testConnection(next);
                      onConnect(next, result);
                    } catch (e) {
                      setMessage({
                        kind: "error",
                        text: e instanceof Error ? e.message : String(e),
                      });
                    }
                  })();
                }}
              />
              )}
            </>
          )}
        </details>

        <div style={{ display: "flex", gap: 8, marginTop: 16 }}>
          <button type="button" className="btn btn-primary" disabled={testing} onClick={handleTest}>
            {testing ? "Testing…" : "Test & connect"}
          </button>
          <button type="button" className="btn" onClick={onClose}>
            Close
          </button>
        </div>

        {message && (
          <div className={`alert ${message.kind}`}>
            {message.text.split("\n").map((line, i) => (
              <p key={i} style={{ margin: i === 0 ? 0 : "8px 0 0" }}>
                {line.startsWith("Run:") ? (
                  <>
                    Run: <code>{line.replace("Run: ", "")}</code>
                  </>
                ) : (
                  line
                )}
              </p>
            ))}
            {message.kind === "error" &&
              message.text.includes("SSO") &&
              draft.profile &&
              selectedSso && (
                <button
                  type="button"
                  className="btn btn-primary btn-sm"
                  style={{ marginTop: 8 }}
                  onClick={() => setSsoProfile(draft.profile ?? null)}
                >
                  Sign in with AWS SSO
                </button>
              )}
          </div>
        )}
      </div>
    </div>
  );
}