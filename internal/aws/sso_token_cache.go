package aws

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// ssoAccessTokenCache is the AWS CLI v2 compatible OIDC access token cache shape.
type ssoAccessTokenCache struct {
	AccessToken string `json:"accessToken"`
	ExpiresAt   string `json:"expiresAt"`
	Region      string `json:"region"`
	StartURL    string `json:"startUrl"`
}

// SSOTokenCacheKey returns the cache filename stem (without path) for a session.
func SSOTokenCacheKey(ssoSessionName, startURL string) string {
	h := sha1.New()
	if ssoSessionName != "" {
		h.Write([]byte(ssoSessionName))
	} else {
		h.Write([]byte(startURL))
	}
	return hex.EncodeToString(h.Sum(nil)) + ".json"
}

// WriteSSOAccessTokenCache writes an access token to ~/.aws/sso/cache when writable.
func WriteSSOAccessTokenCache(ssoSessionName, startURL, ssoRegion, accessToken string, expiresAt time.Time) (written bool, err error) {
	dir := ssoCacheDir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return false, err
	}
	if !dirWritable(dir) {
		return false, nil
	}
	payload := ssoAccessTokenCache{
		AccessToken: accessToken,
		ExpiresAt:   expiresAt.UTC().Format(time.RFC3339),
		Region:      ssoRegion,
		StartURL:    startURL,
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return false, err
	}
	name := SSOTokenCacheKey(ssoSessionName, startURL)
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return false, fmt.Errorf("write sso cache: %w", err)
	}
	return true, nil
}

func ssoCacheDir() string {
	if h := userHome(); h != "" {
		return filepath.Join(h, ".aws", "sso", "cache")
	}
	return ""
}

// CacheDirWritable reports whether the SSO cache directory can be created and written.
func CacheDirWritable() (exists bool, writable bool) {
	dir := ssoCacheDir()
	if dir == "" {
		return false, false
	}
	info, err := os.Stat(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return false, dirWritable(dir)
		}
		return false, false
	}
	return info.IsDir(), dirWritable(dir)
}

func dirWritable(dir string) bool {
	test := filepath.Join(dir, ".dyno_data_write_test")
	if err := os.WriteFile(test, []byte("x"), 0o600); err != nil {
		return false
	}
	_ = os.Remove(test)
	return true
}

// SSOCacheTokenStatus reports whether a cache file exists and if the token is past expiry (best effort).
func SSOCacheTokenStatus(ssoSessionName, startURL string) (present bool, expired bool, err error) {
	dir := ssoCacheDir()
	if dir == "" {
		return false, false, nil
	}
	path := filepath.Join(dir, SSOTokenCacheKey(ssoSessionName, startURL))
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return false, false, nil
		}
		return false, false, err
	}
	var c ssoAccessTokenCache
	if err := json.Unmarshal(data, &c); err != nil {
		return true, true, nil
	}
	if c.ExpiresAt == "" {
		return true, false, nil
	}
	t, err := time.Parse(time.RFC3339, c.ExpiresAt)
	if err != nil {
		return true, true, nil
	}
	return true, time.Now().After(t), nil
}