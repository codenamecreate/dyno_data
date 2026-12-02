package aws

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// SSOProfileDetails holds IAM Identity Center fields resolved from ~/.aws/config.
type SSOProfileDetails struct {
	Profile        string
	StartURL       string
	SSORegion      string
	SSOSessionName string
	AccountID      string
	RoleName       string
	Legacy         bool
}

// SSOSessionDetails is an [sso-session name] block.
type SSOSessionDetails struct {
	Name     string
	StartURL string
	Region   string
}

// ResolveSSOForProfile loads SSO start URL and region for a named profile.
func ResolveSSOForProfile(profile string) (SSOProfileDetails, error) {
	path := sharedConfigPath()
	sessions, err := parseSSOSessions(path)
	if err != nil && !os.IsNotExist(err) {
		return SSOProfileDetails{}, err
	}
	prof, err := parseProfileBlock(path, profile)
	if err != nil {
		return SSOProfileDetails{}, err
	}
	out := SSOProfileDetails{
		Profile:        profile,
		AccountID:      prof["sso_account_id"],
		RoleName:       prof["sso_role_name"],
		SSOSessionName: prof["sso_session"],
	}
	if sess := prof["sso_session"]; sess != "" {
		s, ok := sessions[sess]
		if !ok {
			return SSOProfileDetails{}, fmt.Errorf("profile %q references unknown sso-session %q", profile, sess)
		}
		out.StartURL = s.StartURL
		out.SSORegion = s.Region
		out.SSOSessionName = sess
	} else {
		out.StartURL = prof["sso_start_url"]
		out.SSORegion = prof["sso_region"]
		out.Legacy = true
	}
	if out.StartURL == "" || out.SSORegion == "" {
		return SSOProfileDetails{}, fmt.Errorf("profile %q is not an SSO profile or is missing sso_start_url/sso_region", profile)
	}
	return out, nil
}

func parseSSOSessions(path string) (map[string]SSOSessionDetails, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	out := map[string]SSOSessionDetails{}
	var current *SSOSessionDetails
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			if current != nil && current.Name != "" {
				out[current.Name] = *current
			}
			section := strings.Trim(line, "[]")
			if !strings.HasPrefix(strings.ToLower(section), "sso-session ") {
				current = nil
				continue
			}
			name := strings.TrimSpace(section[len("sso-session "):])
			current = &SSOSessionDetails{Name: name}
			continue
		}
		if current == nil {
			continue
		}
		if k, v, ok := splitKeyValue(line); ok {
			switch k {
			case "sso_start_url":
				current.StartURL = v
			case "sso_region":
				current.Region = v
			}
		}
	}
	if current != nil && current.Name != "" {
		out[current.Name] = *current
	}
	return out, scanner.Err()
}

func parseProfileBlock(path, profile string) (map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	target := profile
	var currentSection string
	vals := map[string]string{}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			currentSection = sectionName(strings.Trim(line, "[]"))
			continue
		}
		if currentSection != target {
			continue
		}
		if k, v, ok := splitKeyValue(line); ok {
			vals[k] = v
		}
	}
	if len(vals) == 0 {
		return nil, fmt.Errorf("profile %q not found in config", profile)
	}
	return vals, scanner.Err()
}