package config

import (
	"encoding/base64"
	"fmt"
	"strings"
	"testing"
)

func TestIntegrationsKeyIsA32ByteBase64KeyThatNeverPrints(t *testing.T) {
	t.Setenv("INTEGRATIONS_KEY", "")
	if _, err := IntegrationsKey(); err == nil || !strings.Contains(err.Error(), "INTEGRATIONS_KEY") {
		t.Fatalf("missing key: err = %v, want one naming INTEGRATIONS_KEY", err)
	}

	short := base64.StdEncoding.EncodeToString([]byte("too-short-a-key"))
	t.Setenv("INTEGRATIONS_KEY", short)
	if _, err := IntegrationsKey(); err == nil || strings.Contains(err.Error(), short) {
		t.Fatalf("short key: err = %v, want an error that does not quote it", err)
	}

	raw := "0123456789abcdef0123456789abcdef"
	t.Setenv("INTEGRATIONS_KEY", base64.StdEncoding.EncodeToString([]byte(raw)))
	key, err := IntegrationsKey()
	if err != nil || key.Reveal() != raw {
		t.Fatalf("IntegrationsKey = %v", err)
	}
	if s := fmt.Sprintf("%v %+v %s", key, key, key); strings.Contains(s, "0123") {
		t.Fatalf("the key printed: %s", s)
	}
}
