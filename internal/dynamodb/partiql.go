package dynamodb

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	dtypes "github.com/codenamecreate/dyno_data/internal/types"
)

// PartiQLInput is the request body for ExecuteStatement.
type PartiQLInput struct {
	Statement       string           `json:"statement"`
	Parameters      []dtypes.AttrJSON `json:"parameters,omitempty"`
	Limit           int32            `json:"limit,omitempty"`
	NextToken       string           `json:"nextToken,omitempty"`
	ConsistentRead  *bool            `json:"consistentRead,omitempty"`
}

// PartiQLResult is the response from ExecuteStatement.
type PartiQLResult struct {
	Items            []dtypes.ItemJSON     `json:"items"`
	NextToken        string                `json:"nextToken,omitempty"`
	Count            int32                 `json:"count"`
	ConsumedCapacity *ConsumedCapacityJSON `json:"consumedCapacity,omitempty"`
	DurationMs       int64                 `json:"durationMs"`
	IsWrite          bool                  `json:"isWrite"`
}

type executeStatementAPI interface {
	ExecuteStatement(ctx context.Context, params *dynamodb.ExecuteStatementInput, optFns ...func(*dynamodb.Options)) (*dynamodb.ExecuteStatementOutput, error)
}

// ExecutePartiQL runs a PartiQL statement via ExecuteStatement.
func ExecutePartiQL(ctx context.Context, api executeStatementAPI, in PartiQLInput) (*PartiQLResult, error) {
	start := time.Now()
	isWrite := PartiQLIsWrite(in.Statement)

	params := []types.AttributeValue{}
	for i, aj := range in.Parameters {
		av, err := dtypes.AttrToSDK(aj)
		if err != nil {
			return nil, err
		}
		params = append(params, av)
		if len(aj) == 0 {
			_ = i
		}
	}

	req := &dynamodb.ExecuteStatementInput{
		Statement:              aws.String(in.Statement),
		Parameters:             params,
		ReturnConsumedCapacity: types.ReturnConsumedCapacityTotal,
	}
	if in.Limit > 0 {
		req.Limit = aws.Int32(in.Limit)
	}
	if in.NextToken != "" {
		req.NextToken = aws.String(in.NextToken)
	}
	if in.ConsistentRead != nil {
		req.ConsistentRead = in.ConsistentRead
	}

	out, err := api.ExecuteStatement(ctx, req)
	if err != nil {
		return nil, err
	}

	items, err := dtypes.ItemsFromSDK(out.Items)
	if err != nil {
		return nil, err
	}

	res := &PartiQLResult{
		Items:      items,
		Count:      int32(len(items)),
		DurationMs: time.Since(start).Milliseconds(),
		IsWrite:    isWrite,
	}
	if out.NextToken != nil {
		res.NextToken = *out.NextToken
	}
	if out.ConsumedCapacity != nil {
		res.ConsumedCapacity = mapWriteCapacity(out.ConsumedCapacity)
	}
	return res, nil
}

// ExecutePartiQLService is a convenience wrapper on Service.
func (s *Service) ExecutePartiQL(ctx context.Context, in PartiQLInput) (*PartiQLResult, error) {
	return ExecutePartiQL(ctx, s.DDB, in)
}