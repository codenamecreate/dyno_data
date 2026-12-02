package api

import (
	"context"
	"io"

	awsinternal "github.com/codenamecreate/dyno_data/internal/aws"
	ddb "github.com/codenamecreate/dyno_data/internal/dynamodb"
)

// TableAPI is the DynamoDB operations surface used by HTTP handlers.
type TableAPI interface {
	TestConnection(ctx context.Context, local bool, region string) (*ddb.ConnectionTestResult, error)
	ListTables(ctx context.Context, in ddb.ListTablesInput) (*ddb.ListTablesPage, error)
	DescribeTable(ctx context.Context, tableName string) (*ddb.TableDescription, error)
	Query(ctx context.Context, tableName string, in ddb.QueryInput) (*ddb.ReadPage, error)
	Scan(ctx context.Context, tableName string, in ddb.ScanInput) (*ddb.ReadPage, error)
	SeedLocalSample(ctx context.Context) (*ddb.SeedLocalResult, error)
	PutItem(ctx context.Context, tableName string, in ddb.PutItemInput) (*ddb.MutationResult, error)
	UpdateItem(ctx context.Context, tableName string, in ddb.UpdateItemInput) (*ddb.MutationResult, error)
	DeleteItem(ctx context.Context, tableName string, in ddb.DeleteItemInput) (*ddb.MutationResult, error)
	ImportItems(ctx context.Context, tableName string, in ddb.ImportItemsInput) (*ddb.ImportResult, error)
	BatchDeleteItems(ctx context.Context, tableName string, in ddb.BatchDeleteItemsInput) (*ddb.BatchDeleteResult, error)
	ExecutePartiQL(ctx context.Context, in ddb.PartiQLInput) (*ddb.PartiQLResult, error)
	StreamTableExport(ctx context.Context, tableName string, in ddb.ExportInput, w io.Writer) (*ddb.ExportStats, error)
}

// DynamoDBFactory builds a DynamoDB client from a connection spec.
type DynamoDBFactory interface {
	New(ctx context.Context, spec awsinternal.ConnectionSpec) (TableAPI, bool, error)
}

// LiveFactory loads real AWS config clients.
type LiveFactory struct{}

func (LiveFactory) New(ctx context.Context, spec awsinternal.ConnectionSpec) (TableAPI, bool, error) {
	cfg, err := awsinternal.LoadAWSConfig(ctx, spec)
	if err != nil {
		return nil, spec.IsLocalEndpoint(), err
	}
	local := spec.IsLocalEndpoint()
	return ddb.NewService(cfg, spec.EndpointURL), local, nil
}