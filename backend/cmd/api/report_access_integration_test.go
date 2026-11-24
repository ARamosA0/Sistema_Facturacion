//go:build integration

package main

import (
	"context"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/outbox"
	reportingservice "github.com/ARamosA0/Sistema_Facturacion/backend/internal/reporting/service"
)

type registerSummary struct {
	ID             string  `json:"id"`
	Status         string  `json:"status"`
	ClosedBy       *string `json:"closed_by"`
	SalesCount     int     `json:"sales_count"`
	PassengerCount int     `json:"passenger_count"`
	TotalAmount    int64   `json:"total_amount"`
	DocumentID     *string `json:"document_id"`
}

type totals struct {
	SalesCount     int   `json:"sales_count"`
	PassengerCount int   `json:"passenger_count"`
	TotalAmount    int64 `json:"total_amount"`
}

type cashSessionReport struct {
	CashSession *registerSummary `json:"cash_session"`
	Rows        []struct {
		DepartureID string `json:"departure_id"`
		TotalAmount int64  `json:"total_amount"`
	} `json:"rows"`
	Totals totals `json:"totals"`
}

type dayDetail struct {
	Day          businessDay       `json:"day"`
	CashSessions []registerSummary `json:"cash_sessions"`
	ZDocumentID  *string           `json:"z_document_id"`
	Totals       totals            `json:"totals"`
}

type documentStatus struct {
	Status     string  `json:"status"`
	DocumentID *string `json:"document_id"`
}

// withStore serves the API with an in-memory document store.
func (w *world) withStore() *memoryStore {
	w.t.Helper()
	store := &memoryStore{objects: map[string][]byte{}}
	w.srv = httptest.NewTLSServer(newAPI(w.pool, store))
	w.t.Cleanup(w.srv.Close)
	return store
}

// deliver projects pending events and builds their documents, as cmd/worker does.
func (w *world) deliver(store *memoryStore) {
	w.t.Helper()
	reporting, documents := reportingservice.New(w.pool), reportingservice.NewDocuments(w.pool, store)
	deliver := func(ctx context.Context, e contracts.Event) error {
		if err := reporting.Consume(ctx, e); err != nil {
			return err
		}
		return documents.Consume(ctx, e)
	}
	if _, err := outbox.DispatchPending(context.Background(), w.pool, deliver, 100); err != nil {
		w.t.Fatalf("dispatch: %v", err)
	}
}

func (w *world) myCashSession(c *http.Client) cashSessionReport {
	w.t.Helper()
	var r cashSessionReport
	w.expect(w.do(c, http.MethodGet, w.path("reports/my-cash-session"), nil), http.StatusOK).decode(w.t, &r)
	return r
}

// register opens a register in the point's open day, sells and closes it with an exact count.
func (w *world) register(c *http.Client, passengers int) string {
	w.t.Helper()
	var s session
	w.expect(w.openRegister(c, 0), http.StatusCreated).decode(w.t, &s)
	if passengers > 0 {
		w.expect(w.sell(c, uuid.NewString(), s.ID, passengers), http.StatusCreated)
	}
	w.expect(w.closeSession(c, s.ID, int64(passengers)*4500), http.StatusOK)
	return s.ID
}

// documentOf reads a ready document's ID from its status path as c.
func (w *world) documentOf(c *http.Client, statusPath string) string {
	w.t.Helper()
	var s documentStatus
	w.expect(w.do(c, http.MethodGet, w.path(statusPath), nil), http.StatusOK).decode(w.t, &s)
	if s.Status != "ready" || s.DocumentID == nil {
		w.t.Fatalf("%s: %+v, want a ready document", statusPath, s)
	}
	return *s.DocumentID
}

