package contracts

import (
	"context"
	"testing"
	"time"
)

func TestRecentlyReauthenticatedHonorsTheWindow(t *testing.T) {
	now := time.Now()
	cases := map[string]struct {
		at   time.Time
		want bool
	}{
		"never":          {time.Time{}, false},
		"14 minutes ago": {now.Add(-14 * time.Minute), true},
		"15 minutes ago": {now.Add(-ReauthenticationWindow), false},
	}
	for name, c := range cases {
		if got := (Principal{ReauthenticatedAt: c.at}).RecentlyReauthenticated(now); got != c.want {
			t.Errorf("%s: RecentlyReauthenticated = %v, want %v", name, got, c.want)
		}
	}
}

func TestCheckPasswordWithoutACheckInContextFails(t *testing.T) {
	if err := CheckPassword(context.Background(), "anything"); err == nil {
		t.Fatal("a missing password check must fail, never pass")
	}
	ctx := WithPasswordCheck(context.Background(), func(_ context.Context, pw string) error {
		if pw != "right" {
			return ErrInvalidPassword
		}
		return nil
	})
	if err := CheckPassword(ctx, "right"); err != nil {
		t.Fatalf("right password: %v", err)
	}
	if err := CheckPassword(ctx, "wrong"); err != ErrInvalidPassword {
		t.Fatalf("wrong password: %v", err)
	}
}
