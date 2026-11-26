package model

import (
	"testing"
	"time"
)

func TestAccessFollowsTheApprovedPolicy(t *testing.T) {
	end := time.Date(2026, 12, 1, 5, 0, 0, 0, time.UTC)
	day := 24 * time.Hour
	for _, c := range []struct {
		name       string
		trial      bool
		hasMandate bool
		now        time.Time
		want       Status
	}{
		{"trial running", true, false, end.Add(-day), Trial},
		{"trial over without a payment method", true, false, end, Suspended},
		{"trial over with a payment method: grace while it is charged", true, true, end.Add(day), Grace},
		{"paid period running", false, true, end.Add(-time.Second), Active},
		{"renewal declined: grace", false, true, end.Add(6 * day), Grace},
		{"grace over", false, true, end.Add(7 * day), Suspended},
		{"paid period over and the payment method removed", false, false, end.Add(time.Second), Suspended},
	} {
		if got := Access(c.trial, end, c.hasMandate, c.now); got != c.want {
			t.Errorf("%s: Access = %s, want %s", c.name, got, c.want)
		}
	}
}

func TestDeclinedRenewalIsRetriedOnDaysOneThreeAndFive(t *testing.T) {
	end := time.Date(2026, 12, 1, 5, 0, 0, 0, time.UTC)
	day := 24 * time.Hour
	for _, c := range []struct {
		declinedAt time.Time
		want       time.Time
		ok         bool
	}{
		{end, end.Add(day), true},
		{end.Add(day), end.Add(3 * day), true},
		{end.Add(2 * day), end.Add(3 * day), true}, // a payment method added on day 2
		{end.Add(3 * day), end.Add(5 * day), true},
		{end.Add(5 * day), time.Time{}, false},
		{end.Add(9 * day), time.Time{}, false}, // already suspended: the owner pays by hand
	} {
		got, ok := NextRetry(end, c.declinedAt)
		if !got.Equal(c.want) || ok != c.ok {
			t.Errorf("declined at day %v: NextRetry = %v, %v; want %v, %v", c.declinedAt.Sub(end)/day, got, ok, c.want, c.ok)
		}
	}
}

func TestAPaidPeriodStartsWhereTheLastEndedUnlessSuspended(t *testing.T) {
	end := time.Date(2026, 12, 1, 5, 0, 0, 0, time.UTC)
	if got, want := PaidThrough(Grace, end, end.Add(72*time.Hour)), end.AddDate(0, 1, 0); !got.Equal(want) {
		t.Errorf("paid in grace: through %v, want %v", got, want)
	}
	if got, want := PaidThrough(Active, end, end.Add(-time.Hour)), end.AddDate(0, 1, 0); !got.Equal(want) {
		t.Errorf("renewed on time: through %v, want %v", got, want)
	}
	paid := end.Add(10 * 24 * time.Hour)
	if got, want := PaidThrough(Suspended, end, paid), paid.AddDate(0, 1, 0); !got.Equal(want) {
		t.Errorf("paid while suspended: through %v, want %v", got, want)
	}
}
