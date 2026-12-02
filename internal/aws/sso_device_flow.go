package aws

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sso"
	"github.com/aws/aws-sdk-go-v2/service/ssooidc"
	oidctypes "github.com/aws/aws-sdk-go-v2/service/ssooidc/types"
)

// OIDCClient is the device authorization subset used by SSO login.
type OIDCClient interface {
	RegisterClient(ctx context.Context, params *ssooidc.RegisterClientInput, optFns ...func(*ssooidc.Options)) (*ssooidc.RegisterClientOutput, error)
	StartDeviceAuthorization(ctx context.Context, params *ssooidc.StartDeviceAuthorizationInput, optFns ...func(*ssooidc.Options)) (*ssooidc.StartDeviceAuthorizationOutput, error)
	CreateToken(ctx context.Context, params *ssooidc.CreateTokenInput, optFns ...func(*ssooidc.Options)) (*ssooidc.CreateTokenOutput, error)
}

// SSOAPIClient lists accounts and roles and fetches role credentials.
type SSOAPIClient interface {
	ListAccounts(ctx context.Context, params *sso.ListAccountsInput, optFns ...func(*sso.Options)) (*sso.ListAccountsOutput, error)
	ListAccountRoles(ctx context.Context, params *sso.ListAccountRolesInput, optFns ...func(*sso.Options)) (*sso.ListAccountRolesOutput, error)
	GetRoleCredentials(ctx context.Context, params *sso.GetRoleCredentialsInput, optFns ...func(*sso.Options)) (*sso.GetRoleCredentialsOutput, error)
}

// DeviceFlow runs AWS SSO OIDC device authorization.
type DeviceFlow struct {
	OIDC OIDCClient
}

func newOIDCClient(ctx context.Context, region string) (OIDCClient, error) {
	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(region))
	if err != nil {
		return nil, err
	}
	return ssooidc.NewFromConfig(cfg), nil
}

func newSSOClient(ctx context.Context, region string) (SSOAPIClient, error) {
	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(region))
	if err != nil {
		return nil, err
	}
	return sso.NewFromConfig(cfg), nil
}

// StartDeviceLoginInput is the API request to begin SSO login.
type StartDeviceLoginInput struct {
	Profile    string
	StartURL   string
	SSORegion  string
}

// StartDeviceLoginOutput is returned when device authorization begins.
type StartDeviceLoginOutput struct {
	LoginID                   string
	VerificationURI           string
	VerificationURIComplete   string
	UserCode                  string
	ExpiresIn                 int
	Interval                  int
}

