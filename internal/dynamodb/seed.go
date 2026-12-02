package dynamodb

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

const SampleTableName = "dyno_demo_orders"
const SampleGSI = "GSI1"

// SeedLocalResult summarizes a local seed operation.
type SeedLocalResult struct {
	TableName    string `json:"tableName"`
	CreatedTable bool   `json:"createdTable"`
	ItemsSeeded  int    `json:"itemsSeeded"`
}

// SeedLocalSample idempotently creates the demo table and seeds sample items.
func (s *Service) SeedLocalSample(ctx context.Context) (*SeedLocalResult, error) {
	res := &SeedLocalResult{TableName: SampleTableName}
	created, err := s.ensureSampleTable(ctx)
	if err != nil {
		return nil, err
	}
	res.CreatedTable = created

	items := sampleItems()
	n := 0
	for _, item := range items {
		_, err := s.DDB.PutItem(ctx, &dynamodb.PutItemInput{
			TableName: aws.String(SampleTableName),
			Item:      item,
		})
		if err != nil {
			return nil, fmt.Errorf("put item: %w", err)
		}
		n++
	}
	res.ItemsSeeded = n
	return res, nil
}

func (s *Service) ensureSampleTable(ctx context.Context) (created bool, err error) {
	_, err = s.DDB.DescribeTable(ctx, &dynamodb.DescribeTableInput{
		TableName: aws.String(SampleTableName),
	})
	if err == nil {
		_ = s.enableTTL(ctx)
		return false, nil
	}

	_, err = s.DDB.CreateTable(ctx, &dynamodb.CreateTableInput{
		TableName: aws.String(SampleTableName),
		BillingMode: types.BillingModePayPerRequest,
		AttributeDefinitions: []types.AttributeDefinition{
			{AttributeName: aws.String("PK"), AttributeType: types.ScalarAttributeTypeS},
			{AttributeName: aws.String("SK"), AttributeType: types.ScalarAttributeTypeS},
			{AttributeName: aws.String("GSI1PK"), AttributeType: types.ScalarAttributeTypeS},
			{AttributeName: aws.String("GSI1SK"), AttributeType: types.ScalarAttributeTypeS},
		},
		KeySchema: []types.KeySchemaElement{
			{AttributeName: aws.String("PK"), KeyType: types.KeyTypeHash},
			{AttributeName: aws.String("SK"), KeyType: types.KeyTypeRange},
		},
		GlobalSecondaryIndexes: []types.GlobalSecondaryIndex{
			{
				IndexName: aws.String(SampleGSI),
				KeySchema: []types.KeySchemaElement{
					{AttributeName: aws.String("GSI1PK"), KeyType: types.KeyTypeHash},
					{AttributeName: aws.String("GSI1SK"), KeyType: types.KeyTypeRange},
				},
				Projection: &types.Projection{ProjectionType: types.ProjectionTypeAll},
			},
		},
	})
	if err != nil {
		return false, fmt.Errorf("create table: %w", err)
	}

	if err := s.waitTableActive(ctx); err != nil {
		return false, err
	}
	if err := s.enableTTL(ctx); err != nil {
		return true, err
	}
	return true, nil
}

func (s *Service) waitTableActive(ctx context.Context) error {
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		out, err := s.DDB.DescribeTable(ctx, &dynamodb.DescribeTableInput{
			TableName: aws.String(SampleTableName),
		})
		if err != nil {
			return err
		}
		if out.Table.TableStatus == types.TableStatusActive {
			return nil
		}
		time.Sleep(500 * time.Millisecond)
	}
	return fmt.Errorf("table did not become active in time")
}

func (s *Service) enableTTL(ctx context.Context) error {
	_, err := s.DDB.UpdateTimeToLive(ctx, &dynamodb.UpdateTimeToLiveInput{
		TableName: aws.String(SampleTableName),
		TimeToLiveSpecification: &types.TimeToLiveSpecification{
			AttributeName: aws.String("expiresAt"),
			Enabled:       aws.Bool(true),
		},
	})
	return err
}

