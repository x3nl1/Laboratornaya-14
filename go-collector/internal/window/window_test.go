package window

import (
	"sync"
	"testing"
	"time"

	"github.com/x3nl1/laboratornaya-14/go-collector/internal/meter"
)

func ev(id string, p, v float64, t time.Time) meter.MeterEvent {
	return meter.MeterEvent{MeterID: id, PowerKW: p, Voltage: v, Timestamp: t}
}

func TestTumblingWindowFlush(t *testing.T) {
	t0 := time.Date(2026, 5, 21, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name   string
		events []meter.MeterEvent
		want   []Aggregate
	}{
		{
			name:   "empty window",
			events: nil,
			want:   []Aggregate{},
		},
		{
			name: "single meter",
			events: []meter.MeterEvent{
				ev("METER-0001", 2.0, 220, t0),
				ev("METER-0001", 4.0, 222, t0.Add(time.Second)),
			},
			want: []Aggregate{{
				MeterID: "METER-0001", Count: 2,
				AvgPower: 3.0, MinPower: 2.0, MaxPower: 4.0,
				AvgVoltage: 221.0,
			}},
		},
		{
			name: "two meters",
			events: []meter.MeterEvent{
				ev("METER-0002", 1.0, 220, t0),
				ev("METER-0001", 5.0, 220, t0),
				ev("METER-0002", 3.0, 220, t0),
			},
			want: []Aggregate{
				{MeterID: "METER-0001", Count: 1, AvgPower: 5.0, MinPower: 5.0, MaxPower: 5.0, AvgVoltage: 220.0},
				{MeterID: "METER-0002", Count: 2, AvgPower: 2.0, MinPower: 1.0, MaxPower: 3.0, AvgVoltage: 220.0},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := New(t0, 10*time.Second)
			for _, e := range tt.events {
				w.Add(e)
			}
			got := w.Flush()
			if len(got) != len(tt.want) {
				t.Fatalf("got %d aggregates, want %d", len(got), len(tt.want))
			}
			for i := range got {
				want := tt.want[i]
				if got[i].MeterID != want.MeterID ||
					got[i].Count != want.Count ||
					got[i].AvgPower != want.AvgPower ||
					got[i].MinPower != want.MinPower ||
					got[i].MaxPower != want.MaxPower ||
					got[i].AvgVoltage != want.AvgVoltage {
					t.Errorf("aggregate %d mismatch:\n  got=%+v\n  want=%+v", i, got[i], want)
				}
			}
		})
	}
}

func TestTumblingWindowAdvancesStart(t *testing.T) {
	t0 := time.Date(2026, 5, 21, 12, 0, 0, 0, time.UTC)
	w := New(t0, 5*time.Second)
	w.Add(ev("METER-0001", 1, 220, t0))
	w.Flush()
	if !w.Start().Equal(t0.Add(5 * time.Second)) {
		t.Errorf("after flush start should advance, got %v", w.Start())
	}
}

func TestTumblingWindowConcurrentAdd(t *testing.T) {
	// Гарантируем, что одновременная запись из многих горутин не теряет события.
	t0 := time.Date(2026, 5, 21, 12, 0, 0, 0, time.UTC)
	w := New(t0, time.Hour)
	const goroutines = 16
	const perGoroutine = 1000

	var wg sync.WaitGroup
	wg.Add(goroutines)
	for g := 0; g < goroutines; g++ {
		go func() {
			defer wg.Done()
			for i := 0; i < perGoroutine; i++ {
				w.Add(ev("METER-0001", 1.0, 220, t0))
			}
		}()
	}
	wg.Wait()
	got := w.Flush()
	if len(got) != 1 {
		t.Fatalf("expected 1 meter, got %d", len(got))
	}
	if got[0].Count != goroutines*perGoroutine {
		t.Errorf("lost events under concurrency: count=%d", got[0].Count)
	}
}
