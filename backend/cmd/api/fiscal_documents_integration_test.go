//go:build integration

package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"testing"

	"github.com/google/uuid"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/contracts"
	fiscalmodel "github.com/ARamosA0/Sistema_Facturacion/backend/internal/fiscal/model"
	fiscalservice "github.com/ARamosA0/Sistema_Facturacion/backend/internal/fiscal/service"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/outbox"
	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/secrets"
)

// script is an issuer whose answers a test decides; it records every call.
type script struct {
	name   string
	log    *[]string
	mu     *sync.Mutex
	submit func(fiscalmodel.Submission) (fiscalmodel.Result, error)
	lookup func(key string) (fiscalmodel.Lookup, error)
	seen   *[]fiscalmodel.Submission
}

func (s script) Name() string { return s.name }

func (s script) Submit(_ context.Context, sub fiscalmodel.Submission) (fiscalmodel.Result, error) {
	s.mu.Lock()
	*s.log, *s.seen = append(*s.log, s.name+".submit"), append(*s.seen, sub)
	s.mu.Unlock()
	return s.submit(sub)
}

func (s script) FindByIdempotencyKey(_ context.Context, key string) (fiscalmodel.Lookup, error) {
	s.mu.Lock()
	*s.log = append(*s.log, s.name+".lookup")
	s.mu.Unlock()
	return s.lookup(key)
}

var accepted = fiscalmodel.Result{Accepted: true, XML: []byte("<xml/>"), CDR: []byte("<cdr/>")}

func acceptAll(fiscalmodel.Submission) (fiscalmodel.Result, error) { return accepted, nil }
func down(fiscalmodel.Submission) (fiscalmodel.Result, error) {
	return fiscalmodel.Result{}, fiscalmodel.ErrUnavailable
}
func silent(fiscalmodel.Submission) (fiscalmodel.Result, error) {
	return fiscalmodel.Result{}, fiscalmodel.ErrIndeterminate
}
func notThere(string) (fiscalmodel.Lookup, error) { return fiscalmodel.Lookup{}, nil }
func wasAccepted(string) (fiscalmodel.Lookup, error) {
	return fiscalmodel.Lookup{Found: true, Result: accepted}, nil
}

// files keeps what the fiscal module stores, by key.
type files struct {
	mu   sync.Mutex
	puts map[string]string // key → content type
}

func (f *files) Put(_ context.Context, key string, _ []byte, contentType string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, dup := f.puts[key]; dup {
		return errors.New("overwrote " + key)
	}
	f.puts[key] = contentType
	return nil
}

type issuance struct {
	w     *world
	svc   *fiscalservice.Service
	files *files
	log   []string
	seen  []fiscalmodel.Submission
	mu    sync.Mutex
}

// withIssuers sets the organization's issuers A (priority 1) and B (2) with
// the given behaviour, and turns issuance on.
func (w *world) withIssuers(a, b script) *issuance {
	w.t.Helper()
	key := make([]byte, 32)
	_, _ = rand.Read(key)
	env, _ := secrets.NewEnvelope(key)
	in := &issuance{w: w, files: &files{puts: map[string]string{}}}
	adapters := map[string]fiscalmodel.Adapter{}
	for _, s := range []script{a, b} {
		s.log, s.seen, s.mu = &in.log, &in.seen, &in.mu
		adapters[s.name] = func(json.RawMessage) (fiscalmodel.Issuer, error) { return s, nil }
	}
	in.svc = fiscalservice.New(w.pool, env, adapters)
	in.svc.Files = in.files
	var ownerID uuid.UUID
	if err := w.pool.QueryRow(context.Background(), `SELECT id FROM users WHERE email = 'owner@sales.test'`).Scan(&ownerID); err != nil {
		w.t.Fatal(err)
	}
	owner := contracts.Principal{UserID: ownerID, Role: contracts.RoleOwner, OrganizationID: uuid.NullUUID{UUID: w.org, Valid: true}}
	for i, name := range []string{a.name, b.name} {
		cfg := fiscalmodel.ConfigureInput{Enabled: true, Priority: i + 1, Credentials: json.RawMessage(`{"api_key":"k"}`)}
		if _, err := in.svc.Configure(context.Background(), owner, w.org, name, cfg); err != nil {
			w.t.Fatal(err)
		}
	}
	w.setIssuance(w.signIn("owner@sales.test"), nil, true, http.StatusOK)
	return in
}

