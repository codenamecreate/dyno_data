package dynamodb

import (
	"encoding/json"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	dtypes "github.com/codenamecreate/dyno_data/internal/types"
)

func strAttr(s string) dtypes.AttrJSON {
	b, _ := json.Marshal(s)
	return dtypes.AttrJSON{"S": b}
}

func numAttr(n string) dtypes.AttrJSON {
	b, _ := json.Marshal(n)
	return dtypes.AttrJSON{"N": b}
}

func TestCompileQueryKeyPartitionOnly(t *testing.T) {
	bundle, err := CompileQueryKeyCondition(QueryKeyInput{
		PartitionKeyAttribute: "PK",
		PartitionKeyValue:     strAttr("ORDER#1"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if bundle.Expression != "#pk = :pk" {
		t.Fatalf("expr %q", bundle.Expression)
	}
	if bundle.ExpressionAttributeNames["#pk"] != "PK" {
		t.Fatal(names(bundle))
	}
}

func TestCompileQuerySortBetween(t *testing.T) {
	bundle, err := CompileQueryKeyCondition(QueryKeyInput{
		PartitionKeyAttribute: "PK",
		PartitionKeyValue:     strAttr("X"),
		SortKey: &SortKeyCondition{
			Attribute: "SK",
			Operator:  "between",
			Value:     numAttr("1"),
			ValueTo:   numAttr("10"),
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if want := "#pk = :pk AND #sk BETWEEN :skLo AND :skHi"; bundle.Expression != want {
		t.Fatalf("got %q", bundle.Expression)
	}
}

func TestCompileFilterRules(t *testing.T) {
	bundle, err := CompileFilterRules([]FilterRule{
		{Attribute: "status", Operator: "=", Value: strAttr("OPEN")},
		{Attribute: "note", Operator: "attribute_exists"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if bundle.Expression != "#f0 = :v0 AND attribute_exists(#f1)" {
		t.Fatalf("expr %q", bundle.Expression)
	}
}

func TestLargeNInFilter(t *testing.T) {
	big := "9007199254740993123"
	bundle, err := CompileFilterRules([]FilterRule{
		{Attribute: "id", Operator: "=", Value: numAttr(big)},
	})
	if err != nil {
		t.Fatal(err)
	}
	v := bundle.ExpressionAttributeValues[":v0"]
	n, ok := v.(*types.AttributeValueMemberN)
	if !ok || n.Value != big {
		t.Fatalf("value %+v", v)
	}
}

func names(b *ExpressionBundle) map[string]string {
	return b.ExpressionAttributeNames
}