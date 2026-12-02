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
	LogMutationCount(op, tableName, spec, local, start, 1)
}

// LogMutationCount is like LogMutation but includes an item count (e.g. batch delete).
func LogMutationCount(
	op string,
	tableName string,
	spec awsinternal.ConnectionSpec,
	local bool,
	start time.Time,
	count int,
) {
	attrs := []any{
		"op", op,
		"table", tableName,
		"count", count,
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

// LogPartiQLMutation emits audit metadata for mutating PartiQL (no statement secrets beyond op class).
func LogPartiQLMutation(
	spec awsinternal.ConnectionSpec,
	local bool,
	start time.Time,
	statementKind string,
) {
	attrs := []any{
		"op", "PartiQL",
		"statementKind", statementKind,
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
	slog.Info("dynamodb_mutation", attrs...)
}