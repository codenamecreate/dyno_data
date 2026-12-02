package aws

import (
	"context"
	"fmt"
	"os"
)

// DoctorReport aggregates non-secret AWS setup diagnostics.
type DoctorReport struct {
	ConfigPath          string                `json:"configPath"`
	CredentialsPath     string                `json:"credentialsPath"`
	ConfigPresent       bool                  `json:"configPresent"`
	ConfigReadable      bool                  `json:"configReadable"`
	CredentialsPresent  bool                  `json:"credentialsPresent"`
	CredentialsReadable bool                  `json:"credentialsReadable"`
	SSOCacheDir         string                `json:"ssoCacheDir"`
	SSOCacheExists      bool                  `json:"ssoCacheExists"`
	SSOCacheWritable    bool                  `json:"ssoCacheWritable"`
	SSOCacheTip         string                `json:"ssoCacheTip,omitempty"`
	Profiles            []DoctorProfileStatus `json:"profiles,omitempty"`
	Environment         DoctorEnvStatus       `json:"environment"`
	Connectivity        *DoctorConnectivity   `json:"connectivity,omitempty"`
}

// DoctorProfileStatus reports SSO token cache status for a profile (no secrets).
type DoctorProfileStatus struct {
	Name          string `json:"name"`
	SSO           bool   `json:"sso"`
	TokenCached   bool   `json:"tokenCached"`
	TokenExpired  bool   `json:"tokenExpired,omitempty"`
	Region        string `json:"region,omitempty"`
}

// DoctorEnvStatus lists which AWS env vars are set (boolean only).
type DoctorEnvStatus struct {
	AWSAccessKeyID          bool   `json:"awsAccessKeyId"`
	AWSSecretAccessKey      bool   `json:"awsSecretAccessKey"`
	AWSSessionToken         bool   `json:"awsSessionToken"`
	AWSProfile              bool   `json:"awsProfile"`
	AWSProfileValue         string `json:"awsProfileValue,omitempty"`
	AWSRegion               bool   `json:"awsRegion"`
	AWSRegionValue          string `json:"awsRegionValue,omitempty"`
	AWSEndpointURLDynamoDB  bool   `json:"awsEndpointUrlDynamodb"`
	AWSEndpointURLDynamoDBValue string `json:"awsEndpointUrlDynamodbValue,omitempty"`
	HasEnvCredentials       bool   `json:"hasEnvCredentials"`
	HasSessionToken         bool   `json:"hasSessionToken"`
}

// DoctorConnectivity is an optional live check.
type DoctorConnectivity struct {
	OK        bool   `json:"ok"`
	AccountID string `json:"accountId,omitempty"`
	ARN       string `json:"arn,omitempty"`
	Source    string `json:"source,omitempty"`
	Error     string `json:"error,omitempty"`
}

// DoctorOptions configures RunDoctor.
type DoctorOptions struct {
	Profile  string
	Region   string
	Endpoint string
}

// RunDoctor collects filesystem and env diagnostics (never prints secrets).
func RunDoctor(ctx context.Context, opts DoctorOptions, testConn func(ctx context.Context, spec ConnectionSpec) (*DoctorConnectivity, error)) (*DoctorReport, error) {
	cfgPath := sharedConfigPath()
	credPath := sharedCredentialsPath()
	cacheDir := ssoCacheDir()

	r := &DoctorReport{
		ConfigPath:      cfgPath,
		CredentialsPath: credPath,
		SSOCacheDir:     cacheDir,
	}
	if st, err := os.Stat(cfgPath); err == nil {
		r.ConfigPresent = !st.IsDir()
		r.ConfigReadable = isReadable(cfgPath)
	}
	if st, err := os.Stat(credPath); err == nil {
		r.CredentialsPresent = !st.IsDir()
		r.CredentialsReadable = isReadable(credPath)
	}

	exists, writable := CacheDirWritable()
	r.SSOCacheExists = exists
	r.SSOCacheWritable = writable
	if exists && !writable {
		r.SSOCacheTip = "SSO cache is not writable. Mount ~/.aws/sso/cache read-write (remove :ro) so dyno_data and aws CLI can refresh tokens."
	} else if !exists {
		r.SSOCacheTip = "SSO cache directory will be created on first device login when writable."
	}

	profiles, _ := DiscoverProfiles()
	for _, p := range profiles {
		st := DoctorProfileStatus{Name: p.Name, SSO: p.SSO, Region: p.Region}
		if p.SSO {
			details, err := ResolveSSOForProfile(p.Name)
			if err == nil {
				present, expired, _ := SSOCacheTokenStatus(details.SSOSessionName, details.StartURL)
				st.TokenCached = present
				st.TokenExpired = expired
			}
		}
		r.Profiles = append(r.Profiles, st)
	}

	r.Environment = doctorEnvStatus()

	if opts.Profile != "" || opts.Endpoint != "" {
		spec := ConnectionSpec{Region: opts.Region}
		if spec.Region == "" {
			spec.Region = envOrDefault("us-east-1")
		}
		if opts.Endpoint != "" {
			spec.Mode = ModeLocal
			spec.EndpointURL = opts.Endpoint
		} else {
			spec.Mode = ModeProfile
			spec.Profile = opts.Profile
		}
		if testConn != nil {
			conn, err := testConn(ctx, spec)
			if err != nil {
				r.Connectivity = &DoctorConnectivity{OK: false, Error: err.Error()}
			} else {
				r.Connectivity = conn
			}
		}
	}

	return r, nil
}

