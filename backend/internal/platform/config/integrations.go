package config

import (
	"encoding/base64"
	"errors"
	"os"
)

// IntegrationsKey is the master key that seals integration credentials
// (platform/secrets): 32 bytes in standard base64. Only the API server needs
// it, so it is read apart from Load. In production it comes from the secrets manager.
func IntegrationsKey() (Secret, error) {
	encoded := os.Getenv("INTEGRATIONS_KEY")
	if encoded == "" {
		return "", errors.New("INTEGRATIONS_KEY is required")
	}
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(raw) != 32 {
		return "", errors.New("INTEGRATIONS_KEY must be 32 bytes in base64")
	}
	return Secret(raw), nil
}
