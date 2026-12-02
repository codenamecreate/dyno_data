import type { ConnectionSpec } from "./types";

const STORAGE_KEY = "dyno_data.preferences.v1";

export type EnvironmentTag = "auto" | "local" | "staging" | "production";

export interface StoredPreferences {
  mode?: ConnectionSpec["mode"];
  profile?: string;
  region?: string;
  endpointUrl?: string;
  readOnly?: boolean;
  environmentTags?: Record<string, EnvironmentTag>;
}

export function loadPreferences(): StoredPreferences {
  try {
    const raw = localStorage.getItem(STORAGE_KEY);
    if (!raw) return {};
    const parsed = JSON.parse(raw) as StoredPreferences;
    // Never load credentials from storage even if tampered.
    return {
      mode: parsed.mode,
      profile: parsed.profile,
      region: parsed.region,
      endpointUrl: parsed.endpointUrl,
      readOnly: parsed.readOnly,
      environmentTags: parsed.environmentTags,
    };
  } catch {
    return {};
  }
}

export function savePreferences(prefs: StoredPreferences): void {
  localStorage.setItem(STORAGE_KEY, JSON.stringify(prefs));
}

export function connectionFromPreferences(
  prefs: StoredPreferences,
  fallback: ConnectionSpec,
): ConnectionSpec {
  return {
    ...fallback,
    mode: prefs.mode ?? fallback.mode,
    profile: prefs.profile ?? fallback.profile,
    region: prefs.region ?? fallback.region,
    endpointUrl: prefs.endpointUrl ?? fallback.endpointUrl,
    // Credentials intentionally omitted — session memory only.
  };
}

export function preferencesFromConnection(
  connection: ConnectionSpec,
  readOnly: boolean,
): StoredPreferences {
  return {
    mode: connection.mode === "credentials" ? connection.mode : connection.mode,
    profile: connection.profile,
    region: connection.region,
    endpointUrl: connection.endpointUrl,
    readOnly,
  };
}