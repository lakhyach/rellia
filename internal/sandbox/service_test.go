package sandbox

import (
	"context"
	"testing"
	"time"

	"github.com/lakhyach/rellia/internal/engine"
	"github.com/lakhyach/rellia/internal/participants/openmeteo"
)

type testForecast struct{}

func (testForecast) Get(_ context.Context, city openmeteo.City) (openmeteo.Forecast, int, error) {
	return openmeteo.Forecast{City: city.Name, TemperatureC: 18, Provider: "Open-Meteo", Attribution: "https://open-meteo.com/"}, 1, nil
}

func TestScenariosFollowEngineTransitions(t *testing.T) {
	svc := &Service{weather: testForecast{}, now: func() time.Time { return time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC) }}
	city, _ := openmeteo.CityByID("singapore")
	cases := []struct {
		scenario  string
		want      engine.WorkflowState
		minEvents int
	}{
		{"success", engine.StateCompleted, 5},
		{"retry", engine.StateCompleted, 7},
		{"compensate", engine.StateFailedManual, 5},
	}
	for _, tc := range cases {
		t.Run(tc.scenario, func(t *testing.T) {
			w, events, _ := svc.execute(context.Background(), city, tc.scenario)
			if w.State != tc.want {
				t.Fatalf("state=%s want %s; steps=%+v events=%+v", w.State, tc.want, w.Steps, events)
			}
			if len(events) < tc.minEvents {
				t.Fatalf("got %d ledger events, want at least %d", len(events), tc.minEvents)
			}
			if tc.scenario == "retry" && w.Steps[2].ActiveAttempt != 2 {
				t.Fatalf("payment attempts=%d, want retry attempt 2", w.Steps[2].ActiveAttempt)
			}
			if tc.scenario == "compensate" && w.Steps[1].State != engine.StepCompensationFailed {
				t.Fatalf("reservation compensation=%s, want failed compensation", w.Steps[1].State)
			}
		})
	}
}
