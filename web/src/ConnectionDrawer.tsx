import { useEffect, useState } from "react";
import { fetchProfiles, testConnection, SSOAuthError } from "./api";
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

interface Props {
  open: boolean;
  onClose: () => void;
  connection: ConnectionSpec;
  onConnect: (spec: ConnectionSpec, test: ConnectionTestResult | null) => void;
}

export function ConnectionDrawer({ open, onClose, connection, onConnect }: Props) {
  const [tab, setTab] = useState<ConnectionSpec["mode"]>(connection.mode);
  const [draft, setDraft] = useState<ConnectionSpec>(connection);
  const [profiles, setProfiles] = useState<ProfileSummary[]>([]);
  const [testing, setTesting] = useState(false);
  const [message, setMessage] = useState<{ kind: "success" | "error"; text: string } | null>(null);
  const [environmentTag, setEnvironmentTag] = useState<EnvironmentTag>("auto");

  useEffect(() => {
    if (open) {
      setDraft(connection);
      setTab(connection.mode);
      setEnvironmentTag(loadEnvironmentTag(connection));
      fetchProfiles()
        .then(setProfiles)
        .catch(() => setProfiles([]));
    }
  }, [open, connection]);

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
          text: `${e.message}\nRun: ${e.remediation}`,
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

  return (
    <div className="drawer-backdrop" onClick={onClose} role="presentation">
      <div className="drawer" onClick={(e) => e.stopPropagation()} role="dialog">
        <h2>Connection</h2>
        <div className="tabs">
          {(["profile", "credentials", "local"] as const).map((m) => (
            <button
              key={m}
              type="button"
              className={tab === m ? "active" : ""}
              onClick={() => setTab(m)}
            >
              {m === "profile" ? "AWS Profile" : m === "credentials" ? "Keys" : "Local"}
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
            {profiles
              .filter((p) => p.name === draft.profile && p.sso)
              .map((p) => (
                <span key={p.name} className="sso-tag">
                  SSO
                </span>
              ))}
          </div>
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
          </div>
        )}
      </div>
    </div>
  );
}