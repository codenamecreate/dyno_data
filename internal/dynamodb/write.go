package dynamodb

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	dtypes "github.com/codenamecreate/dyno_data/internal/types"
)

const batchWriteSize = 25
const maxBatchRetries = 5

// PutItemInput is the API body for PutItem.
type PutItemInput struct {
	Item                   dtypes.ItemJSON `json:"item"`
	OnlyIfNotExists        bool            `json:"onlyIfNotExists,omitempty"`
	PartitionKeyAttribute  string          `json:"partitionKeyAttribute"`
	SortKeyAttribute       string          `json:"sortKeyAttribute,omitempty"`
	Condition              *WriteConditionInput `json:"condition,omitempty"`
}

// UpdateItemInput is the API body for UpdateItem.
type UpdateItemInput struct {
	Key                dtypes.ItemJSON    `json:"key"`
	Changes            UpdateChangesInput `json:"changes"`
	Condition          *WriteConditionInput `json:"condition,omitempty"`
}

// DeleteItemInput is the API body for DeleteItem.
type DeleteItemInput struct {
	Key dtypes.ItemJSON `json:"key"`
}

// ImportItemsInput bulk-imports items via BatchWriteItem.
type ImportItemsInput struct {
	Items []json.RawMessage `json:"items"`
	Format string `json:"format,omitempty"` // empty or "dynamodb"; "plain" for plain JSON objects
}

// MutationResult is the response for single-item writes.
type MutationResult struct {
	Item              dtypes.ItemJSON        `json:"item,omitempty"`
	ConsumedCapacity  *ConsumedCapacityJSON  `json:"consumedCapacity,omitempty"`
	DurationMs        int64                  `json:"durationMs"`
}

// ImportResult summarizes a bulk import.
type ImportResult struct {
	ImportedCount     int   `json:"importedCount"`
	FailedCount       int   `json:"failedCount"`
	UnprocessedCount  int   `json:"unprocessedCount"`
	DurationMs        int64 `json:"durationMs"`
}

// BatchDeleteItemsInput deletes multiple items by key.
type BatchDeleteItemsInput struct {
	Keys []dtypes.ItemJSON `json:"keys"`
}

// BatchDeleteResult summarizes a bulk delete.
type BatchDeleteResult struct {
	DeletedCount       int                   `json:"deletedCount"`
	UnprocessedCount   int                   `json:"unprocessedCount"`
	ConsumedCapacity   *ConsumedCapacityJSON `json:"consumedCapacity,omitempty"`
	DurationMs         int64                 `json:"durationMs"`
}

// batchWriteAPI is satisfied by *dynamodb.Client; used for retry tests.
type batchWriteAPI interface {
	BatchWriteItem(ctx context.Context, params *dynamodb.BatchWriteItemInput, optFns ...func(*dynamodb.Options)) (*dynamodb.BatchWriteItemOutput, error)
}

// PutItem writes one item.
func (s *Service) PutItem(ctx context.Context, tableName string, in PutItemInput) (*MutationResult, error) {
	start := time.Now()
	item, err := dtypes.ItemToSDK(in.Item)
	if err != nil {
		return nil, err
	}
	req := &dynamodb.PutItemInput{
		TableName:              &tableName,
		Item:                   item,
		ReturnConsumedCapacity: types.ReturnConsumedCapacityTotal,
	}
	var condBundles []*ExpressionBundle
	if in.OnlyIfNotExists {
		if in.PartitionKeyAttribute == "" {
			return nil, fmt.Errorf("partitionKeyAttribute required when onlyIfNotExists is true")
		}
		cond := "attribute_not_exists(#pk)"
		condBundles = append(condBundles, &ExpressionBundle{
			Expression:               cond,
			ExpressionAttributeNames: map[string]string{"#pk": in.PartitionKeyAttribute},
		})
	}
	writeCond, err := CompileWriteCondition(in.Condition)
	if err != nil {
		return nil, err
	}
	if writeCond != nil {
		condBundles = append(condBundles, writeCond)
	}
	combined, err := CombineConditionBundles(condBundles...)
	if err != nil {
		return nil, err
	}
	if combined != nil {
		req.ConditionExpression = &combined.Expression
		req.ExpressionAttributeNames = combined.ExpressionAttributeNames
		req.ExpressionAttributeValues = combined.ExpressionAttributeValues
	}
	out, err := s.DDB.PutItem(ctx, req)
	if err != nil {
		return nil, err
	}
	ij, err := dtypes.ItemFromSDK(item)
	if err != nil {
		return nil, err
	}
	res := &MutationResult{
		Item:       ij,
		DurationMs: time.Since(start).Milliseconds(),
	}
	if out.ConsumedCapacity != nil {
		res.ConsumedCapacity = mapWriteCapacity(out.ConsumedCapacity)
	}
	return res, nil
}

