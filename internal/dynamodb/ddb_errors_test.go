package dynamodb

import (
	"fmt"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

func TestIsConditionalCheckFailed(t *testing.T) {
	err := &types.ConditionalCheckFailedException{Message: strPtr("failed")}
	wrapped := fmt.Errorf("wrap: %w", err)
	if !IsConditionalCheckFailed(wrapped) {
		t.Fatal("expected conditional check failed")
	}
}

func strPtr(s string) *string { return &s }