package audit

import (
	"context"
	"encoding/json"
	"testing"
)

func TestRecordRejectsIncompleteEventsBeforeTouchingStorage(t *testing.T) {
	valid := Event{Action: "worker.created", ResourceType: "user", Origin: "203.0.113.7"}
	cases := map[string]func(e *Event){
		"missing action":        func(e *Event) { e.Action = "" },
		"missing resource type": func(e *Event) { e.ResourceType = "" },
		"missing origin":        func(e *Event) { e.Origin = "" },
		"invalid before JSON":   func(e *Event) { e.Before = json.RawMessage(`{"x":`) },
		"invalid after JSON":    func(e *Event) { e.After = json.RawMessage(`not json`) },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			e := valid
			mutate(&e)
			// A nil database proves validation happens before any write.
			if err := NewService(nil).Record(context.Background(), e); err == nil {
				t.Fatal("expected a validation error")
			}
		})
	}
}
