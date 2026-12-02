package dynamodb

import (
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	dtypes "github.com/codenamecreate/dyno_data/internal/types"
)

// UpdateChangesInput describes a partial UpdateItem (SET + REMOVE).
type UpdateChangesInput struct {
	Set    map[string]dtypes.AttrJSON `json:"set,omitempty"`
	Remove []string                   `json:"remove,omitempty"`
}

// CompileUpdateChanges builds UpdateExpression and attribute maps from SET/REMOVE maps.
// Every attribute name uses ExpressionAttributeNames so DynamoDB reserved words are safe.
func CompileUpdateChanges(in UpdateChangesInput) (*ExpressionBundle, error) {
	if len(in.Set) == 0 && len(in.Remove) == 0 {
		return nil, fmt.Errorf("at least one SET or REMOVE change is required")
	}
	names := map[string]string{}
	values := map[string]types.AttributeValue{}
	var setParts []string
	var removeParts []string
	idx := 0

	for attr, aj := range in.Set {
		if attr == "" {
			return nil, fmt.Errorf("SET: empty attribute name")
		}
		nameKey := fmt.Sprintf("#u%d", idx)
		names[nameKey] = attr
		valKey := fmt.Sprintf(":u%d", idx)
		av, err := dtypes.AttrToSDK(aj)
		if err != nil {
			return nil, fmt.Errorf("SET %q: %w", attr, err)
		}
		values[valKey] = av
		setParts = append(setParts, fmt.Sprintf("%s = %s", nameKey, valKey))
		idx++
	}

	for i, attr := range in.Remove {
		if attr == "" {
			return nil, fmt.Errorf("REMOVE: empty attribute name")
		}
		nameKey := fmt.Sprintf("#r%d", i)
		names[nameKey] = attr
		removeParts = append(removeParts, nameKey)
	}

	var exprParts []string
	if len(setParts) > 0 {
		exprParts = append(exprParts, "SET "+strings.Join(setParts, ", "))
	}
	if len(removeParts) > 0 {
		exprParts = append(exprParts, "REMOVE "+strings.Join(removeParts, ", "))
	}

	return &ExpressionBundle{
		Expression:                strings.Join(exprParts, " "),
		ExpressionAttributeNames:  names,
		ExpressionAttributeValues: values,
	}, nil
}