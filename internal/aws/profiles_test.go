package aws

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseConfigProfiles(t *testing.T) {
	dir := t.TempDir()
	cfg := filepath.Join(dir, "config")
	content := `[default]
region = us-east-1

[profile dev-sso]
region = us-west-2
sso_session = my-sso

[profile static]
region = eu-west-1
`
	if err := os.WriteFile(cfg, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	list, err := parseConfigProfiles(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 3 {
		t.Fatalf("expected 3 profiles, got %d", len(list))
	}
	var sso *ProfileSummary
	for i := range list {
		if list[i].Name == "dev-sso" {
			sso = &list[i]
		}
	}
	if sso == nil || !sso.SSO || sso.Region != "us-west-2" {
		t.Fatalf("dev-sso profile: %#v", sso)
	}
}