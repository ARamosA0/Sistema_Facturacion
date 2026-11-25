package fake

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/ARamosA0/Sistema_Facturacion/backend/internal/passengerpayments/model"
)

func TestFollowingThePaymentLinkDeliversASignedPaidCallback(t *testing.T) {
	p, err := New([]byte(`{"signing_key":"whsec_dev_key"}`))
	if err != nil {
		t.Fatal(err)
	}
	order := uuid.New()
	checkout, err := p.CreateOrder(context.Background(), model.CreateOrderInput{Reference: order.String(), Amount: 4500, Currency: "PEN"})
	if err != nil {
		t.Fatal(err)
	}

	var got model.ProviderEvent
	r := chi.NewRouter()
	r.Route("/v1/webhooks", DevRoutes(func(ctx context.Context, provider string, id uuid.UUID, h http.Header, body []byte) error {
		if provider != "fakepay" || id != order {
			t.Fatalf("delivered %s %s", provider, id)
		}
		got, err = p.VerifyWebhook(ctx, h, body)
		return err
	}))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, checkout.PaymentURL, nil))

	if rec.Code != http.StatusOK || err != nil {
		t.Fatalf("status %d, verify err %v", rec.Code, err)
	}
	if !got.Paid || got.Amount != 4500 || got.Currency != "PEN" || got.ProviderReference != checkout.ProviderReference {
		t.Fatalf("callback = %+v", got)
	}
}