// UpdateItem applies SET/REMOVE changes and returns ALL_NEW.
func (s *Service) UpdateItem(ctx context.Context, tableName string, in UpdateItemInput) (*MutationResult, error) {
	start := time.Now()
	key, err := dtypes.ItemToSDK(in.Key)
	if err != nil {
		return nil, err
	}
	expr, err := CompileUpdateChanges(in.Changes)
	if err != nil {
		return nil, err
	}
	req := &dynamodb.UpdateItemInput{
		TableName:                 &tableName,
		Key:                       key,
		UpdateExpression:          &expr.Expression,
		ExpressionAttributeNames:  expr.ExpressionAttributeNames,
		ExpressionAttributeValues: expr.ExpressionAttributeValues,
		ReturnValues:              types.ReturnValueAllNew,
		ReturnConsumedCapacity:    types.ReturnConsumedCapacityTotal,
	}
	writeCond, err := CompileWriteCondition(in.Condition)
	if err != nil {
		return nil, err
	}
	if writeCond != nil {
		req.ConditionExpression = &writeCond.Expression
		req.ExpressionAttributeNames = mergeNames(req.ExpressionAttributeNames, writeCond.ExpressionAttributeNames)
		req.ExpressionAttributeValues = mergeValues(req.ExpressionAttributeValues, writeCond.ExpressionAttributeValues)
	}
	out, err := s.DDB.UpdateItem(ctx, req)
	if err != nil {
		return nil, err
	}
	updated, err := dtypes.ItemFromSDK(out.Attributes)
	if err != nil {
		return nil, err
	}
	res := &MutationResult{
		Item:       updated,
		DurationMs: time.Since(start).Milliseconds(),
	}
	if out.ConsumedCapacity != nil {
		res.ConsumedCapacity = mapWriteCapacity(out.ConsumedCapacity)
	}
	return res, nil
}

// DeleteItem removes one item by key.
func (s *Service) DeleteItem(ctx context.Context, tableName string, in DeleteItemInput) (*MutationResult, error) {
	start := time.Now()
	key, err := dtypes.ItemToSDK(in.Key)
	if err != nil {
		return nil, err
	}
	out, err := s.DDB.DeleteItem(ctx, &dynamodb.DeleteItemInput{
		TableName:              &tableName,
		Key:                    key,
		ReturnConsumedCapacity: types.ReturnConsumedCapacityTotal,
	})
	if err != nil {
		return nil, err
	}
	res := &MutationResult{DurationMs: time.Since(start).Milliseconds()}
	if out.ConsumedCapacity != nil {
		res.ConsumedCapacity = mapWriteCapacity(out.ConsumedCapacity)
	}
	return res, nil
}

// BatchDeleteItems removes items by key via BatchWriteItem delete requests.
func (s *Service) BatchDeleteItems(ctx context.Context, tableName string, in BatchDeleteItemsInput) (*BatchDeleteResult, error) {
	start := time.Now()
	if len(in.Keys) == 0 {
		return &BatchDeleteResult{DurationMs: time.Since(start).Milliseconds()}, nil
	}
	deleted, unprocessed, cc, err := batchWriteDeleteItems(ctx, s.DDB, tableName, in.Keys)
	if err != nil {
		return nil, err
	}
	return &BatchDeleteResult{
		DeletedCount:     deleted,
		UnprocessedCount: unprocessed,
		ConsumedCapacity: cc,
		DurationMs:       time.Since(start).Milliseconds(),
	}, nil
}

// ImportItems bulk-writes items with chunking and backoff on unprocessed keys.
func (s *Service) ImportItems(ctx context.Context, tableName string, in ImportItemsInput) (*ImportResult, error) {
	start := time.Now()
	items, err := decodeImportItems(in)
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return &ImportResult{DurationMs: time.Since(start).Milliseconds()}, nil
	}

	written, unprocessed, failed, err := batchWritePutItems(ctx, s.DDB, tableName, items)
	if err != nil {
		return nil, err
	}
	return &ImportResult{
		ImportedCount:    written,
		FailedCount:      failed,
		UnprocessedCount: unprocessed,
		DurationMs:       time.Since(start).Milliseconds(),
	}, nil
}

func decodeImportItems(in ImportItemsInput) ([]dtypes.ItemJSON, error) {
	out := make([]dtypes.ItemJSON, 0, len(in.Items))
	format := in.Format
	if format == "" {
		format = "dynamodb"
	}
	for i, raw := range in.Items {
		switch format {
		case "dynamodb":
			var ij dtypes.ItemJSON
			if err := json.Unmarshal(raw, &ij); err != nil {
				return nil, fmt.Errorf("item %d: %w", i, err)
			}
			out = append(out, ij)
		case "plain":
			var m map[string]any
			if err := json.Unmarshal(raw, &m); err != nil {
				return nil, fmt.Errorf("item %d: %w", i, err)
			}
			ij, err := dtypes.ItemFromPlainMap(m)
			if err != nil {
				return nil, fmt.Errorf("item %d: %w", i, err)
			}
			out = append(out, ij)
		default:
			return nil, fmt.Errorf("unknown import format %q", format)
		}
	}
	return out, nil
}

