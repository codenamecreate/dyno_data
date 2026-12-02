package aws

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"
)

// RoleCredentials holds short-lived STS keys from GetRoleCredentials (memory only).
type RoleCredentials struct {
	AccessKeyID     string    `json:"accessKeyId"`
	SecretAccessKey string    `json:"secretAccessKey"`
	SessionToken    string    `json:"sessionToken"`
	Expiration      time.Time `json:"expiration"`
}

// LoginSession tracks an in-flight or completed device authorization.
type LoginSession struct {
	ID                      string
	StartURL                string
	SSORegion               string
	Profile                 string
	SSOSessionName          string
	ClientID                string
	ClientSecret            string
	DeviceCode              string
	UserCode                string
	Interval                int
	ExpiresAt               time.Time
	VerificationURI         string
	VerificationURIComplete string
	AccessToken             string
	RefreshToken            string
	TokenExpiresAt          time.Time
	RoleCreds               *RoleCredentials
	createdAt               time.Time
}

type loginStore struct {
	mu       sync.Mutex
	sessions map[string]*LoginSession
}

var globalLoginStore = &loginStore{sessions: map[string]*LoginSession{}}

func newLoginID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (s *loginStore) put(sess *LoginSession) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cleanupLocked()
	s.sessions[sess.ID] = sess
}

func (s *loginStore) get(id string) (*LoginSession, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cleanupLocked()
	sess, ok := s.sessions[id]
	return sess, ok
}

func (s *loginStore) cleanupLocked() {
	cutoff := time.Now().Add(-2 * time.Hour)
	for id, sess := range s.sessions {
		if sess.createdAt.Before(cutoff) && sess.ExpiresAt.Before(time.Now()) {
			delete(s.sessions, id)
		}
	}
}