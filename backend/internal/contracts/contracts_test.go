package contracts

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
)

type saleConfirmed struct {
	SaleID     uuid.UUID `json:"sale_id"`
	Passengers int       `json:"passengers"`
}

func TestEventPayloadRoundTripsWithoutUntypedIDs(t *testing.T) {
	org, sale := uuid.New(), uuid.New()
	e, err := NewEvent("sale_confirmed", org, sale, "req-1", saleConfirmed{SaleID: sale, Passengers: 2})
	if err != nil {
		t.Fatalf("NewEvent: %v", err)
	}
	if e.ID.Version() != 7 || e.OccurredAt.Location() != time.UTC {
		t.Fatalf("want a UUIDv7 id and a UTC timestamp, got %v %v", e.ID, e.OccurredAt.Location())
	}

	raw, err := json.Marshal(e)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		t.Fatal(err)
	}
	keys := make([]string, 0, len(fields))
	for k := range fields {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	want := []string{"aggregate_id", "correlation_id", "id", "name", "occurred_at", "organization_id", "payload"}
	if !slices.Equal(keys, want) {
		t.Fatalf("event JSON keys = %v, want %v", keys, want)
	}

	var back Event
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatal(err)
	}
	if back.ID != e.ID || back.OrganizationID != org || back.AggregateID != sale || !back.OccurredAt.Equal(e.OccurredAt) ||
		back.Name != e.Name || back.CorrelationID != e.CorrelationID {
		t.Fatalf("event changed in round trip: %+v vs %+v", back, e)
	}
	var payload saleConfirmed
	if err := json.Unmarshal(back.Payload, &payload); err != nil || !reflect.DeepEqual(payload, saleConfirmed{SaleID: sale, Passengers: 2}) {
		t.Fatalf("payload changed in round trip: %s (%v)", back.Payload, err)
	}
}

func TestNewEventRejectsIncompleteEvents(t *testing.T) {
	org, agg := uuid.New(), uuid.New()
	cases := map[string]func() (Event, error){
		"empty name":           func() (Event, error) { return NewEvent("", org, agg, "", struct{}{}) },
		"missing organization": func() (Event, error) { return NewEvent("x", uuid.Nil, agg, "", struct{}{}) },
		"missing aggregate":    func() (Event, error) { return NewEvent("x", org, uuid.Nil, "", struct{}{}) },
		"payload not object":   func() (Event, error) { return NewEvent("x", org, agg, "", []int{1}) },
		"untyped string ID":    func() (Event, error) { return NewEvent("x", org, agg, "", "not-an-object") },
	}
	for name, build := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := build(); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}
