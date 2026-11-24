package contracts

import (
	"context"
	"errors"
	"time"
)

// ReauthenticationWindow is how long a confirmed password lets an admin read
// an organization's sales.
const ReauthenticationWindow = 15 * time.Minute

var (
	ErrInvalidPassword          = errors.New("invalid password")
	ErrReauthenticationRequired = errors.New("reauthentication required")
)

func (p Principal) RecentlyReauthenticated(now time.Time) bool {
	return !p.ReauthenticatedAt.IsZero() && now.Sub(p.ReauthenticatedAt) < ReauthenticationWindow
}

// PasswordCheck confirms the password of the session's user; identity puts it
// in the request context so other modules can ask without importing identity.
type PasswordCheck func(ctx context.Context, password string) error

type passwordCheckKey struct{}

func WithPasswordCheck(ctx context.Context, check PasswordCheck) context.Context {
	return context.WithValue(ctx, passwordCheckKey{}, check)
}

// CheckPassword fails when no check is in the context: a missing check never
// lets an action through.
func CheckPassword(ctx context.Context, password string) error {
	check, ok := ctx.Value(passwordCheckKey{}).(PasswordCheck)
	if !ok {
		return errors.New("no password check in context")
	}
	return check(ctx, password)
}
