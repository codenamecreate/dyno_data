package dynamodb

import (
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	dtypes "github.com/codenamecreate/dyno_data/internal/types"
)

// FilterRule is one filter predicate from the UI builder.
type FilterRule struct {
	Attribute string          `json:"attribute"`
	Operator  string          `json:"operator"` // =, !=, <, <=, >, >=, contains, begins_with, attribute_exists, attribute_not_exists
	Value     dtypes.AttrJSON `json:"value,omitempty"`
}

// ExpressionBundle holds a compiled DynamoDB expression.
type ExpressionBundle struct {
	Expression                string
	ExpressionAttributeNames  map[string]string
	ExpressionAttributeValues map[string]types.AttributeValue
}

// CompileFilterRules builds a FilterExpression from rules (AND-combined).
func CompileFilterRules(rules []FilterRule) (*ExpressionBundle, error) {
	if len(rules) == 0 {
		return nil, nil
	}
	names := map[string]string{}
	values := map[string]types.AttributeValue{}
	var parts []string
	valIdx := 0

	for i, rule := range rules {
		if rule.Attribute == "" {
			return nil, fmt.Errorf("filter rule %d: attribute required", i)
		}
		nameKey := fmt.Sprintf("#f%d", i)
		names[nameKey] = rule.Attribute
		attrRef := nameKey

		switch rule.Operator {
		case "attribute_exists":
			parts = append(parts, fmt.Sprintf("attribute_exists(%s)", attrRef))
		case "attribute_not_exists":
			parts = append(parts, fmt.Sprintf("attribute_not_exists(%s)", attrRef))
		case "=":
			valKey, av, err := bindValue(&valIdx, rule.Value)
			if err != nil {
				return nil, fmt.Errorf("filter rule %d: %w", i, err)
			}
			values[valKey] = av
			parts = append(parts, fmt.Sprintf("%s = %s", attrRef, valKey))
		case "!=":
			valKey, av, err := bindValue(&valIdx, rule.Value)
			if err != nil {
				return nil, fmt.Errorf("filter rule %d: %w", i, err)
			}
			values[valKey] = av
			parts = append(parts, fmt.Sprintf("%s <> %s", attrRef, valKey))
		case "<", "<=", ">", ">=":
			valKey, av, err := bindValue(&valIdx, rule.Value)
			if err != nil {
				return nil, fmt.Errorf("filter rule %d: %w", i, err)
			}
			values[valKey] = av
			parts = append(parts, fmt.Sprintf("%s %s %s", attrRef, rule.Operator, valKey))
		case "contains":
			valKey, av, err := bindValue(&valIdx, rule.Value)
			if err != nil {
				return nil, fmt.Errorf("filter rule %d: %w", i, err)
			}
			values[valKey] = av
			parts = append(parts, fmt.Sprintf("contains(%s, %s)", attrRef, valKey))
		case "begins_with":
			valKey, av, err := bindValue(&valIdx, rule.Value)
			if err != nil {
				return nil, fmt.Errorf("filter rule %d: %w", i, err)
			}
			values[valKey] = av
			parts = append(parts, fmt.Sprintf("begins_with(%s, %s)", attrRef, valKey))
		default:
			return nil, fmt.Errorf("filter rule %d: unknown operator %q", i, rule.Operator)
		}
	}

	return &ExpressionBundle{
		Expression:                strings.Join(parts, " AND "),
		ExpressionAttributeNames:  names,
		ExpressionAttributeValues: values,
	}, nil
}

// SortKeyCondition describes optional sort key predicate on a query.
type SortKeyCondition struct {
	Attribute string           `json:"attribute"`
	Operator  string           `json:"operator"` // =, <, <=, >, >=, begins_with, between
	Value     dtypes.AttrJSON  `json:"value,omitempty"`
	ValueTo   dtypes.AttrJSON  `json:"valueTo,omitempty"`
}

// QueryKeyInput identifies partition (and optional sort) keys for Query.
type QueryKeyInput struct {
	PartitionKeyAttribute string          `json:"partitionKeyAttribute"`
	PartitionKeyValue     dtypes.AttrJSON `json:"partitionKeyValue"`
	SortKey               *SortKeyCondition `json:"sortKey,omitempty"`
}

// CompileQueryKeyCondition builds KeyConditionExpression for Query.
func CompileQueryKeyCondition(in QueryKeyInput) (*ExpressionBundle, error) {
	if in.PartitionKeyAttribute == "" {
		return nil, fmt.Errorf("partition key attribute required")
	}
	if len(in.PartitionKeyValue) == 0 {
		return nil, fmt.Errorf("partition key value required")
	}
	names := map[string]string{"#pk": in.PartitionKeyAttribute}
	values := map[string]types.AttributeValue{}

	pkVal, err := dtypes.AttrToSDK(in.PartitionKeyValue)
	if err != nil {
		return nil, fmt.Errorf("partition key value: %w", err)
	}
	values[":pk"] = pkVal
	parts := []string{"#pk = :pk"}

	if in.SortKey != nil && in.SortKey.Attribute != "" {
		sk := in.SortKey
		names["#sk"] = sk.Attribute
		switch sk.Operator {
		case "=":
			v, err := dtypes.AttrToSDK(sk.Value)
			if err != nil {
				return nil, err
			}
			values[":sk"] = v
			parts = append(parts, "#sk = :sk")
		case "<", "<=", ">", ">=":
			v, err := dtypes.AttrToSDK(sk.Value)
			if err != nil {
				return nil, err
			}
			values[":sk"] = v
			parts = append(parts, fmt.Sprintf("#sk %s :sk", sk.Operator))
		case "begins_with":
			v, err := dtypes.AttrToSDK(sk.Value)
			if err != nil {
				return nil, err
			}
			values[":sk"] = v
			parts = append(parts, "begins_with(#sk, :sk)")
		case "between":
			v1, err := dtypes.AttrToSDK(sk.Value)
			if err != nil {
				return nil, err
			}
			v2, err := dtypes.AttrToSDK(sk.ValueTo)
			if err != nil {
				return nil, err
			}
			values[":skLo"] = v1
			values[":skHi"] = v2
			parts = append(parts, "#sk BETWEEN :skLo AND :skHi")
		default:
			return nil, fmt.Errorf("unknown sort key operator %q", sk.Operator)
		}
	}

	return &ExpressionBundle{
		Expression:                strings.Join(parts, " AND "),
		ExpressionAttributeNames:  names,
		ExpressionAttributeValues: values,
	}, nil
}

func bindValue(idx *int, aj dtypes.AttrJSON) (string, types.AttributeValue, error) {
	if len(aj) == 0 {
		return "", nil, fmt.Errorf("value required for operator")
	}
	av, err := dtypes.AttrToSDK(aj)
	if err != nil {
		return "", nil, err
	}
	key := fmt.Sprintf(":v%d", *idx)
	*idx++
	return key, av, nil
}

func applyExpression(bundle *ExpressionBundle, setExpr func(string), setNames func(map[string]string), setValues func(map[string]types.AttributeValue)) {
	if bundle == nil {
		return
	}
	setExpr(bundle.Expression)
	if len(bundle.ExpressionAttributeNames) > 0 {
		setNames(bundle.ExpressionAttributeNames)
	}
	if len(bundle.ExpressionAttributeValues) > 0 {
		setValues(bundle.ExpressionAttributeValues)
	}
}