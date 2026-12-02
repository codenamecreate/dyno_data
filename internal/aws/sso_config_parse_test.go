package aws

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveSSOForProfileModernSession(t *testing.T) {
	dir := t.TempDir()
	cfg := filepath.Join(dir, "config")
	content := `[sso-session my-sso]
sso_start_url = https://example.awsapps.com/start
sso_region = us-east-1

[profile dev-sso]
sso_session = my-sso
sso_account_id = 123456789012
sso_role_name = Developer
region = us-west-2
`
	if err := os.WriteFile(cfg, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("AWS_CONFIG_FILE", cfg)
	t.Setenv("HOME", dir)

	d, err := ResolveSSOForProfile("dev-sso")
	if err != nil {
		t.Fatal(err)
	}
	if d.StartURL != "https://example.awsapps.com/start" || d.SSORegion != "us-east-1" {
		t.Fatalf("got %#v", d)
	}
	if d.SSOSessionName != "my-sso" || d.Legacy {
		t.Fatalf("session: %#v", d)
	}
}

func TestResolveSSOForProfileLegacy(t *testing.T) {
	dir := t.TempDir()
	cfg := filepath.Join(dir, "config")
	content := `[profile legacy]
sso_start_url = https://legacy.awsapps.com/start
sso_region = eu-west-1
sso_account_id = 111111111111
sso_role_name = ReadOnly
`
	if err := os.WriteFile(cfg, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("AWS_CONFIG_FILE", cfg)
	t.Setenv("HOME", dir)

	d, err := ResolveSSOForProfile("legacy")
	if err != nil {
		t.Fatal(err)
	}
	if !d.Legacy || d.StartURL == "" {
		t.Fatalf("got %#v", d)
	}
}