// download answers the status of a document download as c, without following the redirect.
func (w *world) download(c *http.Client, documentID string) int {
	w.t.Helper()
	jar, _ := cookiejar.New(nil)
	jar.SetCookies(mustParse(w.srv.URL), c.Jar.Cookies(mustParse(w.srv.URL)))
	nc := &http.Client{Transport: c.Transport, Jar: jar,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return w.do(nc, http.MethodGet, w.path("documents/"+documentID+"/download"), nil).status
}

func TestWorkerSeesOnlyItsOwnRegister(t *testing.T) {
	w := newWorld(t)
	w.exec(`UPDATE departures SET capacity = 100`)
	a1, a2 := w.signIn("a1@sales.test"), w.signIn("a2@sales.test")
	day := w.openDay(a1)
	s1 := w.register(a1, 2)
	var s2 session
	w.expect(w.openRegister(a2, 0), http.StatusCreated).decode(t, &s2)
	w.expect(w.sell(a2, uuid.NewString(), s2.ID, 1), http.StatusCreated)
	w.project()
	w.exec(`UPDATE outbox_events SET published_at = NULL`) // redelivery must not double count
	w.project()

	if r := w.myCashSession(a1); r.CashSession == nil || r.CashSession.ID != s1 || r.CashSession.Status != "closed" ||
		len(r.Rows) != 1 || r.Totals.SalesCount != 1 || r.Totals.PassengerCount != 2 || r.Totals.TotalAmount != 9000 {
		t.Fatalf("a1's closed register: %+v", r)
	}
	if r := w.myCashSession(a2); r.CashSession == nil || r.CashSession.ID != s2.ID || r.CashSession.Status != "open" ||
		r.Totals.TotalAmount != 4500 {
		t.Fatalf("a2's open register: %+v", r)
	}

	w.expect(w.closeSession(a2, s2.ID, 4500), http.StatusOK)
	var s3 session
	w.expect(w.openRegister(a1, 0), http.StatusCreated).decode(t, &s3)
	w.project()
	if r := w.myCashSession(a1); r.CashSession == nil || r.CashSession.ID != s3.ID || r.CashSession.Status != "open" ||
		len(r.Rows) != 0 || r.Totals.TotalAmount != 0 {
		t.Fatalf("a1's new register: %+v", r)
	}
	for _, path := range []string{"reports/daily-sales", "reports/business-days", "reports/business-days/" + day.ID} {
		w.expect(w.do(a1, http.MethodGet, w.path(path), nil), http.StatusForbidden)
	}
	w.expect(w.do(w.signIn("owner@sales.test"), http.MethodGet, w.path("reports/my-cash-session"), nil), http.StatusForbidden)
}

func TestWorkerDownloadsOnlyItsLastXAndTheZItClosed(t *testing.T) {
	w := newWorld(t)
	store := w.withStore()
	a1, a2, owner := w.signIn("a1@sales.test"), w.signIn("a2@sales.test"), w.signIn("owner@sales.test")
	day := w.openDay(a1)
	x1, x2, x3 := w.register(a1, 0), w.register(a1, 0), w.register(a2, 0)
	w.deliver(store)
	doc := func(sessionID string) string { return w.documentOf(owner, "cash-sessions/"+sessionID+"/report") }

	if got := w.download(a1, doc(x2)); got != http.StatusFound {
		t.Fatalf("a1 downloading its last X: %d", got)
	}
	w.documentOf(a1, "cash-sessions/"+x2+"/report")
	for name, id := range map[string]string{"its previous X": x1, "a2's X": x3} {
		if got := w.download(a1, doc(id)); got != http.StatusForbidden {
			t.Fatalf("a1 downloading %s: %d, want 403", name, got)
		}
	}
	w.expect(w.do(a1, http.MethodGet, w.path("cash-sessions/"+x1+"/report"), nil), http.StatusForbidden)

	w.expect(w.closeDay(a2, day.ID), http.StatusOK)
	w.deliver(store)
	z1 := w.documentOf(a2, "business-days/"+day.ID+"/report")
	if got := w.download(a2, z1); got != http.StatusFound {
		t.Fatalf("a2 downloading its Z: %d", got)
	}
	if got := w.download(a1, z1); got != http.StatusForbidden {
		t.Fatalf("a1 downloading a2's Z: %d, want 403", got)
	}
	w.expect(w.do(a1, http.MethodGet, w.path("business-days/"+day.ID+"/report"), nil), http.StatusForbidden)

	next := w.openDay(a2)
	w.expect(w.closeDay(a2, next.ID), http.StatusOK)
	w.deliver(store)
	if got := w.download(a2, z1); got != http.StatusForbidden {
		t.Fatalf("a2 downloading an older Z: %d, want 403", got)
	}
	if got := w.download(a2, w.documentOf(a2, "business-days/"+next.ID+"/report")); got != http.StatusFound {
		t.Fatalf("a2 downloading its latest Z: %d", got)
	}
}

func TestOwnerSeesEveryRegisterOfTheDay(t *testing.T) {
	w := newWorld(t)
	store := w.withStore()
	a1, a2, owner := w.signIn("a1@sales.test"), w.signIn("a2@sales.test"), w.signIn("owner@sales.test")
	day := w.openDay(a1)
	s1 := w.register(a1, 1)
	var s2 session
	w.expect(w.openRegister(a2, 0), http.StatusCreated).decode(t, &s2)
	w.expect(w.sell(a2, uuid.NewString(), s2.ID, 2), http.StatusCreated)
	w.deliver(store)

	var d dayDetail
	w.expect(w.do(owner, http.MethodGet, w.path("reports/business-days/"+day.ID), nil), http.StatusOK).decode(t, &d)
	if d.Day.ID != day.ID || d.Day.Status != "open" || d.ZDocumentID != nil || len(d.CashSessions) != 2 || d.Totals.TotalAmount != 13500 {
		t.Fatalf("day detail: %+v", d)
	}
	first, second := d.CashSessions[0], d.CashSessions[1]
	if first.ID != s1 || first.Status != "closed" || first.DocumentID == nil || first.SalesCount != 1 || first.TotalAmount != 4500 ||
		second.ID != s2.ID || second.Status != "open" || second.DocumentID != nil || second.ClosedBy != nil || second.PassengerCount != 2 {
		t.Fatalf("registers in opening order: %+v", d.CashSessions)
	}
	w.expect(w.do(owner, http.MethodGet, w.path("reports/business-days/"+uuid.NewString()), nil), http.StatusNotFound)
}

func TestAdminNeedsARecentReauthenticationForReports(t *testing.T) {
	w := newWorld(t)
	store := w.withStore()
	a1, owner, admin := w.signIn("a1@sales.test"), w.signIn("owner@sales.test"), w.signIn("admin@sales.test")
	day := w.openDay(a1)
	x := w.register(a1, 0)
	w.deliver(store)
	docID := w.documentOf(owner, "cash-sessions/"+x+"/report")
	reads := []string{"reports/daily-sales", "reports/business-days", "reports/business-days/" + day.ID, "cash-sessions/" + x + "/report"}

	for _, path := range reads {
		expectError(t, w.expect(w.do(admin, http.MethodGet, w.path(path), nil), http.StatusForbidden), "reauthentication_required")
	}
	if got := w.download(admin, docID); got != http.StatusForbidden {
		t.Fatalf("admin download without reauthentication: %d", got)
	}
	w.expect(w.do(admin, http.MethodGet, "/v1/organizations/"+w.org.String(), nil), http.StatusOK)
	w.expect(w.do(admin, http.MethodGet, w.path("points-of-sale"), nil), http.StatusOK)

	w.expect(w.do(admin, http.MethodPost, "/v1/auth/reauthenticate", map[string]string{"password": password}), http.StatusNoContent)
	for _, path := range reads {
		w.expect(w.do(admin, http.MethodGet, w.path(path), nil), http.StatusOK)
	}
	if got := w.download(admin, docID); got != http.StatusFound {
		t.Fatalf("admin download after reauthentication: %d", got)
	}

	w.exec(`UPDATE sessions SET reauthenticated_at = now() - interval '16 minutes' WHERE reauthenticated_at IS NOT NULL`)
	expectError(t, w.expect(w.do(admin, http.MethodGet, w.path("reports/daily-sales"), nil), http.StatusForbidden), "reauthentication_required")
}

// Z documents stored before closed_at existed must not hide a worker's new Z.
func TestAnOlderZWithoutCloserDoesNotHideTheWorkersZ(t *testing.T) {
	w := newWorld(t)
	store := w.withStore()
	a2 := w.signIn("a2@sales.test")
	w.exec(`INSERT INTO cash_close_documents (organization_id, business_day_id, point_of_sale_id, object_key)
		VALUES ('` + w.org.String() + `', uuidv7(), '` + w.posA.String() + `', 'organizations/legacy/z.pdf')`)
	day := w.openDay(a2)
	w.expect(w.closeDay(a2, day.ID), http.StatusOK)
	w.deliver(store)

	if got := w.download(a2, w.documentOf(a2, "business-days/"+day.ID+"/report")); got != http.StatusFound {
		t.Fatalf("a2 downloading the Z it just did: %d", got)
	}
}
