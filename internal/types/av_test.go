package types

import (
	"encoding/json"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

func TestLargeNumberStaysString(t *testing.T) {
	big := "9007199254740993123" // > 2^53-1
	av := &types.AttributeValueMemberN{Value: big}
	aj, err := AttrFromSDK(av)
	if err != nil {
		t.Fatal(err)
	}
	raw := aj["N"]
	var n string
	if err := json.Unmarshal(raw, &n); err != nil {
		t.Fatal(err)
	}
	if n != big {
		t.Fatalf("got %q want %q", n, big)
	}
	// Ensure re-encoding to generic json doesn't parse as float
	var probe map[string]any
	if err := json.Unmarshal(mustMarshal(aj), &probe); err != nil {
		t.Fatal(err)
	}
	nv, ok := probe["N"].(string)
	if !ok || nv != big {
		t.Fatalf("json probe: %+v", probe)
	}
	back, err := AttrToSDK(aj)
	if err != nil {
		t.Fatal(err)
	}
	if bn, ok := back.(*types.AttributeValueMemberN); !ok || bn.Value != big {
		t.Fatalf("round-trip n: %+v", back)
	}
}

func TestRoundTripAllScalarTypes(t *testing.T) {
	cases := []types.AttributeValue{
		&types.AttributeValueMemberS{Value: "hello"},
		&types.AttributeValueMemberN{Value: "42.5"},
		&types.AttributeValueMemberB{Value: []byte{0xde, 0xad}},
		&types.AttributeValueMemberBOOL{Value: true},
		&types.AttributeValueMemberNULL{Value: true},
		&types.AttributeValueMemberSS{Value: []string{"a", "b"}},
		&types.AttributeValueMemberNS{Value: []string{"1", "2"}},
		&types.AttributeValueMemberBS{Value: [][]byte{{1}, {2}}},
	}
	for _, c := range cases {
		aj, back, err := AttrJSONRoundTrip(c)
		if err != nil {
			t.Fatalf("%T: %v", c, err)
		}
		if !attrEqual(c, back) {
			t.Fatalf("%T: %+v -> %+v", c, aj, back)
		}
	}
}

func TestRoundTripNested(t *testing.T) {
	item := map[string]types.AttributeValue{
		"meta": &types.AttributeValueMemberM{Value: map[string]types.AttributeValue{
			"tags": &types.AttributeValueMemberL{Value: []types.AttributeValue{
				&types.AttributeValueMemberS{Value: "x"},
			}},
		}},
	}
	ij, err := ItemFromSDK(item)
	if err != nil {
		t.Fatal(err)
	}
	back, err := ItemToSDK(ij)
	if err != nil {
		t.Fatal(err)
	}
	if !attrEqual(item["meta"], back["meta"]) {
		t.Fatalf("meta mismatch")
	}
}

func attrEqual(a, b types.AttributeValue) bool {
	aj1, _ := AttrFromSDK(a)
	aj2, _ := AttrFromSDK(b)
	b1, _ := json.Marshal(aj1)
	b2, _ := json.Marshal(aj2)
	return string(b1) == string(b2)
}

func mustMarshal(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}