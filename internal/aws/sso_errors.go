package aws

import (
	"errors"
	"net/http"
	"strings"
)

// SSOTokenError is returned when IAM Identity Center tokens are missing or expired.
type SSOTokenError struct {
	Profile     string
	Remediation string
	Err         error
}

func (e *SSOTokenError) Error() string {
	if e.Err != nil {
		return e.Err.Error()
	}
	return "AWS SSO token unavailable or expired"
}

func (e *SSOTokenError) Unwrap() error {
	return e.Err
}

// HTTPStatus for SSOTokenError is 401 Unauthorized.
func (e *SSOTokenError) HTTPStatus() int {
	return http.StatusUnauthorized
}

// APIPayload returns a JSON-friendly error body (no secrets).
func (e *SSOTokenError) APIPayload() map[string]string {
	return map[string]string{
		"code":        "sso_token_expired",
		"message":     e.Error(),
		"remediation": e.Remediation,
		"profile":     e.Profile,
	}
}

// ClassifyConfigError maps AWS config / credential load failures to structured errors.
func ClassifyConfigError(profile string, err error) error {
	if err == nil {
		return nil
	}
	if isSSOError(err) {
		remediation := "aws sso login --profile " + profile
		if profile == "" {
			remediation = "aws sso login"
		}
		return &SSOTokenError{
			Profile:     profile,
			Remediation: remediation,
			Err:         err,
		}
	}
	return err
}

func isSSOError(err error) bool {
	if err == nil {
		return false
	}
	var sso *SSOTokenError
	if errors.As(err, &sso) {
		return true
	}
	msg := strings.ToLower(err.Error())
	needles := []string{
		"sso",
		"token has expired",
		"token refresh",
		"no cached",
		"unable to refresh",
		"invalidgrant",
		"unable to load sso",
		"failed to read cached sso",
	}
	for _, n := range needles {
		if strings.Contains(msg, n) {
			return true
		}
	}
	return false
}

// AsSSOError returns SSOTokenError if err (or its chain) is an SSO auth failure.
func AsSSOError(err error) (*SSOTokenError, bool) {
	var sso *SSOTokenError
	if errors.As(err, &sso) {
		return sso, true
	}
	if isSSOError(err) {
		return &SSOTokenError{Err: err}, true
	}
	return nil, false
}