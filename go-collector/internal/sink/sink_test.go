package sink

import (
	"errors"
	"testing"

	"github.com/x3nl1/laboratornaya-14/go-collector/internal/window"
)

type fakeSink struct {
	writes [][]window.Aggregate
	closed bool
	err    error
}

func (f *fakeSink) Write(b []window.Aggregate) error {
	f.writes = append(f.writes, b)
	return f.err
}

func (f *fakeSink) Close() error {
	f.closed = true
	return nil
}

func TestMultiSinkWritesToAll(t *testing.T) {
	a := &fakeSink{}
	b := &fakeSink{}
	m := NewMultiSink(a, b)
	batch := []window.Aggregate{{MeterID: "M1"}}
	if err := m.Write(batch); err != nil {
		t.Fatal(err)
	}
	if len(a.writes) != 1 || len(b.writes) != 1 {
		t.Errorf("each sink should get one batch, got a=%d b=%d", len(a.writes), len(b.writes))
	}
}

func TestMultiSinkPropagatesFirstError(t *testing.T) {
	a := &fakeSink{err: errors.New("fail-a")}
	b := &fakeSink{} // успешный
	m := NewMultiSink(a, b)
	err := m.Write([]window.Aggregate{{MeterID: "M1"}})
	if err == nil {
		t.Fatal("expected error from first sink")
	}
	// второй sink всё равно получил батч
	if len(b.writes) != 1 {
		t.Errorf("second sink should still receive batch despite error in first")
	}
}

func TestMultiSinkCloseAll(t *testing.T) {
	a := &fakeSink{}
	b := &fakeSink{}
	m := NewMultiSink(a, b)
	_ = m.Close()
	if !a.closed || !b.closed {
		t.Error("expected all sinks closed")
	}
}
