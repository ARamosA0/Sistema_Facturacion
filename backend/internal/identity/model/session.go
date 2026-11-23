package model

import "time"

type Session struct {
	Token     string // opaque; only its SHA-256 digest is stored
	ExpiresAt time.Time
	Principal Principal
}
