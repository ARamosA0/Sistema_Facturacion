//go:build integration

package main

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/platform/outbox"
	reportingservice "github.com/ARamosA0/Sistema_Facturacion/backend/internal/reporting/service"
)

func mustParse(raw string) *url.URL {
	u, err := url.Parse(raw)
	if err != nil {
		panic(err)
	}
	return u
}

// memoryStore stands in for S3; platform/storage has its own test against RustFS.
type memoryStore struct {
	mu      sync.Mutex
	objects map[string][]byte
}

func (m *memoryStore) Put(_ context.Context, key string, data []byte, contentType string) error {
	if contentType != "application/pdf" {
		return errors.New("unexpected content type " + contentType)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.objects[key] = data
	return nil
}

func (m *memoryStore) DownloadURL(_ context.Context, key string, ttl time.Duration) (string, error) {
	return "https://storage.test/" + key + "?expires=" + ttl.String(), nil
}

func TestCashCloseDocumentIsGeneratedAndDownloadable(t *testing.T) {
	w := newWorld(t)
	store := &memoryStore{objects: map[string][]byte{}}
	w.srv = httptest.NewTLSServer(newAPI(w.pool, store))
	t.Cleanup(w.srv.Close)
	a1, b1, owner := w.signIn("a1@sales.test"), w.signIn("b1@sales.test"), w.signIn("owner@sales.test")
	noRedirect := func(c *http.Client) *http.Client {
		jar, _ := cookiejar.New(nil)
		jar.SetCookies(mustParse(w.srv.URL), c.Jar.Cookies(mustParse(w.srv.URL)))
		return &http.Client{Transport: c.Transport, Jar: jar,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	}

	s := w.openSession(a1)
	w.expect(w.sell(a1, uuid.NewString(), s.ID, 2), http.StatusCreated)
	w.expect(w.closeSession(a1, s.ID, 13500), http.StatusOK)

	var status struct {
		Status     string  `json:"status"`
		DocumentID *string `json:"document_id"`
	}
	w.expect(w.do(a1, http.MethodGet, w.path("cash-sessions/"+s.ID+"/report"), nil), http.StatusOK).decode(t, &status)
	if status.Status != "pending" || status.DocumentID != nil {
		t.Fatalf("before generation: %+v", status)
	}

	documents := reportingservice.NewDocuments(w.pool, store)
	for range 2 { // redelivery keeps one document
		w.exec(`UPDATE outbox_events SET published_at = NULL`)
		if _, err := outbox.DispatchPending(context.Background(), w.pool, documents.Consume, 100); err != nil {
			t.Fatalf("dispatch: %v", err)
		}
	}
	if n := w.count(`SELECT count(*) FROM cash_close_documents`); n != 1 {
		t.Fatalf("documents = %d, want 1", n)
	}
	key := "organizations/" + w.org.String() + "/cash-closes/" + s.ID + ".pdf"
	pdf := store.objects[key]
	if !bytes.HasPrefix(pdf, []byte("%PDF-")) || !bytes.Contains(pdf, []byte("Diferencia: -S/ 5.00")) {
		t.Fatalf("stored document at %s is not the closing PDF", key)
	}

	w.expect(w.do(a1, http.MethodGet, w.path("cash-sessions/"+s.ID+"/report"), nil), http.StatusOK).decode(t, &status)
	if status.Status != "ready" || status.DocumentID == nil {
		t.Fatalf("after generation: %+v", status)
	}
	download := w.path("documents/" + *status.DocumentID + "/download")
	for _, c := range []*http.Client{noRedirect(a1), noRedirect(owner)} {
		resp, err := c.Get(w.srv.URL + download)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusFound || resp.Header.Get("Location") != "https://storage.test/"+key+"?expires=5m0s" {
			t.Fatalf("download: %d Location=%q", resp.StatusCode, resp.Header.Get("Location"))
		}
	}
	// Another agency's worker can see neither the status nor the document.
	w.expect(w.do(b1, http.MethodGet, w.path("cash-sessions/"+s.ID+"/report"), nil), http.StatusForbidden)
	w.expect(w.do(noRedirect(b1), http.MethodGet, download, nil), http.StatusForbidden)
	w.expect(w.do(owner, http.MethodGet, w.path("documents/"+uuid.NewString()+"/download"), nil), http.StatusNotFound)
}
