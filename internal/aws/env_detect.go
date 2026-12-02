package aws

import "os"

// EnvCredentialsStatus reports container env credential presence without values.
func EnvCredentialsStatus() (hasEnvCredentials, hasSessionToken bool) {
	ak := os.Getenv("AWS_ACCESS_KEY_ID") != ""
	sk := os.Getenv("AWS_SECRET_ACCESS_KEY") != ""
	st := os.Getenv("AWS_SESSION_TOKEN") != ""
	return ak && sk, st
}