func batchWriteDeleteItems(
	ctx context.Context,
	api batchWriteAPI,
	tableName string,
	keys []dtypes.ItemJSON,
) (deleted, unprocessed int, cc *ConsumedCapacityJSON, err error) {
	writes := make([]types.WriteRequest, 0, len(keys))
	for _, keyJSON := range keys {
		key, convErr := dtypes.ItemToSDK(keyJSON)
		if convErr != nil {
			return 0, 0, nil, convErr
		}
		writes = append(writes, types.WriteRequest{
			DeleteRequest: &types.DeleteRequest{Key: key},
		})
	}
	pending := writes
	var agg *ConsumedCapacityJSON
	for attempt := 0; len(pending) > 0 && attempt <= maxBatchRetries; attempt++ {
		if attempt > 0 {
			sleepBatchBackoff(attempt)
		}
		var next []types.WriteRequest
		for i := 0; i < len(pending); i += batchWriteSize {
			end := i + batchWriteSize
			if end > len(pending) {
				end = len(pending)
			}
			chunk := pending[i:end]
			out, callErr := api.BatchWriteItem(ctx, &dynamodb.BatchWriteItemInput{
				RequestItems:           map[string][]types.WriteRequest{tableName: chunk},
				ReturnConsumedCapacity: types.ReturnConsumedCapacityTotal,
			})
			if callErr != nil {
				return deleted, unprocessed, agg, callErr
			}
			if len(out.ConsumedCapacity) > 0 {
				mapped := mapWriteCapacity(&out.ConsumedCapacity[0])
				agg = mergeWriteCapacity(agg, mapped)
			}
			unproc := out.UnprocessedItems[tableName]
			deleted += len(chunk) - len(unproc)
			if len(unproc) > 0 {
				next = append(next, unproc...)
			}
		}
		pending = next
	}
	unprocessed = len(pending)
	return deleted, unprocessed, agg, nil
}

func mergeWriteCapacity(a, b *ConsumedCapacityJSON) *ConsumedCapacityJSON {
	if b == nil {
		return a
	}
	if a == nil {
		return b
	}
	out := *a
	out.CapacityUnits += b.CapacityUnits
	out.WriteUnits += b.WriteUnits
	out.ReadUnits += b.ReadUnits
	return &out
}

func batchWritePutItems(ctx context.Context, api batchWriteAPI, tableName string, items []dtypes.ItemJSON) (written, unprocessed, failed int, err error) {
	writes := make([]types.WriteRequest, 0, len(items))
	for _, ij := range items {
		item, convErr := dtypes.ItemToSDK(ij)
		if convErr != nil {
			failed++
			continue
		}
		writes = append(writes, types.WriteRequest{
			PutRequest: &types.PutRequest{Item: item},
		})
	}
	pending := writes
	for attempt := 0; len(pending) > 0 && attempt <= maxBatchRetries; attempt++ {
		if attempt > 0 {
			sleepBatchBackoff(attempt)
		}
		var next []types.WriteRequest
		for i := 0; i < len(pending); i += batchWriteSize {
			end := i + batchWriteSize
			if end > len(pending) {
				end = len(pending)
			}
			chunk := pending[i:end]
			out, callErr := api.BatchWriteItem(ctx, &dynamodb.BatchWriteItemInput{
				RequestItems: map[string][]types.WriteRequest{tableName: chunk},
			})
			if callErr != nil {
				return written, unprocessed, failed, callErr
			}
			unproc := out.UnprocessedItems[tableName]
			written += len(chunk) - len(unproc)
			if len(unproc) > 0 {
				next = append(next, unproc...)
			}
		}
		pending = next
	}
	unprocessed = len(pending)
	return written, unprocessed, failed, nil
}

func chunkItems(items []dtypes.ItemJSON, size int) [][]dtypes.ItemJSON {
	if size <= 0 {
		size = batchWriteSize
	}
	var chunks [][]dtypes.ItemJSON
	for i := 0; i < len(items); i += size {
		end := i + size
		if end > len(items) {
			end = len(items)
		}
		chunks = append(chunks, items[i:end])
	}
	return chunks
}

func sleepBatchBackoff(attempt int) {
	d := time.Duration(1<<uint(attempt-1)) * 50 * time.Millisecond
	if d > 2*time.Second {
		d = 2 * time.Second
	}
	time.Sleep(d)
}

func mapWriteCapacity(cc *types.ConsumedCapacity) *ConsumedCapacityJSON {
	if cc == nil {
		return nil
	}
	out := &ConsumedCapacityJSON{TableName: aws.ToString(cc.TableName)}
	if cc.CapacityUnits != nil {
		out.CapacityUnits = *cc.CapacityUnits
	}
	if cc.WriteCapacityUnits != nil {
		out.WriteUnits = *cc.WriteCapacityUnits
	}
	if cc.ReadCapacityUnits != nil {
		out.ReadUnits = *cc.ReadCapacityUnits
	}
	return out
}