package aws

import (
	"context"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ssooidc"
	oidctypes "github.com/aws/aws-sdk-go-v2/service/ssooidc/types"
)

type mockOIDC struct {
	createTokenOut *ssooidc.CreateTokenOutput
	createTokenErr error
}

func (m *mockOIDC) RegisterClient(context.Context, *ssooidc.RegisterClientInput, ...func(*ssooidc.Options)) (*ssooidc.RegisterClientOutput, error) {
	return &ssooidc.RegisterClientOutput{
		ClientId:     aws.String("cid"),
		ClientSecret: aws.String("sec"),
	}, nil
}

func (m *mockOIDC) StartDeviceAuthorization(context.Context, *ssooidc.StartDeviceAuthorizationInput, ...func(*ssooidc.Options)) (*ssooidc.StartDeviceAuthorizationOutput, error) {
	return &ssooidc.StartDeviceAuthorizationOutput{
		DeviceCode:              aws.String("device"),
		UserCode:                aws.String("ABCD-1234"),
		VerificationUri:         aws.String("https://verify"),
		VerificationUriComplete: aws.String("https://verify?user_code=ABCD-1234"),
		ExpiresIn:               600,
		Interval:                2,
	}, nil
}

func (m *mockOIDC) CreateToken(context.Context, *ssooidc.CreateTokenInput, ...func(*ssooidc.Options)) (*ssooidc.CreateTokenOutput, error) {
	if m.createTokenErr != nil {
		return nil, m.createTokenErr
	}
	if m.createTokenOut != nil {
		return m.createTokenOut, nil
	}
	return nil, &oidctypes.AuthorizationPendingException{Message: aws.String("pending")}
}

func TestStartAndPollDeviceLoginPending(t *testing.T) {
	flow := DeviceFlow{OIDC: &mockOIDC{}}
	out, err := flow.StartDeviceLogin(context.Background(), StartDeviceLoginInput{
		StartURL:  "https://example.awsapps.com/start",
		SSORegion: "us-east-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.LoginID == "" || out.UserCode != "ABCD-1234" {
		t.Fatalf("start: %#v", out)
	}
	poll, err := flow.PollDeviceToken(context.Background(), out.LoginID)
	if err != nil || poll.Status != "pending" {
		t.Fatalf("poll pending: %#v err=%v", poll, err)
	}
}

func TestPollDeviceLoginAuthorized(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)

	flow := DeviceFlow{OIDC: &mockOIDC{
		createTokenOut: &ssooidc.CreateTokenOutput{
			AccessToken: aws.String("tok"),
			ExpiresIn:   3600,
		},
	}}
	out, err := flow.StartDeviceLogin(context.Background(), StartDeviceLoginInput{
		StartURL:  "https://example.awsapps.com/start",
		SSORegion: "us-east-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	poll, err := flow.PollDeviceToken(context.Background(), out.LoginID)
	if err != nil || poll.Status != "authorized" {
		t.Fatalf("authorized: %#v err=%v", poll, err)
	}
	sess, ok := LoginSessionForTest(out.LoginID)
	if !ok || sess.AccessToken != "tok" {
		t.Fatalf("session token not stored")
	}
}

func TestSSOTokenCacheKey(t *testing.T) {
	a := SSOTokenCacheKey("my-session", "")
	b := SSOTokenCacheKey("", "https://x")
	if a == b || len(a) < 10 {
		t.Fatalf("keys: %q %q", a, b)
	}
}

func TestWriteSSOAccessTokenCache(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	written, err := WriteSSOAccessTokenCache("sess", "https://u", "us-east-1", "access", time.Now().Add(time.Hour))
	if err != nil || !written {
		t.Fatalf("write: written=%v err=%v", written, err)
	}
}