// StartDeviceLogin registers (if needed), starts device auth, and stores session state.
func (f *DeviceFlow) StartDeviceLogin(ctx context.Context, in StartDeviceLoginInput) (*StartDeviceLoginOutput, error) {
	startURL := in.StartURL
	ssoRegion := in.SSORegion
	profile := in.Profile
	var sessionName string
	if profile != "" && startURL == "" {
		details, err := ResolveSSOForProfile(profile)
		if err != nil {
			return nil, err
		}
		startURL = details.StartURL
		ssoRegion = details.SSORegion
		sessionName = details.SSOSessionName
	}
	if startURL == "" || ssoRegion == "" {
		return nil, fmt.Errorf("startUrl and ssoRegion are required when profile is not set")
	}
	oidc := f.OIDC
	if oidc == nil {
		var err error
		oidc, err = newOIDCClient(ctx, ssoRegion)
		if err != nil {
			return nil, err
		}
	}
	reg, err := oidc.RegisterClient(ctx, &ssooidc.RegisterClientInput{
		ClientName: aws.String("dyno_data"),
		ClientType: aws.String("public"),
		Scopes:     []string{"sso:account:access"},
	})
	if err != nil {
		return nil, fmt.Errorf("register client: %w", err)
	}
	auth, err := oidc.StartDeviceAuthorization(ctx, &ssooidc.StartDeviceAuthorizationInput{
		ClientId:     reg.ClientId,
		ClientSecret: reg.ClientSecret,
		StartUrl:     aws.String(startURL),
	})
	if err != nil {
		return nil, fmt.Errorf("start device authorization: %w", err)
	}
	expires := time.Now().Add(time.Duration(auth.ExpiresIn) * time.Second)
	interval := int(auth.Interval)
	if interval <= 0 {
		interval = 5
	}
	id := newLoginID()
	sess := &LoginSession{
		ID:                      id,
		StartURL:                startURL,
		SSORegion:               ssoRegion,
		Profile:                 profile,
		SSOSessionName:          sessionName,
		ClientID:                aws.ToString(reg.ClientId),
		ClientSecret:            aws.ToString(reg.ClientSecret),
		DeviceCode:              aws.ToString(auth.DeviceCode),
		UserCode:                aws.ToString(auth.UserCode),
		Interval:                interval,
		ExpiresAt:               expires,
		VerificationURI:         aws.ToString(auth.VerificationUri),
		VerificationURIComplete: aws.ToString(auth.VerificationUriComplete),
		createdAt:               time.Now(),
	}
	globalLoginStore.put(sess)
	return &StartDeviceLoginOutput{
		LoginID:                 id,
		VerificationURI:         sess.VerificationURI,
		VerificationURIComplete: sess.VerificationURIComplete,
		UserCode:                sess.UserCode,
		ExpiresIn:               int(auth.ExpiresIn),
		Interval:                interval,
	}, nil
}

// PollTokenResult is the outcome of a CreateToken poll.
type PollTokenResult struct {
	Status        string // pending | authorized
	CacheWritten  bool   `json:"cacheWritten,omitempty"`
	Profile       string `json:"profile,omitempty"`
}

// PollDeviceToken exchanges the device code once (client should retry on pending).
func (f *DeviceFlow) PollDeviceToken(ctx context.Context, loginID string) (*PollTokenResult, error) {
	sess, ok := globalLoginStore.get(loginID)
	if !ok {
		return nil, fmt.Errorf("unknown or expired loginId")
	}
	if time.Now().After(sess.ExpiresAt) {
		return nil, fmt.Errorf("device authorization expired")
	}
	oidc := f.OIDC
	if oidc == nil {
		var err error
		oidc, err = newOIDCClient(ctx, sess.SSORegion)
		if err != nil {
			return nil, err
		}
	}
	out, err := oidc.CreateToken(ctx, &ssooidc.CreateTokenInput{
		ClientId:     aws.String(sess.ClientID),
		ClientSecret: aws.String(sess.ClientSecret),
		DeviceCode:   aws.String(sess.DeviceCode),
		GrantType:    aws.String("urn:ietf:params:oauth:grant-type:device_code"),
	})
	if err != nil {
		var pending *oidctypes.AuthorizationPendingException
		var slow *oidctypes.SlowDownException
		if errors.As(err, &pending) {
			return &PollTokenResult{Status: "pending"}, nil
		}
		if errors.As(err, &slow) {
			return &PollTokenResult{Status: "pending"}, nil
		}
		return nil, fmt.Errorf("create token: %w", err)
	}
	expires := time.Now().Add(time.Duration(out.ExpiresIn) * time.Second)
	sess.AccessToken = aws.ToString(out.AccessToken)
	sess.RefreshToken = aws.ToString(out.RefreshToken)
	sess.TokenExpiresAt = expires
	globalLoginStore.put(sess)

	written, _ := WriteSSOAccessTokenCache(sess.SSOSessionName, sess.StartURL, sess.SSORegion, sess.AccessToken, expires)
	return &PollTokenResult{
		Status:       "authorized",
		CacheWritten: written,
		Profile:      sess.Profile,
	}, nil
}

// SSOAccountSummary is a selectable AWS account.
type SSOAccountSummary struct {
	AccountID   string `json:"accountId"`
	AccountName string `json:"accountName"`
	Email       string `json:"email,omitempty"`
}

