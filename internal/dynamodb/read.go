package dynamodb

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	dtypes "github.com/codenamecreate/dyno_data/internal/types"
)

const DefaultReadLimit int32 = 50
const MaxReadLimit int32 = 100

// QueryInput is the request body for table Query.
type QueryInput struct {
	IndexName          string          `json:"indexName,omitempty"` // empty = base table
	Key                QueryKeyInput   `json:"key"`
	Filters            []FilterRule    `json:"filters,omitempty"`
	ScanIndexForward   *bool           `json:"scanIndexForward,omitempty"`
	Limit              int32           `json:"limit,omitempty"`
	ExclusiveStartKey  dtypes.ItemJSON `json:"exclusiveStartKey,omitempty"`
}

// ScanInput is the request body for table Scan.
type ScanInput struct {
	IndexName         string          `json:"indexName,omitempty"`
	Filters           []FilterRule    `json:"filters,omitempty"`
	Limit             int32           `json:"limit,omitempty"`
	ExclusiveStartKey dtypes.ItemJSON `json:"exclusiveStartKey,omitempty"`
}

// ConsumedCapacityJSON summarizes capacity units for one request.
type ConsumedCapacityJSON struct {
	CapacityUnits float64 `json:"capacityUnits,omitempty"`
	ReadUnits     float64 `json:"readCapacityUnits,omitempty"`
	WriteUnits    float64 `json:"writeCapacityUnits,omitempty"`
	TableName     string  `json:"tableName,omitempty"`
}

// ReadPage is one page of Query/Scan results.
type ReadPage struct {
	Items            []dtypes.ItemJSON      `json:"items"`
	LastEvaluatedKey dtypes.ItemJSON        `json:"lastEvaluatedKey,omitempty"`
	Count            int32                  `json:"count"`
	ScannedCount     int32                  `json:"scannedCount"`
	ConsumedCapacity *ConsumedCapacityJSON  `json:"consumedCapacity,omitempty"`
	DurationMs       int64                  `json:"durationMs"`
}

func normalizeLimit(limit int32) int32 {
	if limit <= 0 {
		return DefaultReadLimit
	}
	if limit > MaxReadLimit {
		return MaxReadLimit
	}
	return limit
}

// Query runs a DynamoDB Query with typed results.
func (s *Service) Query(ctx context.Context, tableName string, in QueryInput) (*ReadPage, error) {
	start := time.Now()
	keyExpr, err := CompileQueryKeyCondition(in.Key)
	if err != nil {
		return nil, err
	}
	filterExpr, err := CompileFilterRules(in.Filters)
	if err != nil {
		return nil, err
	}

	req := &dynamodb.QueryInput{
		TableName:              &tableName,
		KeyConditionExpression: &keyExpr.Expression,
		ExpressionAttributeNames: keyExpr.ExpressionAttributeNames,
		ExpressionAttributeValues: keyExpr.ExpressionAttributeValues,
		ReturnConsumedCapacity: types.ReturnConsumedCapacityTotal,
		Limit:                  aws.Int32(normalizeLimit(in.Limit)),
	}
	if in.IndexName != "" {
		req.IndexName = &in.IndexName
	}
	if in.ScanIndexForward != nil {
		req.ScanIndexForward = in.ScanIndexForward
	}
	if filterExpr != nil {
		req.FilterExpression = &filterExpr.Expression
		req.ExpressionAttributeNames = mergeNames(req.ExpressionAttributeNames, filterExpr.ExpressionAttributeNames)
		req.ExpressionAttributeValues = mergeValues(req.ExpressionAttributeValues, filterExpr.ExpressionAttributeValues)
	}
	if len(in.ExclusiveStartKey) > 0 {
		esk, err := dtypes.ItemToSDK(in.ExclusiveStartKey)
		if err != nil {
			return nil, err
		}
		req.ExclusiveStartKey = esk
	}

	out, err := s.DDB.Query(ctx, req)
	if err != nil {
		return nil, err
	}
	return mapReadOutput(out.Items, out.LastEvaluatedKey, out.Count, out.ScannedCount, out.ConsumedCapacity, start)
}

// Scan runs a DynamoDB Scan with typed results.
func (s *Service) Scan(ctx context.Context, tableName string, in ScanInput) (*ReadPage, error) {
	start := time.Now()
	filterExpr, err := CompileFilterRules(in.Filters)
	if err != nil {
		return nil, err
	}

	req := &dynamodb.ScanInput{
		TableName:              &tableName,
		ReturnConsumedCapacity: types.ReturnConsumedCapacityTotal,
		Limit:                  aws.Int32(normalizeLimit(in.Limit)),
	}
	if in.IndexName != "" {
		req.IndexName = &in.IndexName
	}
	if filterExpr != nil {
		req.FilterExpression = &filterExpr.Expression
		req.ExpressionAttributeNames = filterExpr.ExpressionAttributeNames
		req.ExpressionAttributeValues = filterExpr.ExpressionAttributeValues
	}
	if len(in.ExclusiveStartKey) > 0 {
		esk, err := dtypes.ItemToSDK(in.ExclusiveStartKey)
		if err != nil {
			return nil, err
		}
		req.ExclusiveStartKey = esk
	}

	out, err := s.DDB.Scan(ctx, req)
	if err != nil {
		return nil, err
	}
	return mapReadOutput(out.Items, out.LastEvaluatedKey, out.Count, out.ScannedCount, out.ConsumedCapacity, start)
}

func mapReadOutput(
	items []map[string]types.AttributeValue,
	lastKey map[string]types.AttributeValue,
	count, scanned int32,
	cc *types.ConsumedCapacity,
	start time.Time,
) (*ReadPage, error) {
	jsonItems, err := dtypes.ItemsFromSDK(items)
	if err != nil {
		return nil, err
	}
	page := &ReadPage{
		Items:      jsonItems,
		DurationMs: time.Since(start).Milliseconds(),
	}
	page.Count = count
	page.ScannedCount = scanned
	if len(lastKey) > 0 {
		lek, err := dtypes.ItemFromSDK(lastKey)
		if err != nil {
			return nil, err
		}
		page.LastEvaluatedKey = lek
	}
	if cc != nil {
		page.ConsumedCapacity = &ConsumedCapacityJSON{
			TableName: aws.ToString(cc.TableName),
		}
		if cc.CapacityUnits != nil {
			page.ConsumedCapacity.CapacityUnits = *cc.CapacityUnits
		}
		if cc.ReadCapacityUnits != nil {
			page.ConsumedCapacity.ReadUnits = *cc.ReadCapacityUnits
		}
		if cc.WriteCapacityUnits != nil {
			page.ConsumedCapacity.WriteUnits = *cc.WriteCapacityUnits
		}
	}
	return page, nil
}

func mergeNames(a, b map[string]string) map[string]string {
	if len(b) == 0 {
		return a
	}
	out := make(map[string]string, len(a)+len(b))
	for k, v := range a {
		out[k] = v
	}
	for k, v := range b {
		out[k] = v
	}
	return out
}

func mergeValues(a, b map[string]types.AttributeValue) map[string]types.AttributeValue {
	if len(b) == 0 {
		return a
	}
	out := make(map[string]types.AttributeValue, len(a)+len(b))
	for k, v := range a {
		out[k] = v
	}
	for k, v := range b {
		out[k] = v
	}
	return out
}