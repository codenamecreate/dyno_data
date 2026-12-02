package safety

import (
	"log/slog"
	"time"

	awsinternal "github.com/codenamecreate/dyno_data/internal/aws"
)

// LogMutation emits a structured audit line for a DynamoDB mutation (no item bodies or secrets).
func LogMutation(
	op string,
	tableName string,
	spec awsinternal.ConnectionSpec,
	local bool,
	start time.Time,
) {
	attrs := []any{
		"op", op,
		"table", tableName,
		"mode", string(spec.Mode),
		"region", spec.Region,
		"local", local,
		"durationMs", time.Since(start).Milliseconds(),
	}
	if spec.Profile != "" {
		attrs = append(attrs, "profile", spec.Profile)
	}
	if spec.EndpointURL != "" {
		attrs = append(attrs, "endpoint", spec.EndpointURL)
	}
	if spec.ReadOnly {
		attrs = append(attrs, "connectionReadOnly", true)
	}
	slog.Info("dynamodb_mutation", attrs...)
}