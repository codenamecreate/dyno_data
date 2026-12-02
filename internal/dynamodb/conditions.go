package dynamodb

import (
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	dtypes "github.com/codenamecreate/dyno_data/internal/types"
)

// ExpectedValueInput is the original value for optimistic locking, or absent.
type ExpectedValueInput struct {
	Value  dtypes.AttrJSON `json:"value,omitempty"`
	Absent bool            `json:"absent,omitempty"`
}

// CustomConditionInput is a user-supplied ConditionExpression fragment.
type CustomConditionInput struct {
	ConditionExpression       string                       `json:"conditionExpression"`
	ExpressionAttributeNames  map[string]string            `json:"expressionAttributeNames,omitempty"`
	ExpressionAttributeValues map[string]dtypes.AttrJSON   `json:"expressionAttributeValues,omitempty"`
}

// WriteConditionInput combines optimistic expected values and optional custom conditions.
type WriteConditionInput struct {
	ExpectedValues map[string]ExpectedValueInput `json:"expectedValues,omitempty"`
	Custom         *CustomConditionInput         `json:"custom,omitempty"`
}

// CompileExpectedValues builds a ConditionExpression verifying attributes match originals.
func CompileExpectedValues(expected map[string]ExpectedValueInput) (*ExpressionBundle, error) {
	if len(expected) == 0 {
		return nil, nil
	}
	names := map[string]string{}
	values := map[string]types.AttributeValue{}
	var parts []string
	idx := 0
	for attr, exp := range expected {
		if attr == "" {
			return nil, fmt.Errorf("expectedValues: empty attribute name")
		}
		nameKey := fmt.Sprintf("#e%d", idx)
		names[nameKey] = attr
		if exp.Absent {
			parts = append(parts, fmt.Sprintf("attribute_not_exists(%s)", nameKey))
		} else {
			if len(exp.Value) == 0 {
				return nil, fmt.Errorf("expectedValues %q: value or absent required", attr)
			}
			valKey := fmt.Sprintf(":e%d", idx)
			av, err := dtypes.AttrToSDK(exp.Value)
			if err != nil {
				return nil, fmt.Errorf("expectedValues %q: %w", attr, err)
			}
			values[valKey] = av
			parts = append(parts, fmt.Sprintf("%s = %s", nameKey, valKey))
		}
		idx++
	}
	return &ExpressionBundle{
		Expression:                strings.Join(parts, " AND "),
		ExpressionAttributeNames:  names,
		ExpressionAttributeValues: values,
	}, nil
}

// CompileCustomCondition parses a custom ConditionExpression from the API.
func CompileCustomCondition(in *CustomConditionInput) (*ExpressionBundle, error) {
	if in == nil || strings.TrimSpace(in.ConditionExpression) == "" {
		return nil, nil
	}
	values := map[string]types.AttributeValue{}
	for k, aj := range in.ExpressionAttributeValues {
		av, err := dtypes.AttrToSDK(aj)
		if err != nil {
			return nil, fmt.Errorf("custom condition value %q: %w", k, err)
		}
		values[k] = av
	}
	names := map[string]string{}
	for k, v := range in.ExpressionAttributeNames {
		names[k] = v
	}
	return &ExpressionBundle{
		Expression:                strings.TrimSpace(in.ConditionExpression),
		ExpressionAttributeNames:  names,
		ExpressionAttributeValues: values,
	}, nil
}

// CombineConditionBundles AND-combines multiple condition expression bundles.
func CombineConditionBundles(bundles ...*ExpressionBundle) (*ExpressionBundle, error) {
	var parts []string
	names := map[string]string{}
	values := map[string]types.AttributeValue{}
	for _, b := range bundles {
		if b == nil || strings.TrimSpace(b.Expression) == "" {
			continue
		}
		parts = append(parts, "("+b.Expression+")")
		for k, v := range b.ExpressionAttributeNames {
			if existing, ok := names[k]; ok && existing != v {
				return nil, fmt.Errorf("conflicting ExpressionAttributeNames for %q", k)
			}
			names[k] = v
		}
		for k, v := range b.ExpressionAttributeValues {
			if existing, ok := values[k]; ok {
				if !attributeValuesEqual(existing, v) {
					return nil, fmt.Errorf("conflicting ExpressionAttributeValues for %q", k)
				}
				continue
			}
			values[k] = v
		}
	}
	if len(parts) == 0 {
		return nil, nil
	}
	return &ExpressionBundle{
		Expression:                strings.Join(parts, " AND "),
		ExpressionAttributeNames:  names,
		ExpressionAttributeValues: values,
	}, nil
}

func attributeValuesEqual(a, b types.AttributeValue) bool {
	// Shallow compare via type switch on common members — sufficient for duplicate placeholder keys.
	switch ta := a.(type) {
	case *types.AttributeValueMemberS:
		tb, ok := b.(*types.AttributeValueMemberS)
		return ok && ta.Value == tb.Value
	case *types.AttributeValueMemberN:
		tb, ok := b.(*types.AttributeValueMemberN)
		return ok && ta.Value == tb.Value
	case *types.AttributeValueMemberBOOL:
		tb, ok := b.(*types.AttributeValueMemberBOOL)
		return ok && ta.Value == tb.Value
	default:
		return false
	}
}

// CompileWriteCondition builds the full ConditionExpression for Put/Update.
func CompileWriteCondition(in *WriteConditionInput) (*ExpressionBundle, error) {
	if in == nil {
		return nil, nil
	}
	exp, err := CompileExpectedValues(in.ExpectedValues)
	if err != nil {
		return nil, err
	}
	custom, err := CompileCustomCondition(in.Custom)
	if err != nil {
		return nil, err
	}
	return CombineConditionBundles(exp, custom)
}