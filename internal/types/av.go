package types

import (
	"encoding/base64"
	"encoding/json"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// AttrJSON is a single DynamoDB AttributeValue in typed JSON form
// (one of S, N, B, BOOL, NULL, L, M, SS, NS, BS). Number values N are always strings.
type AttrJSON map[string]json.RawMessage

// ItemJSON is a DynamoDB item as a map of attribute names to typed AttributeValue JSON.
type ItemJSON map[string]AttrJSON

// ItemFromSDK converts a DynamoDB item to typed JSON items.
func ItemFromSDK(item map[string]types.AttributeValue) (ItemJSON, error) {
	out := make(ItemJSON, len(item))
	for k, v := range item {
		aj, err := AttrFromSDK(v)
		if err != nil {
			return nil, fmt.Errorf("attribute %q: %w", k, err)
		}
		out[k] = aj
	}
	return out, nil
}

// ItemsFromSDK converts a slice of DynamoDB items.
func ItemsFromSDK(items []map[string]types.AttributeValue) ([]ItemJSON, error) {
	out := make([]ItemJSON, 0, len(items))
	for i, it := range items {
		ij, err := ItemFromSDK(it)
		if err != nil {
			return nil, fmt.Errorf("item %d: %w", i, err)
		}
		out = append(out, ij)
	}
	return out, nil
}

// ItemToSDK converts typed JSON back to a DynamoDB item.
func ItemToSDK(item ItemJSON) (map[string]types.AttributeValue, error) {
	out := make(map[string]types.AttributeValue, len(item))
	for k, aj := range item {
		av, err := AttrToSDK(aj)
		if err != nil {
			return nil, fmt.Errorf("attribute %q: %w", k, err)
		}
		out[k] = av
	}
	return out, nil
}

// AttrFromSDK serializes one AttributeValue to typed DynamoDB JSON.
func AttrFromSDK(v types.AttributeValue) (AttrJSON, error) {
	switch t := v.(type) {
	case *types.AttributeValueMemberS:
		b, err := json.Marshal(t.Value)
		if err != nil {
			return nil, err
		}
		return AttrJSON{"S": b}, nil
	case *types.AttributeValueMemberN:
		// N is always a string in JSON for JS precision safety.
		b, err := json.Marshal(t.Value)
		if err != nil {
			return nil, err
		}
		return AttrJSON{"N": b}, nil
	case *types.AttributeValueMemberB:
		enc := base64.StdEncoding.EncodeToString(t.Value)
		b, err := json.Marshal(enc)
		if err != nil {
			return nil, err
		}
		return AttrJSON{"B": b}, nil
	case *types.AttributeValueMemberBOOL:
		b, err := json.Marshal(t.Value)
		if err != nil {
			return nil, err
		}
		return AttrJSON{"BOOL": b}, nil
	case *types.AttributeValueMemberNULL:
		return AttrJSON{"NULL": json.RawMessage("true")}, nil
	case *types.AttributeValueMemberSS:
		b, err := json.Marshal(t.Value)
		if err != nil {
			return nil, err
		}
		return AttrJSON{"SS": b}, nil
	case *types.AttributeValueMemberNS:
		b, err := json.Marshal(t.Value)
		if err != nil {
			return nil, err
		}
		return AttrJSON{"NS": b}, nil
	case *types.AttributeValueMemberBS:
		ss := make([]string, len(t.Value))
		for i, raw := range t.Value {
			ss[i] = base64.StdEncoding.EncodeToString(raw)
		}
		b, err := json.Marshal(ss)
		if err != nil {
			return nil, err
		}
		return AttrJSON{"BS": b}, nil
	case *types.AttributeValueMemberL:
		elems := make([]json.RawMessage, 0, len(t.Value))
		for _, el := range t.Value {
			aj, err := AttrFromSDK(el)
			if err != nil {
				return nil, err
			}
			b, err := json.Marshal(aj)
			if err != nil {
				return nil, err
			}
			elems = append(elems, b)
		}
		arr, err := json.Marshal(elems)
		if err != nil {
			return nil, err
		}
		return AttrJSON{"L": arr}, nil
	case *types.AttributeValueMemberM:
		m := make(map[string]json.RawMessage, len(t.Value))
		for k, el := range t.Value {
			aj, err := AttrFromSDK(el)
			if err != nil {
				return nil, err
			}
			b, err := json.Marshal(aj)
			if err != nil {
				return nil, err
			}
			m[k] = b
		}
		obj, err := json.Marshal(m)
		if err != nil {
			return nil, err
		}
		return AttrJSON{"M": obj}, nil
	default:
		return nil, fmt.Errorf("unsupported attribute value type %T", v)
	}
}

// AttrToSDK deserializes typed DynamoDB JSON to an AttributeValue.
func AttrToSDK(aj AttrJSON) (types.AttributeValue, error) {
	if len(aj) != 1 {
		return nil, fmt.Errorf("attribute value must have exactly one type key")
	}
	for typ, raw := range aj {
		switch typ {
		case "S":
			var s string
			if err := json.Unmarshal(raw, &s); err != nil {
				return nil, err
			}
			return &types.AttributeValueMemberS{Value: s}, nil
		case "N":
			var n string
			if err := json.Unmarshal(raw, &n); err != nil {
				return nil, err
			}
			return &types.AttributeValueMemberN{Value: n}, nil
		case "B":
			var enc string
			if err := json.Unmarshal(raw, &enc); err != nil {
				return nil, err
			}
			dec, err := base64.StdEncoding.DecodeString(enc)
			if err != nil {
				return nil, fmt.Errorf("decode B: %w", err)
			}
			return &types.AttributeValueMemberB{Value: dec}, nil
		case "BOOL":
			var b bool
			if err := json.Unmarshal(raw, &b); err != nil {
				return nil, err
			}
			return &types.AttributeValueMemberBOOL{Value: b}, nil
		case "NULL":
			return &types.AttributeValueMemberNULL{Value: true}, nil
		case "SS":
			var ss []string
			if err := json.Unmarshal(raw, &ss); err != nil {
				return nil, err
			}
			return &types.AttributeValueMemberSS{Value: ss}, nil
		case "NS":
			var ns []string
			if err := json.Unmarshal(raw, &ns); err != nil {
				return nil, err
			}
			return &types.AttributeValueMemberNS{Value: ns}, nil
		case "BS":
			var bss []string
			if err := json.Unmarshal(raw, &bss); err != nil {
				return nil, err
			}
			out := make([][]byte, len(bss))
			for i, enc := range bss {
				dec, err := base64.StdEncoding.DecodeString(enc)
				if err != nil {
					return nil, fmt.Errorf("decode BS[%d]: %w", i, err)
				}
				out[i] = dec
			}
			return &types.AttributeValueMemberBS{Value: out}, nil
		case "L":
			var elems []json.RawMessage
			if err := json.Unmarshal(raw, &elems); err != nil {
				return nil, err
			}
			list := make([]types.AttributeValue, 0, len(elems))
			for i, el := range elems {
				var child AttrJSON
				if err := json.Unmarshal(el, &child); err != nil {
					return nil, fmt.Errorf("L[%d]: %w", i, err)
				}
				av, err := AttrToSDK(child)
				if err != nil {
					return nil, fmt.Errorf("L[%d]: %w", i, err)
				}
				list = append(list, av)
			}
			return &types.AttributeValueMemberL{Value: list}, nil
		case "M":
			var m map[string]json.RawMessage
			if err := json.Unmarshal(raw, &m); err != nil {
				return nil, err
			}
			mp := make(map[string]types.AttributeValue, len(m))
			for k, el := range m {
				var child AttrJSON
				if err := json.Unmarshal(el, &child); err != nil {
					return nil, fmt.Errorf("M.%s: %w", k, err)
				}
				av, err := AttrToSDK(child)
				if err != nil {
					return nil, fmt.Errorf("M.%s: %w", k, err)
				}
				mp[k] = av
			}
			return &types.AttributeValueMemberM{Value: mp}, nil
		default:
			return nil, fmt.Errorf("unknown type key %q", typ)
		}
	}
	return nil, fmt.Errorf("empty attribute value")
}

// AttrJSONRoundTrip tests serialization round-trip for one value.
func AttrJSONRoundTrip(v types.AttributeValue) (AttrJSON, types.AttributeValue, error) {
	aj, err := AttrFromSDK(v)
	if err != nil {
		return nil, nil, err
	}
	back, err := AttrToSDK(aj)
	if err != nil {
		return nil, nil, err
	}
	return aj, back, nil
}