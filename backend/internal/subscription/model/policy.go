// Package model holds the platform subscription's types and its approved
// policy (docs/superpowers/plans/2026-11-05-integrations-fiscal-subscription-implementation-plan.md, task 6):
// a 14-day trial, a monthly renewal charged to the stored payment method,
// 7 days of grace with retries on days 1, 3 and 5, then «read and pay» only.
package model

import "time"

type Status string

const (
	Trial     Status = "trial"
	Active    Status = "active"
	Grace     Status = "grace"     // the renewal was declined: everything works while it is retried
	Suspended Status = "suspended" // only reading, closing what is open and paying
)

const (
	TrialPeriod = 14 * 24 * time.Hour
	GracePeriod = 7 * 24 * time.Hour
)

// retries are when a declined renewal is charged again, from the end of the paid period.
var retries = []time.Duration{24 * time.Hour, 72 * time.Hour, 120 * time.Hour}

// Access is the organization's status at now. Only a stored payment method
// earns the grace: a trial that ends without one is suspended at once.
func Access(trial bool, paidThrough time.Time, hasMandate bool, now time.Time) Status {
	switch {
	case now.Before(paidThrough) && trial:
		return Trial
	case now.Before(paidThrough):
		return Active
	case hasMandate && now.Before(paidThrough.Add(GracePeriod)):
		return Grace
	default:
		return Suspended
	}
}

// NextRetry is when to charge again a renewal declined at declinedAt, or
// false once the retries are spent.
func NextRetry(paidThrough, declinedAt time.Time) (time.Time, bool) {
	for _, after := range retries {
		if at := paidThrough.Add(after); at.After(declinedAt) {
			return at, true
		}
	}
	return time.Time{}, false
}

// PaidThrough is the end of the month just paid at now: it follows the last
// period, unless the organization was suspended, which did not use those days.
func PaidThrough(status Status, paidThrough, now time.Time) time.Time {
	if status == Suspended {
		return now.AddDate(0, 1, 0)
	}
	return paidThrough.AddDate(0, 1, 0)
}
