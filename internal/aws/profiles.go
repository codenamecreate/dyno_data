package aws

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

// ProfileSummary describes a named AWS config profile without secret material.
type ProfileSummary struct {
	Name      string `json:"name"`
	Region    string `json:"region,omitempty"`
	SSO       bool   `json:"sso"`
	Source    string `json:"source"` // "config" or "credentials"
	IsDefault bool   `json:"isDefault"`
}

// DiscoverProfiles lists profile names from shared config and credentials files.
func DiscoverProfiles() ([]ProfileSummary, error) {
	configPath := sharedConfigPath()
	credPath := sharedCredentialsPath()

	byName := map[string]*ProfileSummary{}

	if entries, err := parseConfigProfiles(configPath); err == nil {
		for _, e := range entries {
			byName[e.Name] = &e
		}
	}

	if names, err := parseCredentialsProfiles(credPath); err == nil {
		for _, name := range names {
			if existing, ok := byName[name]; ok {
				if existing.Source == "config" {
					existing.Source = "config+credentials"
				}
				continue
			}
			byName[name] = &ProfileSummary{
				Name:   name,
				Source: "credentials",
			}
		}
	}

	out := make([]ProfileSummary, 0, len(byName))
	for _, p := range byName {
		out = append(out, *p)
	}
	// stable sort by name
	for i := 0; i < len(out); i++ {
		for j := i + 1; j < len(out); j++ {
			if out[j].Name < out[i].Name {
				out[i], out[j] = out[j], out[i]
			}
		}
	}
	return out, nil
}

func sharedConfigPath() string {
	if p := os.Getenv("AWS_CONFIG_FILE"); p != "" {
		return p
	}
	return filepath.Join(userHome(), ".aws", "config")
}

func sharedCredentialsPath() string {
	if p := os.Getenv("AWS_SHARED_CREDENTIALS_FILE"); p != "" {
		return p
	}
	return filepath.Join(userHome(), ".aws", "credentials")
}

func userHome() string {
	if h := os.Getenv("HOME"); h != "" {
		return h
	}
	return os.Getenv("USERPROFILE")
}

func parseConfigProfiles(path string) ([]ProfileSummary, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var current *ProfileSummary
	var out []ProfileSummary

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			if current != nil {
				out = append(out, *current)
			}
			section := strings.Trim(line, "[]")
			name := sectionName(section)
			current = &ProfileSummary{
				Name:      name,
				Source:    "config",
				IsDefault: name == "default",
			}
			continue
		}
		if current == nil {
			continue
		}
		if k, v, ok := splitKeyValue(line); ok {
			switch k {
			case "region":
				current.Region = v
			case "sso_session", "sso_start_url", "sso_account_id", "sso_role_name":
				current.SSO = true
			}
		}
	}
	if current != nil {
		out = append(out, *current)
	}
	return out, scanner.Err()
}

func sectionName(section string) string {
	section = strings.TrimSpace(section)
	if strings.HasPrefix(strings.ToLower(section), "profile ") {
		return strings.TrimSpace(section[8:])
	}
	return section
}

func parseCredentialsProfiles(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var names []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			name := strings.Trim(line, "[]")
			names = append(names, name)
		}
	}
	return names, scanner.Err()
}

func splitKeyValue(line string) (key, val string, ok bool) {
	parts := strings.SplitN(line, "=", 2)
	if len(parts) != 2 {
		return "", "", false
	}
	return strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]), true
}