// sellBoleta sells one seat with a boleta and hands sale_confirmed to the fiscal module.
func (in *issuance) sellBoleta(c *http.Client, sessionID, key string) {
	in.w.t.Helper()
	in.w.expect(in.w.sellWith(c, key, sessionID, boleta("12345678")), http.StatusCreated)
	if _, err := outbox.DispatchPending(context.Background(), in.w.pool, in.svc.Consume, 100); err != nil {
		in.w.t.Fatal(err)
	}
}

func (in *issuance) document() (status, provider, number string) {
	in.w.t.Helper()
	err := in.w.pool.QueryRow(context.Background(), `SELECT status, coalesce(accepted_by, ''), series || '-' || lpad(number::text, 8, '0')
		FROM fiscal_documents`).Scan(&status, &provider, &number)
	if err != nil {
		in.w.t.Fatal(err)
	}
	return
}

func TestAnIssuerThatDidNotAnswerIsAskedBeforeTryingTheNext(t *testing.T) {
	w := newWorld(t)
	in := w.withIssuers(script{name: "sunat", submit: silent, lookup: wasAccepted}, script{name: "pse", submit: acceptAll, lookup: notThere})
	a1 := w.signIn("a1@sales.test")
	in.sellBoleta(a1, w.openSession(a1).ID, "k1")

	if n, err := in.svc.IssueDue(context.Background()); err != nil || n != 1 {
		t.Fatalf("IssueDue = %d, %v", n, err)
	}
	if status, by, number := in.document(); status != "accepted" || by != "sunat" || number != "B001-00000001" {
		t.Fatalf("document = %s by %q, %s; want accepted by the issuer that did receive it", status, by, number)
	}
	if fmt.Sprint(in.log) != "[sunat.submit sunat.lookup]" {
		t.Fatalf("calls = %v; the second issuer must not be tried", in.log)
	}
	if len(in.files.puts) != 3 {
		t.Fatalf("stored files = %d, want the XML, CDR and PDF", len(in.files.puts))
	}
}

func TestAnIssuerProvenNotToHaveItHandsOverWithTheSameNumber(t *testing.T) {
	w := newWorld(t)
	in := w.withIssuers(script{name: "sunat", submit: silent, lookup: notThere}, script{name: "pse", submit: acceptAll, lookup: notThere})
	a1 := w.signIn("a1@sales.test")
	in.sellBoleta(a1, w.openSession(a1).ID, "k1")

	if _, err := in.svc.IssueDue(context.Background()); err != nil {
		t.Fatal(err)
	}
	if status, by, _ := in.document(); status != "accepted" || by != "pse" {
		t.Fatalf("document = %s by %q, want accepted by pse", status, by)
	}
	if len(in.seen) != 2 || in.seen[0] != in.seen[1] {
		t.Fatalf("submissions = %+v; both issuers must get the same series, number and key", in.seen)
	}
}

func TestAnUnknownStateStopsTheFailoverUntilARetry(t *testing.T) {
	w := newWorld(t)
	unknown := func(string) (fiscalmodel.Lookup, error) { return fiscalmodel.Lookup{}, errors.New("lookup timed out") }
	in := w.withIssuers(script{name: "sunat", submit: silent, lookup: unknown}, script{name: "pse", submit: acceptAll, lookup: notThere})
	a1 := w.signIn("a1@sales.test")
	in.sellBoleta(a1, w.openSession(a1).ID, "k1")

	if _, err := in.svc.IssueDue(context.Background()); err != nil {
		t.Fatal(err)
	}
	if status, _, _ := in.document(); status != "retry_scheduled" {
		t.Fatalf("document is %s, want retry_scheduled", status)
	}
	if fmt.Sprint(in.log) != "[sunat.submit sunat.lookup]" {
		t.Fatalf("calls = %v; pse must not be tried while sunat may have it", in.log)
	}
}

