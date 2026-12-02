package aws

import (
	"context"
	"testing"
)

func TestLoadAWSConfigEnvMode(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "AKIATEST")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "secret")
	cfg, err := LoadAWSConfig(context.Background(), ConnectionSpec{
		Mode:   ModeEnv,
		Region: "us-east-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	creds, err := cfg.Credentials.Retrieve(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if creds.AccessKeyID != "AKIATEST" {
		t.Fatalf("got %q", creds.AccessKeyID)
	}
}