func sampleItems() []map[string]types.AttributeValue {
	now := time.Now().UTC()
	expSoon := now.Add(24 * time.Hour).Unix()
	expLater := now.Add(72 * time.Hour).Unix()

	base := func(pk, sk, gsiPK, gsiSK string, extra map[string]types.AttributeValue) map[string]types.AttributeValue {
		item := map[string]types.AttributeValue{
			"PK":     &types.AttributeValueMemberS{Value: pk},
			"SK":     &types.AttributeValueMemberS{Value: sk},
			"GSI1PK": &types.AttributeValueMemberS{Value: gsiPK},
			"GSI1SK": &types.AttributeValueMemberS{Value: gsiSK},
		}
		for k, v := range extra {
			item[k] = v
		}
		return item
	}

	items := []map[string]types.AttributeValue{
		base("CUSTOMER#cust-001", "ORDER#2024-0001", "STATUS#OPEN", "2024-01-15", map[string]types.AttributeValue{
			"status":    &types.AttributeValueMemberS{Value: "OPEN"},
			"amount":    &types.AttributeValueMemberN{Value: "129.99"},
			"bigId":     &types.AttributeValueMemberN{Value: "9007199254740993123"},
			"expiresAt": &types.AttributeValueMemberN{Value: fmt.Sprintf("%d", expSoon)},
			"tags":      &types.AttributeValueMemberSS{Value: []string{"vip", "wholesale"}},
			"qtys":      &types.AttributeValueMemberNS{Value: []string{"1", "2", "3"}},
			"active":    &types.AttributeValueMemberBOOL{Value: true},
			"note":      &types.AttributeValueMemberNULL{Value: true},
		}),
		base("CUSTOMER#cust-001", "ORDER#2024-0002", "STATUS#SHIPPED", "2024-02-01", map[string]types.AttributeValue{
			"status":    &types.AttributeValueMemberS{Value: "SHIPPED"},
			"amount":    &types.AttributeValueMemberN{Value: "45.50"},
			"expiresAt": &types.AttributeValueMemberN{Value: fmt.Sprintf("%d", expLater)},
			"payload": &types.AttributeValueMemberM{Value: map[string]types.AttributeValue{
				"carrier": &types.AttributeValueMemberS{Value: "UPS"},
				"meta": &types.AttributeValueMemberL{Value: []types.AttributeValue{
					&types.AttributeValueMemberS{Value: "fragile"},
					&types.AttributeValueMemberN{Value: "2"},
				}},
			}},
		}),
		base("CUSTOMER#cust-002", "ORDER#2024-0100", "STATUS#OPEN", "2024-03-10", map[string]types.AttributeValue{
			"status": &types.AttributeValueMemberS{Value: "OPEN"},
			"amount": &types.AttributeValueMemberN{Value: "999.00"},
			"blob":   &types.AttributeValueMemberB{Value: []byte("dyno-demo-bytes")},
		}),
		base("CUSTOMER#cust-002", "ORDER#2024-0101", "STATUS#CANCELLED", "2024-03-11", map[string]types.AttributeValue{
			"status": &types.AttributeValueMemberS{Value: "CANCELLED"},
			"reason": &types.AttributeValueMemberS{Value: "customer request"},
		}),
		base("CUSTOMER#cust-003", "ORDER#2024-0200", "STATUS#OPEN", "2024-04-01", map[string]types.AttributeValue{
			"status":  &types.AttributeValueMemberS{Value: "OPEN"},
			"lines": &types.AttributeValueMemberL{Value: []types.AttributeValue{
				&types.AttributeValueMemberM{Value: map[string]types.AttributeValue{
					"sku": &types.AttributeValueMemberS{Value: "SKU-A"},
					"qty": &types.AttributeValueMemberN{Value: "3"},
				}},
				&types.AttributeValueMemberM{Value: map[string]types.AttributeValue{
					"sku": &types.AttributeValueMemberS{Value: "SKU-B"},
					"qty": &types.AttributeValueMemberN{Value: "1"},
				}},
			}},
		}),
	}

	// Pad to ~18 rows with varied statuses
	for i := 5; i <= 17; i++ {
		pk := fmt.Sprintf("CUSTOMER#cust-%03d", (i%5)+1)
		sk := fmt.Sprintf("ORDER#2024-%04d", 3000+i)
		status := []string{"OPEN", "SHIPPED", "PENDING", "REFUNDED"}[i%4]
		items = append(items, base(pk, sk, "STATUS#"+status, fmt.Sprintf("2024-05-%02d", i%28+1), map[string]types.AttributeValue{
			"status": &types.AttributeValueMemberS{Value: status},
			"amount": &types.AttributeValueMemberN{Value: fmt.Sprintf("%d.%02d", i*10, i%100)},
			"seq":    &types.AttributeValueMemberN{Value: fmt.Sprintf("%d", 9007199254740991000+int64(i))},
			"flags": &types.AttributeValueMemberBS{Value: [][]byte{
				{byte(i)}, {byte(i + 1)},
			}},
		}))
	}
	return items
}