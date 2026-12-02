package api

import awsinternal "github.com/codenamecreate/dyno_data/internal/aws"

// ConnectionRequest wraps a ConnectionSpec for stateless POST APIs.
type ConnectionRequest struct {
	Connection awsinternal.ConnectionSpec `json:"connection"`
}