package aws

import (
	"errors"
	"testing"
)

func TestIsSSOError(t *testing.T) {
	cases := []struct {
		msg  string
		want bool
	}{
		{"Unable to refresh SSO token, refresh cached SSO token failed", true},
		{"AccessDenied", false},
		{"no cached SSO token found", true},
	}
	for _, c := range cases {
		if got := isSSOError(errors.New(c.msg)); got != c.want {
			t.Errorf("%q: got %v want %v", c.msg, got, c.want)
		}
	}
}

func TestClassifyConfigError(t *testing.T) {
	err := ClassifyConfigError("work", errors.New("failed to refresh cached SSO token"))
	var sso *SSOTokenError
	if !errors.As(err, &sso) {
		t.Fatalf("expected SSOTokenError, got %T", err)
	}
	if sso.Remediation != "aws sso login --profile work" {
		t.Fatalf("remediation: %q", sso.Remediation)
	}
}