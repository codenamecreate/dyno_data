package dynamodb

import (
	"encoding/json"
	"testing"

	dtypes "github.com/codenamecreate/dyno_data/internal/types"
)

func TestCompileUpdateChangesSetAndRemoveReserved(t *testing.T) {
	set := map[string]dtypes.AttrJSON{
		"name":  {"S": json.RawMessage(`"alice"`)},
		"count": {"N": json.RawMessage(`"42"`)},
	}
	bundle, err := CompileUpdateChanges(UpdateChangesInput{
		Set:    set,
		Remove: []string{"status", "data"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if bundle.ExpressionAttributeNames["#u0"] != "name" && bundle.ExpressionAttributeNames["#u1"] != "name" {
		t.Fatalf("expected name placeholder, names=%v", bundle.ExpressionAttributeNames)
	}
	if bundle.ExpressionAttributeValues[":u0"] == nil && bundle.ExpressionAttributeValues[":u1"] == nil {
		t.Fatal("expected value placeholders")
	}
	if bundle.Expression == "" {
		t.Fatal("empty expression")
	}
	if !containsAll(bundle.Expression, "SET", "REMOVE") {
		t.Fatalf("expression %q", bundle.Expression)
	}
}

func containsAll(s string, parts ...string) bool {
	for _, p := range parts {
		found := false
		for i := 0; i <= len(s)-len(p); i++ {
			if s[i:i+len(p)] == p {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func TestCompileUpdateChangesEmpty(t *testing.T) {
	_, err := CompileUpdateChanges(UpdateChangesInput{})
	if err == nil {
		t.Fatal("expected error")
	}
}