package dynamodb

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/sts"
)

// Service wraps AWS DynamoDB and STS clients for table operations.
type Service struct {
	DDB *dynamodb.Client
	STS *sts.Client
}

// NewService creates DynamoDB and STS clients from an AWS config.
// endpointURL, when set, targets DynamoDB Local or LocalStack.
func NewService(cfg aws.Config, endpointURL string) *Service {
	var ddbOpts []func(*dynamodb.Options)
	if endpointURL != "" {
		ep := endpointURL
		ddbOpts = append(ddbOpts, func(o *dynamodb.Options) {
			o.BaseEndpoint = aws.String(ep)
		})
	}
	return &Service{
		DDB: dynamodb.NewFromConfig(cfg, ddbOpts...),
		STS: sts.NewFromConfig(cfg),
	}
}

// ConnectionTestResult summarizes a successful connection test.
type ConnectionTestResult struct {
	Source      string `json:"source"`
	AccountID   string `json:"accountId,omitempty"`
	ARN         string `json:"arn,omitempty"`
	UserID      string `json:"userId,omitempty"`
	Region      string `json:"region"`
	Local       bool   `json:"local"`
	TableCount  int    `json:"tableCount,omitempty"`
}

// TestConnection verifies credentials against AWS (STS) or local DynamoDB (ListTables).
func (s *Service) TestConnection(ctx context.Context, local bool, region string) (*ConnectionTestResult, error) {
	res := &ConnectionTestResult{
		Region: region,
		Local:  local,
	}
	if local {
		res.Source = "local"
		out, err := s.DDB.ListTables(ctx, &dynamodb.ListTablesInput{Limit: aws.Int32(1)})
		if err != nil {
			return nil, fmt.Errorf("list tables: %w", err)
		}
		res.TableCount = len(out.TableNames)
		return res, nil
	}
	res.Source = "aws"
	identity, err := s.STS.GetCallerIdentity(ctx, &sts.GetCallerIdentityInput{})
	if err != nil {
		return nil, err
	}
	if identity.Account != nil {
		res.AccountID = *identity.Account
	}
	if identity.Arn != nil {
		res.ARN = *identity.Arn
	}
	if identity.UserId != nil {
		res.UserID = *identity.UserId
	}
	return res, nil
}

// ListTablesInput supports pagination via ExclusiveStartTableName.
type ListTablesInput struct {
	ExclusiveStartTableName string `json:"exclusiveStartTableName,omitempty"`
	Limit                   int32  `json:"limit,omitempty"`
}

// ListTablesPage is one page of table names.
type ListTablesPage struct {
	TableNames            []string `json:"tableNames"`
	LastEvaluatedTableName string  `json:"lastEvaluatedTableName,omitempty"`
}

// ListTables returns paginated table names.
func (s *Service) ListTables(ctx context.Context, in ListTablesInput) (*ListTablesPage, error) {
	req := &dynamodb.ListTablesInput{}
	if in.ExclusiveStartTableName != "" {
		req.ExclusiveStartTableName = &in.ExclusiveStartTableName
	}
	if in.Limit > 0 {
		req.Limit = &in.Limit
	}
	out, err := s.DDB.ListTables(ctx, req)
	if err != nil {
		return nil, err
	}
	page := &ListTablesPage{TableNames: out.TableNames}
	if out.LastEvaluatedTableName != nil {
		page.LastEvaluatedTableName = *out.LastEvaluatedTableName
	}
	return page, nil
}