func TestAllIssuersDownLeaveTheSaleConfirmedAndTheDocumentPending(t *testing.T) {
	w := newWorld(t)
	sunatUp := false
	submit := func(s fiscalmodel.Submission) (fiscalmodel.Result, error) {
		if sunatUp {
			return accepted, nil
		}
		return down(s)
	}
	in := w.withIssuers(script{name: "sunat", submit: submit, lookup: notThere}, script{name: "pse", submit: down, lookup: notThere})
	a1 := w.signIn("a1@sales.test")
	in.sellBoleta(a1, w.openSession(a1).ID, "k1")

	if _, err := in.svc.IssueDue(context.Background()); err != nil {
		t.Fatal(err)
	}
	if status, _, _ := in.document(); status != "retry_scheduled" {
		t.Fatalf("document is %s, want retry_scheduled", status)
	}
	if n := w.count(`SELECT count(*) FROM sales WHERE status = 'confirmed'`); n != 1 {
		t.Fatal("an issuer outage touched the sale")
	}
	if n, _ := in.svc.IssueDue(context.Background()); n != 0 {
		t.Fatal("a scheduled retry ran before its time")
	}
	sunatUp = true
	w.exec(`UPDATE fiscal_documents SET next_attempt_at = now()`)
	if _, err := in.svc.IssueDue(context.Background()); err != nil {
		t.Fatal(err)
	}
	if status, by, number := in.document(); status != "accepted" || by != "sunat" || number != "B001-00000001" {
		t.Fatalf("after the outage: %s by %q, %s", status, by, number)
	}
}

func TestEachPointAndKindHasItsSeriesWithConsecutiveNumbers(t *testing.T) {
	w := newWorld(t)
	in := w.withIssuers(script{name: "sunat", submit: acceptAll, lookup: notThere}, script{name: "pse", submit: acceptAll, lookup: notThere})
	a1, b1 := w.signIn("a1@sales.test"), w.signIn("b1@sales.test")
	sa, sb := w.openSession(a1), w.openSession(b1)
	w.exec(`UPDATE departures SET capacity = 40`)
	for i := range 3 {
		w.expect(w.sellWith(a1, fmt.Sprint("a", i), sa.ID, boleta("12345678")), http.StatusCreated)
	}
	w.expect(w.sellWith(b1, "b", sb.ID, boleta("87654321")), http.StatusCreated)
	w.expect(w.sellWith(a1, "f", sa.ID, factura("20123456789", "Expreso Sur SAC")), http.StatusCreated)

	for range 2 { // five dispatchers at once, then every event delivered again
		var wg sync.WaitGroup
		for range 5 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for { // one event at a time until none is left
					n, err := outbox.DispatchPending(context.Background(), w.pool, in.svc.Consume, 1)
					if err != nil {
						t.Error(err)
					}
					if err != nil || n == 0 {
						return
					}
				}
			}()
		}
		wg.Wait()
		w.exec(`UPDATE outbox_events SET published_at = NULL`)
	}

	got := map[string]int{}
	rows, _ := w.pool.Query(context.Background(), `SELECT series || '-' || number FROM fiscal_documents`)
	for rows.Next() {
		var s string
		_ = rows.Scan(&s)
		got[s]++
	}
	want := map[string]int{"B001-1": 1, "B001-2": 1, "B001-3": 1, "B002-1": 1, "F001-1": 1}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("documents = %v, want %v (one per sale)", got, want)
	}
}
