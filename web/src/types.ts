export type ConnectionMode = "profile" | "credentials" | "local" | "env";

export interface ConnectionSpec {
  mode: ConnectionMode;
  profile?: string;
  region: string;
  endpointUrl?: string;
  accessKeyId?: string;
  secretAccessKey?: string;
  sessionToken?: string;
  readOnly?: boolean;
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

export type AttrJSON = Record<string, unknown>;
export type ItemJSON = Record<string, AttrJSON>;

export type FilterOperator =
  | "="
  | "!="
  | "<"
  | "<="
  | ">"
  | ">="
  | "contains"
  | "begins_with"
  | "attribute_exists"
  | "attribute_not_exists";

export interface FilterRule {
  attribute: string;
  operator: FilterOperator;
  value?: AttrJSON;
}

export type SortKeyOperator = "=" | "<" | "<=" | ">" | ">=" | "begins_with" | "between";

export interface SortKeyCondition {
  attribute: string;
  operator: SortKeyOperator;
  value?: AttrJSON;
  valueTo?: AttrJSON;
}

export interface QueryRequest {
  indexName?: string;
  key: {
    partitionKeyAttribute: string;
    partitionKeyValue: AttrJSON;
    sortKey?: SortKeyCondition;
  };
  filters?: FilterRule[];
  scanIndexForward?: boolean;
  limit?: number;
  exclusiveStartKey?: ItemJSON;
}

export interface ScanRequest {
  indexName?: string;
  filters?: FilterRule[];
  limit?: number;
  exclusiveStartKey?: ItemJSON;
}

export interface ConsumedCapacity {
  capacityUnits?: number;
  readCapacityUnits?: number;
  writeCapacityUnits?: number;
  tableName?: string;
}

export interface ReadPage {
  items: ItemJSON[];
  lastEvaluatedKey?: ItemJSON;
  count: number;
  scannedCount: number;
  consumedCapacity?: ConsumedCapacity;
  durationMs: number;
}

export interface SeedLocalResult {
  tableName: string;
  createdTable: boolean;
  itemsSeeded: number;
}

export interface MutationResult {
  item?: ItemJSON;
  consumedCapacity?: ConsumedCapacity;
  durationMs: number;
}

export interface ImportResult {
  importedCount: number;
  failedCount: number;
  unprocessedCount: number;
  durationMs: number;
}

export interface BatchDeleteResult {
  deletedCount: number;
  unprocessedCount: number;
  consumedCapacity?: ConsumedCapacity;
  durationMs: number;
}

export interface BatchDeleteRequest {
  keys: ItemJSON[];
}

export interface PutItemRequest {
  item: ItemJSON;
  onlyIfNotExists?: boolean;
  partitionKeyAttribute: string;
  sortKeyAttribute?: string;
  condition?: WriteConditionInput;
}

export interface ExpectedValueInput {
  value?: AttrJSON;
  absent?: boolean;
}

export interface CustomConditionInput {
  conditionExpression: string;
  expressionAttributeNames?: Record<string, string>;
  expressionAttributeValues?: Record<string, AttrJSON>;
}

export interface WriteConditionInput {
  expectedValues?: Record<string, ExpectedValueInput>;
  custom?: CustomConditionInput;
}

export interface UpdateItemRequest {
  key: ItemJSON;
  changes: {
    set?: Record<string, AttrJSON>;
    remove?: string[];
  };
  condition?: WriteConditionInput;
}

export interface DeleteItemRequest {
  key: ItemJSON;
}

export interface ImportItemsRequest {
  items: unknown[];
  format?: "dynamodb" | "plain";
}

export type DynamoAttrType = "S" | "N" | "BOOL" | "NULL" | "SS" | "NS" | "B" | "L" | "M";

export interface PartiQLRequest {
  statement: string;
  parameters?: AttrJSON[];
  limit?: number;
  nextToken?: string;
  consistentRead?: boolean;
}

export interface PartiQLResult {
  items: ItemJSON[];
  nextToken?: string;
  count: number;
  consumedCapacity?: ConsumedCapacity;
  durationMs: number;
  isWrite: boolean;
}

export type ExportFormat = "csv" | "dynamodb_json" | "plain_json";

export interface TableExportRequest {
  format: ExportFormat;
  indexName?: string;
  filters?: FilterRule[];
  columns?: string[];
  maxItems?: number;
}

export interface ConditionFailedErrorBody {
  error: {
    code: "condition_failed";
    message: string;
  };
}