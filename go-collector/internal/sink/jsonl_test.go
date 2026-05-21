package sink

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/x3nl1/laboratornaya-14/go-collector/internal/window"
)

func makeAgg(id string) window.Aggregate {
	return window.Aggregate{
		MeterID:     id,
		WindowStart: time.Date(2026, 5, 21, 12, 0, 0, 0, time.UTC),
		WindowEnd:   time.Date(2026, 5, 21, 12, 0, 10, 0, time.UTC),
		Count:       3,
		AvgPower:    2.5,
		MinPower:    1.0,
		MaxPower:    4.0,
		AvgVoltage:  220.0,
	}
}

func readAll(t *testing.T, p string) []window.Aggregate {
	t.Helper()
	f, err := os.Open(p)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		t.Fatal(err)
	}
	defer f.Close()
	var out []window.Aggregate
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var a window.Aggregate
		if err := json.Unmarshal(sc.Bytes(), &a); err != nil {
			t.Fatalf("bad jsonl line: %v", err)
		}
		out = append(out, a)
	}
	return out
}

func TestJSONLSinkWritesAndCloses(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "out.jsonl")

	s, err := NewJSONLSink(p, 5, 50*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}

	if err := s.Write([]window.Aggregate{makeAgg("METER-0001"), makeAgg("METER-0002")}); err != nil {
		t.Fatal(err)
	}
	if err := s.Write([]window.Aggregate{makeAgg("METER-0003")}); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}

	got := readAll(t, p)
	if len(got) != 3 {
		t.Errorf("want 3 records, got %d", len(got))
	}
}

func TestJSONLSinkBatchTrigger(t *testing.T) {
	// Если batchSize=2, после двух Write'ов файл уже должен содержать
	// записи (без ожидания таймера).
	dir := t.TempDir()
	p := filepath.Join(dir, "out.jsonl")
	s, err := NewJSONLSink(p, 2, time.Hour) // флаш только по batchSize
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	_ = s.Write([]window.Aggregate{makeAgg("M1")})
	_ = s.Write([]window.Aggregate{makeAgg("M2")})

	// дождёмся, пока воркер запишет
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		got := readAll(t, p)
		if len(got) >= 2 {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("timed out waiting for batch flush")
}

func TestJSONLSinkWriteAfterCloseFails(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "out.jsonl")
	s, err := NewJSONLSink(p, 100, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if err := s.Write([]window.Aggregate{makeAgg("M1")}); err == nil {
		t.Error("expected error after Close")
	}
}
