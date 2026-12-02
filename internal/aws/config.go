package aws

import (
	"context"
	"fmt"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	awscfg "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
)

// ConnectionMode selects how credentials are resolved for a request.
type ConnectionMode string

const (
	ModeProfile     ConnectionMode = "profile"
	ModeCredentials ConnectionMode = "credentials"
	ModeLocal       ConnectionMode = "local"
	ModeEnv         ConnectionMode = "env"
)

// ConnectionSpec is the client-provided connection context (POST body only — never query strings).
type ConnectionSpec struct {
	Mode            ConnectionMode `json:"mode"`
	Profile         string         `json:"profile,omitempty"`
	Region          string         `json:"region"`
	EndpointURL     string         `json:"endpointUrl,omitempty"`
	AccessKeyID     string         `json:"accessKeyId,omitempty"`
	SecretAccessKey string         `json:"secretAccessKey,omitempty"`
	SessionToken    string         `json:"sessionToken,omitempty"`
	ReadOnly        bool           `json:"readOnly,omitempty"`
}

// LoadAWSConfig builds aws.Config from a ConnectionSpec.
func LoadAWSConfig(ctx context.Context, spec ConnectionSpec) (aws.Config, error) {
	region := spec.Region
	if region == "" {
		region = "us-east-1"
	}

	switch spec.Mode {
	case ModeLocal:
		return loadLocalConfig(ctx, region, spec)
	case ModeProfile, "":
		profile := spec.Profile
		if profile == "" {
			profile = os.Getenv("AWS_PROFILE")
		}
		if profile == "" {
			profile = "default"
		}
		opts := []func(*awscfg.LoadOptions) error{
			awscfg.WithSharedConfigProfile(profile),
			awscfg.WithRegion(region),
		}
		cfg, err := awscfg.LoadDefaultConfig(ctx, opts...)
		if err != nil {
			return aws.Config{}, ClassifyConfigError(profile, err)
		}
		return cfg, nil

	case ModeEnv:
		ak := os.Getenv("AWS_ACCESS_KEY_ID")
		sk := os.Getenv("AWS_SECRET_ACCESS_KEY")
		if ak == "" || sk == "" {
			return aws.Config{}, fmt.Errorf("AWS_ACCESS_KEY_ID and AWS_SECRET_ACCESS_KEY must be set for env credentials mode")
		}
		st := os.Getenv("AWS_SESSION_TOKEN")
		creds := credentials.NewStaticCredentialsProvider(ak, sk, st)
		opts := []func(*awscfg.LoadOptions) error{
			awscfg.WithCredentialsProvider(creds),
			awscfg.WithRegion(region),
		}
		return awscfg.LoadDefaultConfig(ctx, opts...)

	case ModeCredentials:
		if spec.AccessKeyID == "" || spec.SecretAccessKey == "" {
			return aws.Config{}, fmt.Errorf("accessKeyId and secretAccessKey are required for credentials mode")
		}
		creds := credentials.NewStaticCredentialsProvider(
			spec.AccessKeyID,
			spec.SecretAccessKey,
			spec.SessionToken,
		)
		opts := []func(*awscfg.LoadOptions) error{
			awscfg.WithCredentialsProvider(creds),
			awscfg.WithRegion(region),
		}
		return awscfg.LoadDefaultConfig(ctx, opts...)

	default:
		return aws.Config{}, fmt.Errorf("unknown connection mode %q", spec.Mode)
	}
}

func loadLocalConfig(ctx context.Context, region string, spec ConnectionSpec) (aws.Config, error) {
	ak := spec.AccessKeyID
	sk := spec.SecretAccessKey
	if ak == "" {
		ak = "local"
	}
	if sk == "" {
		sk = "local"
	}
	creds := credentials.NewStaticCredentialsProvider(ak, sk, spec.SessionToken)
	return awscfg.LoadDefaultConfig(ctx,
		awscfg.WithCredentialsProvider(creds),
		awscfg.WithRegion(region),
	)
}

// IsLocalEndpoint reports whether the endpoint URL points at emulation (not AWS production).
func (spec ConnectionSpec) IsLocalEndpoint() bool {
	return spec.EndpointURL != "" || spec.Mode == ModeLocal
}