func doctorEnvStatus() DoctorEnvStatus {
	ak := os.Getenv("AWS_ACCESS_KEY_ID") != ""
	sk := os.Getenv("AWS_SECRET_ACCESS_KEY") != ""
	st := os.Getenv("AWS_SESSION_TOKEN") != ""
	prof := os.Getenv("AWS_PROFILE")
	reg := os.Getenv("AWS_REGION")
	ep := os.Getenv("AWS_ENDPOINT_URL_DYNAMODB")
	return DoctorEnvStatus{
		AWSAccessKeyID:              ak,
		AWSSecretAccessKey:          sk,
		AWSSessionToken:             st,
		AWSProfile:                  prof != "",
		AWSProfileValue:             prof,
		AWSRegion:                   reg != "",
		AWSRegionValue:              reg,
		AWSEndpointURLDynamoDB:      ep != "",
		AWSEndpointURLDynamoDBValue: ep,
		HasEnvCredentials:           ak && sk,
		HasSessionToken:             st,
	}
}

func isReadable(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	_ = f.Close()
	return true
}

func envOrDefault(def string) string {
	if v := os.Getenv("AWS_REGION"); v != "" {
		return v
	}
	return def
}

// FormatDoctorHuman prints a human-readable doctor report.
func FormatDoctorHuman(r *DoctorReport) string {
	var b []byte
	buf := &lineWriter{&b}
	fmt.Fprintf(buf, "dyno_data doctor\n\n")
	fmt.Fprintf(buf, "AWS config:     %s  present=%v readable=%v\n", r.ConfigPath, r.ConfigPresent, r.ConfigReadable)
	fmt.Fprintf(buf, "Credentials:    %s  present=%v readable=%v\n", r.CredentialsPath, r.CredentialsPresent, r.CredentialsReadable)
	fmt.Fprintf(buf, "SSO cache:      %s  exists=%v writable=%v\n", r.SSOCacheDir, r.SSOCacheExists, r.SSOCacheWritable)
	if r.SSOCacheTip != "" {
		fmt.Fprintf(buf, "  tip: %s\n", r.SSOCacheTip)
	}
	env := r.Environment
	fmt.Fprintf(buf, "\nEnvironment variables (set / not set — values never shown):\n")
	fmt.Fprintf(buf, "  AWS_ACCESS_KEY_ID=%v AWS_SECRET_ACCESS_KEY=%v AWS_SESSION_TOKEN=%v\n", env.AWSAccessKeyID, env.AWSSecretAccessKey, env.AWSSessionToken)
	fmt.Fprintf(buf, "  hasEnvCredentials=%v hasSessionToken=%v\n", env.HasEnvCredentials, env.HasSessionToken)
	if env.AWSProfile {
		fmt.Fprintf(buf, "  AWS_PROFILE=%q\n", env.AWSProfileValue)
	}
	if env.AWSRegion {
		fmt.Fprintf(buf, "  AWS_REGION=%q\n", env.AWSRegionValue)
	}
	if len(r.Profiles) > 0 {
		fmt.Fprintf(buf, "\nProfiles:\n")
		for _, p := range r.Profiles {
			if p.SSO {
				fmt.Fprintf(buf, "  %s (SSO) tokenCached=%v tokenExpired=%v region=%s\n", p.Name, p.TokenCached, p.TokenExpired, p.Region)
			} else {
				fmt.Fprintf(buf, "  %s region=%s\n", p.Name, p.Region)
			}
		}
	}
	if r.Connectivity != nil {
		fmt.Fprintf(buf, "\nConnectivity: ok=%v", r.Connectivity.OK)
		if r.Connectivity.AccountID != "" {
			fmt.Fprintf(buf, " account=%s", r.Connectivity.AccountID)
		}
		if r.Connectivity.Error != "" {
			fmt.Fprintf(buf, " error=%s", r.Connectivity.Error)
		}
		fmt.Fprintf(buf, "\n")
	}
	return string(b)
}

type lineWriter struct {
	b *[]byte
}

func (w *lineWriter) Write(p []byte) (int, error) {
	*w.b = append(*w.b, p...)
	return len(p), nil
}