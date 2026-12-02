package dynamodb

import (
	"errors"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// ErrConditionFailed is returned when a conditional write fails.
var ErrConditionFailed = errors.New("conditional check failed")

// IsConditionalCheckFailed reports whether err is ConditionalCheckFailedException.
func IsConditionalCheckFailed(err error) bool {
	var ccfe *types.ConditionalCheckFailedException
	return errors.As(err, &ccfe)
}