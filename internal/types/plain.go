package types

import (
	"encoding/json"
	"fmt"
)

// ItemFromPlainMap converts plain JSON objects to typed DynamoDB AttributeValue JSON.
func ItemFromPlainMap(m map[string]any) (ItemJSON, error) {
	out := make(ItemJSON, len(m))
	for k, v := range m {
		aj, err := plainValueToAttr(v)
		if err != nil {
			return nil, fmt.Errorf("attribute %q: %w", k, err)
		}
		out[k] = aj
	}
	return out, nil
}

// ItemsFromPlainSlice converts a slice of plain JSON objects.
func ItemsFromPlainSlice(items []map[string]any) ([]ItemJSON, error) {
	out := make([]ItemJSON, 0, len(items))
	for i, it := range items {
		ij, err := ItemFromPlainMap(it)
		if err != nil {
			return nil, fmt.Errorf("item %d: %w", i, err)
		}
		out = append(out, ij)
	}
	return out, nil
}

func plainValueToAttr(v any) (AttrJSON, error) {
	if v == nil {
		return AttrJSON{"NULL": json.RawMessage("true")}, nil
	}
	switch t := v.(type) {
	case string:
		b, err := json.Marshal(t)
		if err != nil {
			return nil, err
		}
		return AttrJSON{"S": b}, nil
	case bool:
		b, err := json.Marshal(t)
		if err != nil {
			return nil, err
		}
		return AttrJSON{"BOOL": b}, nil
	case json.Number:
		return AttrJSON{"N": json.RawMessage(t.String())}, nil
	case float64:
		// JSON numbers decode as float64 by default; use compact formatting without precision loss for integers.
		if t == float64(int64(t)) {
			return AttrJSON{"N": json.RawMessage(fmt.Sprintf("%d", int64(t)))}, nil
		}
		return AttrJSON{"N": json.RawMessage(fmt.Sprintf("%g", t))}, nil
	case int:
		return AttrJSON{"N": json.RawMessage(fmt.Sprintf("%d", t))}, nil
	case int64:
		return AttrJSON{"N": json.RawMessage(fmt.Sprintf("%d", t))}, nil
	case []any:
		elems := make([]json.RawMessage, 0, len(t))
		for i, el := range t {
			aj, err := plainValueToAttr(el)
			if err != nil {
				return nil, fmt.Errorf("[%d]: %w", i, err)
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
	case []string:
		b, err := json.Marshal(t)
		if err != nil {
			return nil, err
		}
		return AttrJSON{"SS": b}, nil
	case map[string]any:
		m := make(map[string]json.RawMessage, len(t))
		for k, el := range t {
			aj, err := plainValueToAttr(el)
			if err != nil {
				return nil, fmt.Errorf(".%s: %w", k, err)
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
		return nil, fmt.Errorf("unsupported plain JSON type %T", v)
	}
}