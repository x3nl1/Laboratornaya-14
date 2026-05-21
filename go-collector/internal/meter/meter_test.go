package meter

import (
	"strings"
	"testing"
	"time"
)

func TestFormatID(t *testing.T) {
	tests := []struct {
		name string
		n    int
		want string
	}{
		{"zero", 0, "METER-0000"},
		{"one digit", 7, "METER-0007"},
		{"three digits", 123, "METER-0123"},
		{"four digits", 9999, "METER-9999"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FormatID(tt.n); got != tt.want {
				t.Errorf("FormatID(%d) = %q, want %q", tt.n, got, tt.want)
			}
		})
	}
}

func TestGeneratorDeterministic(t *testing.T) {
	t.Parallel()
	ts := time.Date(2026, 5, 21, 12, 0, 0, 0, time.UTC)
	g1 := NewGenerator("METER-0001", 42)
	g2 := NewGenerator("METER-0001", 42)
	for i := 0; i < 10; i++ {
		e1 := g1.Next(ts.Add(time.Duration(i) * time.Second))
		e2 := g2.Next(ts.Add(time.Duration(i) * time.Second))
		if e1 != e2 {
			t.Fatalf("expected deterministic output for same seed, got %+v vs %+v", e1, e2)
		}
	}
}

func TestGeneratorVoltageInRange(t *testing.T) {
	t.Parallel()
	g := NewGenerator("METER-0042", 1)
	ts := time.Date(2026, 5, 21, 0, 0, 0, 0, time.UTC)
	for i := 0; i < 1000; i++ {
		e := g.Next(ts.Add(time.Duration(i) * time.Minute))
		if e.Voltage < 200 || e.Voltage > 240 {
			t.Errorf("voltage out of range: %v", e.Voltage)
		}
		if e.PowerKW < 0 {
			t.Errorf("power must be non-negative, got %v", e.PowerKW)
		}
		if !strings.HasPrefix(e.MeterID, "METER-") {
			t.Errorf("bad meter id: %s", e.MeterID)
		}
	}
}

func TestGeneratorDailyProfile(t *testing.T) {
	// Подтверждаем, что пик утром выше, чем ночью.
	t.Parallel()
	g := NewGenerator("METER-0001", 7)

	day := time.Date(2026, 5, 21, 0, 0, 0, 0, time.UTC)
	night := g.Next(day.Add(3 * time.Hour))      // 03:00
	morning := g.Next(day.Add(8 * time.Hour))    // 08:00
	if morning.PowerKW <= night.PowerKW {
		t.Errorf("morning power %v should exceed night %v", morning.PowerKW, night.PowerKW)
	}
}
