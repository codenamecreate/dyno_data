package dynamodb

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// TableDescription is a JSON-friendly table overview for the UI.
type TableDescription struct {
	TableName          string              `json:"tableName"`
	TableStatus        string              `json:"tableStatus,omitempty"`
	BillingMode        string              `json:"billingMode,omitempty"`
	ItemCount          int64               `json:"itemCount,omitempty"`
	TableSizeBytes     int64               `json:"tableSizeBytes,omitempty"`
	KeySchema          []KeyElement        `json:"keySchema"`
	AttributeDefinitions []AttributeDef    `json:"attributeDefinitions"`
	GlobalSecondaryIndexes []IndexDescription `json:"globalSecondaryIndexes,omitempty"`
	LocalSecondaryIndexes  []IndexDescription `json:"localSecondaryIndexes,omitempty"`
	TTL                  *TTLDescription   `json:"ttl,omitempty"`
	StreamEnabled        bool              `json:"streamEnabled"`
}

type KeyElement struct {
	AttributeName string `json:"attributeName"`
	KeyType       string `json:"keyType"`
}

type AttributeDef struct {
	AttributeName string `json:"attributeName"`
	AttributeType string `json:"attributeType"`
}

type IndexDescription struct {
	IndexName   string       `json:"indexName"`
	IndexStatus string       `json:"indexStatus,omitempty"`
	KeySchema   []KeyElement `json:"keySchema"`
	Projection  string       `json:"projection,omitempty"`
	ItemCount   int64        `json:"itemCount,omitempty"`
	SizeBytes   int64        `json:"sizeBytes,omitempty"`
}

type TTLDescription struct {
	Enabled       bool   `json:"enabled"`
	AttributeName string `json:"attributeName,omitempty"`
}

// DescribeTable loads table metadata and TTL configuration.
func (s *Service) DescribeTable(ctx context.Context, tableName string) (*TableDescription, error) {
	desc, err := s.DDB.DescribeTable(ctx, &dynamodb.DescribeTableInput{
		TableName: &tableName,
	})
	if err != nil {
		return nil, err
	}
	t := desc.Table
	out := &TableDescription{
		TableName: tableName,
	}
	if t.TableStatus != "" {
		out.TableStatus = string(t.TableStatus)
	}
	if t.BillingModeSummary != nil && t.BillingModeSummary.BillingMode != "" {
		out.BillingMode = string(t.BillingModeSummary.BillingMode)
	}
	if t.ItemCount != nil {
		out.ItemCount = *t.ItemCount
	}
	if t.TableSizeBytes != nil {
		out.TableSizeBytes = *t.TableSizeBytes
	}
	out.KeySchema = mapKeySchema(t.KeySchema)
	out.AttributeDefinitions = mapAttrDefs(t.AttributeDefinitions)
	out.GlobalSecondaryIndexes = mapGSIs(t.GlobalSecondaryIndexes)
	out.LocalSecondaryIndexes = mapLSIs(t.LocalSecondaryIndexes)
	if t.StreamSpecification != nil && t.StreamSpecification.StreamEnabled != nil {
		out.StreamEnabled = *t.StreamSpecification.StreamEnabled
	}

	ttlOut, err := s.DDB.DescribeTimeToLive(ctx, &dynamodb.DescribeTimeToLiveInput{
		TableName: &tableName,
	})
	if err == nil && ttlOut.TimeToLiveDescription != nil {
		ttl := ttlOut.TimeToLiveDescription
		out.TTL = &TTLDescription{
			Enabled: ttl.TimeToLiveStatus == types.TimeToLiveStatusEnabled,
		}
		if ttl.AttributeName != nil {
			out.TTL.AttributeName = *ttl.AttributeName
		}
	}
	return out, nil
}

func mapKeySchema(schema []types.KeySchemaElement) []KeyElement {
	out := make([]KeyElement, 0, len(schema))
	for _, k := range schema {
		el := KeyElement{KeyType: string(k.KeyType)}
		if k.AttributeName != nil {
			el.AttributeName = *k.AttributeName
		}
		out = append(out, el)
	}
	return out
}

func mapAttrDefs(defs []types.AttributeDefinition) []AttributeDef {
	out := make([]AttributeDef, 0, len(defs))
	for _, d := range defs {
		ad := AttributeDef{AttributeType: string(d.AttributeType)}
		if d.AttributeName != nil {
			ad.AttributeName = *d.AttributeName
		}
		out = append(out, ad)
	}
	return out
}

func mapGSIs(gsis []types.GlobalSecondaryIndexDescription) []IndexDescription {
	if len(gsis) == 0 {
		return nil
	}
	out := make([]IndexDescription, 0, len(gsis))
	for _, g := range gsis {
		idx := IndexDescription{}
		if g.IndexName != nil {
			idx.IndexName = *g.IndexName
		}
		if g.IndexStatus != "" {
			idx.IndexStatus = string(g.IndexStatus)
		}
		idx.KeySchema = mapKeySchema(g.KeySchema)
		if g.Projection != nil {
			idx.Projection = string(g.Projection.ProjectionType)
		}
		if g.ItemCount != nil {
			idx.ItemCount = *g.ItemCount
		}
		if g.IndexSizeBytes != nil {
			idx.SizeBytes = *g.IndexSizeBytes
		}
		out = append(out, idx)
	}
	return out
}

func mapLSIs(lsis []types.LocalSecondaryIndexDescription) []IndexDescription {
	if len(lsis) == 0 {
		return nil
	}
	out := make([]IndexDescription, 0, len(lsis))
	for _, l := range lsis {
		idx := IndexDescription{}
		if l.IndexName != nil {
			idx.IndexName = *l.IndexName
		}
		idx.KeySchema = mapKeySchema(l.KeySchema)
		if l.Projection != nil {
			idx.Projection = string(l.Projection.ProjectionType)
		}
		if l.ItemCount != nil {
			idx.ItemCount = *l.ItemCount
		}
		if l.IndexSizeBytes != nil {
			idx.SizeBytes = *l.IndexSizeBytes
		}
		out = append(out, idx)
	}
	return out
}