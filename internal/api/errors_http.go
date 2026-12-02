package api

import (
	"net/http"

	ddb "github.com/codenamecreate/dyno_data/internal/dynamodb"
)

func writeConditionFailed(w http.ResponseWriter) {
	writeJSON(w, http.StatusConflict, map[string]any{
		"error": map[string]any{
			"code":    "condition_failed",
			"message": "The item changed since it was loaded (conditional check failed). Reload the latest item and try again.",
		},
	})
}

func mapMutationError(w http.ResponseWriter, err error) bool {
	if ddb.IsConditionalCheckFailed(err) {
		writeConditionFailed(w)
		return true
	}
	return false
}