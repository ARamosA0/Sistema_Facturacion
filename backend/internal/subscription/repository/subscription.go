package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Subscription is an organization's row: the facts its status derives from.
type Subscription struct {
	OrganizationID   uuid.UUID
	PlanID           uuid.NullUUID
	Trial            bool
	PaidThrough      time.Time
	Gateway          *string
	MandateReference *string
	NextChargeAt     *time.Time
}

const subscriptionColumns = `organization_id, plan_id, trial, paid_through, gateway, mandate_reference, next_charge_at`

func GetSubscription(ctx context.Context, q querier, orgID uuid.UUID) (Subscription, error) {
	rows, _ := q.Query(ctx, `SELECT `+subscriptionColumns+` FROM subscriptions WHERE organization_id = $1`, orgID)
	s, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[Subscription])
	return s, notFound(err)
}

func LockSubscription(ctx context.Context, tx pgx.Tx, orgID uuid.UUID) (Subscription, error) {
	rows, _ := tx.Query(ctx, `SELECT `+subscriptionColumns+` FROM subscriptions WHERE organization_id = $1 FOR UPDATE`, orgID)
	s, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[Subscription])
	return s, notFound(err)
}

// CountPointsOfSale locks the organization's row, as creating a point of sale
// does, so a plan and a new point never pass the limit together.
func CountPointsOfSale(ctx context.Context, tx pgx.Tx, orgID uuid.UUID) (int, error) {
	if _, err := tx.Exec(ctx, `SELECT 1 FROM organizations WHERE id = $1 FOR UPDATE`, orgID); err != nil {
		return 0, err
	}
	var n int
	err := tx.QueryRow(ctx, `SELECT count(*) FROM points_of_sale WHERE organization_id = $1`, orgID).Scan(&n)
	return n, err
}

func SetPlan(ctx context.Context, tx pgx.Tx, orgID, planID uuid.UUID, nextChargeAt *time.Time) error {
	_, err := tx.Exec(ctx, `UPDATE subscriptions SET plan_id = $2, next_charge_at = $3, updated_at = now()
		WHERE organization_id = $1`, orgID, planID, nextChargeAt)
	return err
}

func SetMandate(ctx context.Context, tx pgx.Tx, orgID uuid.UUID, gateway, mandate string, nextChargeAt *time.Time) error {
	_, err := tx.Exec(ctx, `UPDATE subscriptions SET gateway = $2, mandate_reference = $3, next_charge_at = $4, updated_at = now()
		WHERE organization_id = $1`, orgID, gateway, mandate, nextChargeAt)
	return err
}

func SetNextCharge(ctx context.Context, tx pgx.Tx, orgID uuid.UUID, nextChargeAt *time.Time) error {
	_, err := tx.Exec(ctx, `UPDATE subscriptions SET next_charge_at = $2, updated_at = now() WHERE organization_id = $1`,
		orgID, nextChargeAt)
	return err
}

// Renew ends the trial and pays the organization through paidThrough, when it renews again.
func Renew(ctx context.Context, tx pgx.Tx, orgID uuid.UUID, paidThrough time.Time) error {
	_, err := tx.Exec(ctx, `UPDATE subscriptions SET trial = false, paid_through = $2, next_charge_at = $2, updated_at = now()
		WHERE organization_id = $1`, orgID, paidThrough)
	return err
}

// DueOrganizations lists the organizations with a charge due, of every organization.
func DueOrganizations(ctx context.Context, q querier, limit int) ([]uuid.UUID, error) {
	rows, _ := q.Query(ctx, `SELECT organization_id FROM subscriptions WHERE next_charge_at <= now()
		ORDER BY next_charge_at LIMIT $1`, limit)
	return pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
}

func InsertCheckout(ctx context.Context, q querier, id, orgID uuid.UUID, gateway string, createdBy uuid.UUID) error {
	_, err := q.Exec(ctx, `INSERT INTO subscription_checkouts (id, organization_id, gateway, created_by) VALUES ($1, $2, $3, $4)`,
		id, orgID, gateway, createdBy)
	return err
}

// CompleteCheckout keeps a verified callback once per gateway event and
// returns its checkout's organization and owner; first is false on a repeat.
func CompleteCheckout(ctx context.Context, tx pgx.Tx, gateway, eventID string, checkoutID uuid.UUID, body []byte) (orgID, createdBy uuid.UUID, first bool, err error) {
	err = tx.QueryRow(ctx, `UPDATE subscription_checkouts SET completed_at = coalesce(completed_at, now())
		WHERE id = $1 AND gateway = $2 RETURNING organization_id, created_by`, checkoutID, gateway).Scan(&orgID, &createdBy)
	if err != nil {
		return orgID, createdBy, false, notFound(err)
	}
	tag, err := tx.Exec(ctx, `INSERT INTO subscription_webhooks (gateway, event_id, checkout_id, body) VALUES ($1, $2, $3, $4)
		ON CONFLICT DO NOTHING`, gateway, eventID, checkoutID, body)
	return orgID, createdBy, tag.RowsAffected() == 1, err
}
