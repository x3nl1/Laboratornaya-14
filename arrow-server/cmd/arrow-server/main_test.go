package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/apache/arrow/go/v14/arrow/ipc"
)

func writeFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	p := filepath.Join(dir, "agg.jsonl")
	body := `{"meter_id":"M1","window_start":"2026-05-21T12:00:00Z","window_end":"2026-05-21T12:00:10Z","count":1,"avg_power_kw":1,"min_power_kw":1,"max_power_kw":1,"sum_kwh":0.001,"avg_voltage":220}
{"meter_id":"M2","window_start":"2026-05-21T12:00:00Z","window_end":"2026-05-21T12:00:10Z","count":2,"avg_power_kw":2,"min_power_kw":2,"max_power_kw":2,"sum_kwh":0.002,"avg_voltage":221}
`
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestHandleHealth(t *testing.T) {
	rr := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/health", nil)
	handleHealth(rr, req)
	if rr.Code != http.StatusOK {
		t.Errorf("got %d, want 200", rr.Code)
	}
	if rr.Body.String() != "ok" {
		t.Errorf("body=%q", rr.Body.String())
	}
}

func TestHandleArrow(t *testing.T) {
	source := writeFixture(t)

	rr := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/aggregates.arrow", nil)
	handleArrow(source)(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status=%d, body=%s", rr.Code, rr.Body.String())
	}
	if got := rr.Header().Get("Content-Type"); got != "application/vnd.apache.arrow.stream" {
		t.Errorf("content-type=%q", got)
	}

	r, err := ipc.NewReader(bytes.NewReader(rr.Body.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Release()

	if !r.Next() {
		t.Fatal("expected at least one record")
	}
	if r.Record().NumRows() != 2 {
		t.Errorf("rows=%d, want 2", r.Record().NumRows())
	}
}

func TestHandleArrowMissingSource(t *testing.T) {
	rr := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/aggregates.arrow", nil)
	handleArrow("/no/such/file.jsonl")(rr, req)
	if rr.Code != http.StatusNotFound {
		t.Errorf("got %d, want 404", rr.Code)
	}
}

func TestHandleJSONStream(t *testing.T) {
	source := writeFixture(t)

	rr := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/aggregates.json", nil)
	handleJSON(source)(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status=%d", rr.Code)
	}
	if rr.Header().Get("Content-Type") != "application/x-jsonlines" {
		t.Error("expected jsonlines content-type")
	}
	body, _ := io.ReadAll(rr.Body)
	if !bytes.Contains(body, []byte("M1")) || !bytes.Contains(body, []byte("M2")) {
		t.Errorf("expected both meters in body, got %q", body)
	}
}
