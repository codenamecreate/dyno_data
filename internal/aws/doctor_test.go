package aws

import (
	"context"
	"testing"
)

func TestRunDoctorNoSecrets(t *testing.T) {
	report, err := RunDoctor(context.Background(), DoctorOptions{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if report.Environment.AWSSecretAccessKey {
		t.Fatal("should not expose secret presence incorrectly")
	}
	human := FormatDoctorHuman(report)
	if human == "" {
		t.Fatal("empty output")
	}
}

func TestEnvCredentialsStatus(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "x")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "y")
	has, sess := EnvCredentialsStatus()
	if !has || sess {
		t.Fatalf("has=%v sess=%v", has, sess)
	}
	t.Setenv("AWS_SESSION_TOKEN", "z")
	_, sess = EnvCredentialsStatus()
	if !sess {
		t.Fatal("expected session token")
	}
}