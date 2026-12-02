package dynamodb

import (
	"encoding/json"
	"fmt"
	"strings"

	dtypes "github.com/codenamecreate/dyno_data/internal/types"
)

// AttrToCSVCell renders an attribute for CSV (N as string; M/L/sets as compact JSON).
func AttrToCSVCell(aj dtypes.AttrJSON) string {
	if len(aj) == 0 {
		return ""
	}
	for typ, raw := range aj {
		switch typ {
		case "S", "N":
			var s string
			if err := json.Unmarshal(raw, &s); err != nil {
				return string(raw)
			}
			return s
		case "BOOL":
			var b bool
			if err := json.Unmarshal(raw, &b); err != nil {
				return string(raw)
			}
			if b {
				return "true"
			}
			return "false"
		case "NULL":
			return ""
		default:
			// M, L, SS, NS, BS, B — compact JSON string in cell
			compact, err := json.Marshal(aj)
			if err != nil {
				return fmt.Sprint(aj)
			}
			return string(compact)
		}
	}
	return ""
}

// DiscoverExportColumns collects column names from items in stable order.
func DiscoverExportColumns(items []dtypes.ItemJSON, preferred []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(preferred)+8)
	for _, c := range preferred {
		if c == "" || seen[c] {
			continue
		}
		seen[c] = true
		out = append(out, c)
	}
	for _, item := range items {
		for k := range item {
			if seen[k] {
				continue
			}
			seen[k] = true
			out = append(out, k)
		}
	}
	return out
}

// ItemToPlainMap converts ItemJSON to plain map for export (N stays string).
func ItemToPlainMap(item dtypes.ItemJSON) (map[string]any, error) {
	out := make(map[string]any, len(item))
	for k, aj := range item {
		v, err := attrToPlainValue(aj)
		if err != nil {
			return nil, fmt.Errorf("%q: %w", k, err)
		}
		out[k] = v
	}
	return out, nil
}

func attrToPlainValue(aj dtypes.AttrJSON) (any, error) {
	if len(aj) == 0 {
		return nil, nil
	}
	for typ, raw := range aj {
		switch typ {
		case "S":
			var s string
			if err := json.Unmarshal(raw, &s); err != nil {
				return nil, err
			}
			return s, nil
		case "N":
			var s string
			if err := json.Unmarshal(raw, &s); err != nil {
				return nil, err
			}
			return s, nil
		case "BOOL":
			var b bool
			if err := json.Unmarshal(raw, &b); err != nil {
				return nil, err
			}
			return b, nil
		case "NULL":
			return nil, nil
		case "L":
			var elems []json.RawMessage
			if err := json.Unmarshal(raw, &elems); err != nil {
				return nil, err
			}
			list := make([]any, 0, len(elems))
			for _, el := range elems {
				var sub dtypes.AttrJSON
				if err := json.Unmarshal(el, &sub); err != nil {
					return nil, err
				}
				v, err := attrToPlainValue(sub)
				if err != nil {
					return nil, err
				}
				list = append(list, v)
			}
			return list, nil
		case "M":
			var m map[string]json.RawMessage
			if err := json.Unmarshal(raw, &m); err != nil {
				return nil, err
			}
			obj := make(map[string]any, len(m))
			for k, el := range m {
				var sub dtypes.AttrJSON
				if err := json.Unmarshal(el, &sub); err != nil {
					return nil, err
				}
				v, err := attrToPlainValue(sub)
				if err != nil {
					return nil, err
				}
				obj[k] = v
			}
			return obj, nil
		default:
			var v any
			if err := json.Unmarshal(raw, &v); err != nil {
				return string(raw), nil
			}
			return v, nil
		}
	}
	return nil, nil
}

func csvEscapeRow(cols []string) string {
	var b strings.Builder
	for i, c := range cols {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(csvEscapeField(c))
	}
	b.WriteByte('\n')
	return b.String()
}

func csvEscapeField(s string) string {
	needsQuote := strings.ContainsAny(s, ",\"\n\r")
	if !needsQuote {
		return s
	}
	return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
}