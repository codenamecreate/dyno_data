package types

import "testing"

func TestItemFromPlainMap(t *testing.T) {
	item, err := ItemFromPlainMap(map[string]any{
		"id":   "abc",
		"qty":  int64(99),
		"live": true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(item["id"]) != 1 {
		t.Fatalf("id %v", item["id"])
	}
	if len(item["qty"]["N"]) == 0 {
		t.Fatal("expected N type for qty")
	}
}