// ListSSOAccounts returns accounts visible to the authorized login session.
func ListSSOAccounts(ctx context.Context, loginID string) ([]SSOAccountSummary, error) {
	sess, ok := globalLoginStore.get(loginID)
	if !ok || sess.AccessToken == "" {
		return nil, fmt.Errorf("login not authorized")
	}
	client, err := newSSOClient(ctx, sess.SSORegion)
	if err != nil {
		return nil, err
	}
	var out []SSOAccountSummary
	var token *string
	for {
		resp, err := client.ListAccounts(ctx, &sso.ListAccountsInput{
			AccessToken: aws.String(sess.AccessToken),
			NextToken:   token,
		})
		if err != nil {
			return nil, err
		}
		for _, a := range resp.AccountList {
			out = append(out, SSOAccountSummary{
				AccountID:   aws.ToString(a.AccountId),
				AccountName: aws.ToString(a.AccountName),
				Email:       aws.ToString(a.EmailAddress),
			})
		}
		token = resp.NextToken
		if token == nil || aws.ToString(token) == "" {
			break
		}
	}
	return out, nil
}

// SSORoleSummary is a selectable role within an account.
type SSORoleSummary struct {
	RoleName string `json:"roleName"`
	AccountID string `json:"accountId"`
}

// ListSSORoles returns roles for an account.
func ListSSORoles(ctx context.Context, loginID, accountID string) ([]SSORoleSummary, error) {
	sess, ok := globalLoginStore.get(loginID)
	if !ok || sess.AccessToken == "" {
		return nil, fmt.Errorf("login not authorized")
	}
	client, err := newSSOClient(ctx, sess.SSORegion)
	if err != nil {
		return nil, err
	}
	var out []SSORoleSummary
	var token *string
	for {
		resp, err := client.ListAccountRoles(ctx, &sso.ListAccountRolesInput{
			AccessToken: aws.String(sess.AccessToken),
			AccountId:   aws.String(accountID),
			NextToken:   token,
		})
		if err != nil {
			return nil, err
		}
		for _, r := range resp.RoleList {
			out = append(out, SSORoleSummary{
				RoleName:  aws.ToString(r.RoleName),
				AccountID: accountID,
			})
		}
		token = resp.NextToken
		if token == nil || aws.ToString(token) == "" {
			break
		}
	}
	return out, nil
}

// FetchSSORoleCredentials stores and returns STS credentials for the role (in memory only).
func FetchSSORoleCredentials(ctx context.Context, loginID, accountID, roleName string) (*RoleCredentials, error) {
	sess, ok := globalLoginStore.get(loginID)
	if !ok || sess.AccessToken == "" {
		return nil, fmt.Errorf("login not authorized")
	}
	client, err := newSSOClient(ctx, sess.SSORegion)
	if err != nil {
		return nil, err
	}
	resp, err := client.GetRoleCredentials(ctx, &sso.GetRoleCredentialsInput{
		AccessToken: aws.String(sess.AccessToken),
		AccountId:   aws.String(accountID),
		RoleName:    aws.String(roleName),
	})
	if err != nil {
		return nil, err
	}
	rc := resp.RoleCredentials
	if rc == nil {
		return nil, fmt.Errorf("empty role credentials")
	}
	exp := time.Unix(rc.Expiration/1000, 0)
	creds := &RoleCredentials{
		AccessKeyID:     aws.ToString(rc.AccessKeyId),
		SecretAccessKey: aws.ToString(rc.SecretAccessKey),
		SessionToken:    aws.ToString(rc.SessionToken),
		Expiration:      exp,
	}
	sess.RoleCreds = creds
	globalLoginStore.put(sess)
	return creds, nil
}

// LoginSessionForTest exposes store for unit tests.
func LoginSessionForTest(loginID string) (*LoginSession, bool) {
	return globalLoginStore.get(loginID)
}

// PutLoginSessionForTest injects a session (tests only).
func PutLoginSessionForTest(sess *LoginSession) {
	globalLoginStore.put(sess)
}