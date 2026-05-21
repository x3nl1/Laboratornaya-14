package arrowio

import (
	"bytes"
	"strings"
	"testing"

	"github.com/apache/arrow/go/v14/arrow/ipc"
	"github.com/apache/arrow/go/v14/arrow/memory"
)

func sampleAggs() []Aggregate {
	return []Aggregate{
		{MeterID: "METER-0001", WindowStart: "2026-05-21T12:00:00Z", WindowEnd: "2026-05-21T12:00:10Z",
			Count: 10, AvgPower: 3.5, MinPower: 3.1, MaxPower: 3.9, SumKWh: 0.0097, AvgVoltage: 220.5},
		{MeterID: "METER-0002", WindowStart: "2026-05-21T12:00:00Z", WindowEnd: "2026-05-21T12:00:10Z",
			Count: 10, AvgPower: 4.2, MinPower: 3.8, MaxPower: 4.6, SumKWh: 0.0117, AvgVoltage: 219.7},
	}
}

func TestSchemaFields(t *testing.T) {
	s := Schema()
	wantFields := []string{
		"meter_id", "window_start", "window_end", "count",
		"avg_power_kw", "min_power_kw", "max_power_kw", "sum_kwh", "avg_voltage",
	}
	if len(s.Fields()) != len(wantFields) {
		t.Fatalf("got %d fields, want %d", len(s.Fields()), len(wantFields))
	}
	for i, f := range s.Fields() {
		if f.Name != wantFields[i] {
			t.Errorf("field[%d]=%q, want %q", i, f.Name, wantFields[i])
		}
	}
}

func TestBuildRecordRoundTrip(t *testing.T) {
	pool := memory.NewGoAllocator()
	rec, err := BuildRecord(pool, sampleAggs())
	if err != nil {
		t.Fatal(err)
	}
	defer rec.Release()

	if rec.NumRows() != 2 {
		t.Errorf("rows=%d, want 2", rec.NumRows())
	}
	if rec.NumCols() != 9 {
		t.Errorf("cols=%d, want 9", rec.NumCols())
	}
}

func TestWriteIPCAndReadBack(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteIPC(&buf, sampleAggs()); err != nil {
		t.Fatal(err)
	}
	if buf.Len() == 0 {
		t.Fatal("expected non-empty IPC stream")
	}

	r, err := ipc.NewReader(&buf)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Release()

	if !r.Next() {
		t.Fatal("expected at least one record")
	}
	rec := r.Record()
	if rec.NumRows() != 2 {
		t.Errorf("rows=%d, want 2", rec.NumRows())
	}
}

func TestDecodeJSONL(t *testing.T) {
	// два валидных, разделены переводом строки
	jsonl := `{"meter_id":"M1","window_start":"2026-05-21T12:00:00Z","window_end":"2026-05-21T12:00:10Z","count":1,"avg_power_kw":1,"min_power_kw":1,"max_power_kw":1,"sum_kwh":0.001,"avg_voltage":220}
{"meter_id":"M2","window_start":"2026-05-21T12:00:00Z","window_end":"2026-05-21T12:00:10Z","count":2,"avg_power_kw":2,"min_power_kw":2,"max_power_kw":2,"sum_kwh":0.002,"avg_voltage":221}
`
	got, err := DecodeJSONL(strings.NewReader(jsonl))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("want 2, got %d", len(got))
	}
	if got[1].MeterID != "M2" {
		t.Errorf("got[1].MeterID=%q", got[1].MeterID)
	}
}

func TestBuildRecordBadTimestamp(t *testing.T) {
	_, err := BuildRecord(memory.NewGoAllocator(), []Aggregate{
		{MeterID: "M1", WindowStart: "not-a-time", WindowEnd: "2026-05-21T12:00:10Z"},
	})
	if err == nil {
		t.Error("expected error for malformed timestamp")
	}
}
