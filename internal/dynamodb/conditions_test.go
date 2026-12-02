package dynamodb

import (
	"encoding/json"
	"strings"
	"testing"

	dtypes "github.com/codenamecreate/dyno_data/internal/types"
)

func TestCompileExpectedValues(t *testing.T) {
	bundle, err := CompileExpectedValues(map[string]ExpectedValueInput{
		"status": {Value: dtypes.AttrJSON{"S": json.RawMessage(`"open"`)}},
		"gone":   {Absent: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	if bundle == nil {
		t.Fatal("nil bundle")
	}
	if !strings.Contains(bundle.Expression, "attribute_not_exists") {
		t.Fatalf("expr %q", bundle.Expression)
	}
	if !strings.Contains(bundle.Expression, " = ") {
		t.Fatalf("expr %q", bundle.Expression)
	}
}

func TestCombineWithCustom(t *testing.T) {
	in := &WriteConditionInput{
		ExpectedValues: map[string]ExpectedValueInput{
			"v": {Value: dtypes.AttrJSON{"N": json.RawMessage(`"1"`)}},
		},
		Custom: &CustomConditionInput{
			ConditionExpression: "attribute_exists(#pk)",
			ExpressionAttributeNames: map[string]string{
				"#pk": "id",
			},
		},
	}
	bundle, err := CompileWriteCondition(in)
	if err != nil {
		t.Fatal(err)
	}
	if bundle == nil || !strings.Contains(bundle.Expression, " AND ") {
		t.Fatalf("expr %q", bundle.Expression)
	}
}