export type ConnectionMode = "profile" | "credentials" | "local";

export interface ConnectionSpec {
  mode: ConnectionMode;
  profile?: string;
  region: string;
  endpointUrl?: string;
  accessKeyId?: string;
  secretAccessKey?: string;
  sessionToken?: string;
}

export interface ProfileSummary {
  name: string;
  region?: string;
  sso: boolean;
  source: string;
  isDefault: boolean;
}

export interface ConnectionTestResult {
  source: string;
  accountId?: string;
  arn?: string;
  userId?: string;
  region: string;
  local: boolean;
  tableCount?: number;
}

export interface ListTablesPage {
  tableNames: string[];
  lastEvaluatedTableName?: string;
}

export interface TableDescription {
  tableName: string;
  tableStatus?: string;
  billingMode?: string;
  itemCount?: number;
  tableSizeBytes?: number;
  keySchema: { attributeName: string; keyType: string }[];
  attributeDefinitions: { attributeName: string; attributeType: string }[];
  globalSecondaryIndexes?: IndexDescription[];
  localSecondaryIndexes?: IndexDescription[];
  ttl?: { enabled: boolean; attributeName?: string };
  streamEnabled: boolean;
}

export interface IndexDescription {
  indexName: string;
  indexStatus?: string;
  keySchema: { attributeName: string; keyType: string }[];
  projection?: string;
  itemCount?: number;
  sizeBytes?: number;
}

export interface SSOErrorBody {
  error: {
    code: string;
    message: string;
    remediation: string;
    profile?: string;
  };
}