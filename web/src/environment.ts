import type { ConnectionSpec } from "./types";
import { loadPreferences, savePreferences } from "./preferences";

export type ResolvedEnvironment = "local" | "staging" | "production";
export type EnvironmentTag = "auto" | ResolvedEnvironment;

const PROD_RE = /(prod|production)/i;
const STAGING_RE = /(stag|staging|dev|sandbox|test)/i;

export function connectionEnvironmentKey(connection: ConnectionSpec): string {
  const parts = [connection.mode, connection.profile ?? "", connection.endpointUrl ?? ""];
  return parts.join("|");
}

export function loadEnvironmentTag(connection: ConnectionSpec): EnvironmentTag {
  const prefs = loadPreferences();
  const key = connectionEnvironmentKey(connection);
  return prefs.environmentTags?.[key] ?? "auto";
}

export function saveEnvironmentTag(connection: ConnectionSpec, tag: EnvironmentTag): void {
  const prefs = loadPreferences();
  const key = connectionEnvironmentKey(connection);
  const environmentTags = { ...(prefs.environmentTags ?? {}), [key]: tag };
  savePreferences({ ...prefs, environmentTags });
}

export function resolveEnvironment(
  connection: ConnectionSpec,
  hintTableName?: string,
): ResolvedEnvironment {
  const tag = loadEnvironmentTag(connection);
  if (tag !== "auto") return tag;
  if (connection.mode === "local" || Boolean(connection.endpointUrl)) {
    return "local";
  }
  const profileHay = connection.profile ?? "";
  if (PROD_RE.test(profileHay)) return "production";
  if (hintTableName && PROD_RE.test(hintTableName)) return "production";
  if (STAGING_RE.test(profileHay)) return "staging";
  if (hintTableName && STAGING_RE.test(hintTableName)) return "staging";
  return "staging";
}

export function environmentLabel(env: ResolvedEnvironment): string {
  switch (env) {
    case "local":
      return "Local";
    case "staging":
      return "Staging / Dev";
    case "production":
      return "Production";
  }
}