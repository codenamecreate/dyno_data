package dynamodb

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	dtypes "github.com/codenamecreate/dyno_data/internal/types"
)

type fakeScanner struct {
	calls int
	pages [][]map[string]types.AttributeValue
}

func (f *fakeScanner) Scan(
	ctx context.Context,
	params *dynamodb.ScanInput,
	_ ...func(*dynamodb.Options),
) (*dynamodb.ScanOutput, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if f.calls >= len(f.pages) {
		return &dynamodb.ScanOutput{}, nil
	}
	items := f.pages[f.calls]
	f.calls++
	var lek map[string]types.AttributeValue
	if f.calls < len(f.pages) {
		lek = map[string]types.AttributeValue{
			"id": &types.AttributeValueMemberS{Value: "next"},
		}
	}
	return &dynamodb.ScanOutput{
		Items:            items,
		LastEvaluatedKey: lek,
		Count:            int32(len(items)),
	}, nil
}

func TestStreamCSVExportMaxItems(t *testing.T) {
	fake := &fakeScanner{
		pages: [][]map[string]types.AttributeValue{
			{
				{"id": &types.AttributeValueMemberS{Value: "a"}, "n": &types.AttributeValueMemberN{Value: "99"}},
				{"id": &types.AttributeValueMemberS{Value: "b"}},
			},
			{
				{"id": &types.AttributeValueMemberS{Value: "c"}},
			},
		},
	}
	var buf bytes.Buffer
	stats, err := StreamTableExport(context.Background(), fake, "t", ExportInput{
		Format:   "csv",
		Columns:  []string{"id", "n"},
		MaxItems: 2,
	}, &buf)
	if err != nil {
		t.Fatal(err)
	}
	if stats.ItemsExported != 2 {
		t.Fatalf("exported %d want 2", stats.ItemsExported)
	}
	if !stats.Truncated {
		t.Fatal("want truncated")
	}
	if !strings.Contains(buf.String(), "99") {
		t.Fatalf("csv %q", buf.String())
	}
}

func TestStreamExportContextCancel(t *testing.T) {
	fake := &fakeScanner{
		pages: [][]map[string]types.AttributeValue{
			{{"id": &types.AttributeValueMemberS{Value: "a"}}},
			{{"id": &types.AttributeValueMemberS{Value: "b"}}},
		},
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var buf bytes.Buffer
	_, err := StreamTableExport(ctx, fake, "t", ExportInput{Format: "plain_json"}, &buf)
	if err == nil {
		t.Fatal("expected cancel error")
	}
}

func TestAttrToCSVCellPreservesN(t *testing.T) {
	s := AttrToCSVCell(dtypes.AttrJSON{"N": []byte(`"9007199254740993"`)})
	if s != "9007199254740993" {
		t.Fatalf("got %q", s)
	}
}