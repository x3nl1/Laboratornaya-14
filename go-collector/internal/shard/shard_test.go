package shard

import (
	"fmt"
	"testing"
)

func TestMeterShard(t *testing.T) {
	tests := []struct {
		name    string
		meterID string
		total   int
		wantOK  func(int) bool
	}{
		{"single shard always 0", "METER-0001", 1, func(s int) bool { return s == 0 }},
		{"three shards in range", "METER-0042", 3, func(s int) bool { return s >= 0 && s < 3 }},
		{"zero total fallback", "METER-0001", 0, func(s int) bool { return s == 0 }},
		{"negative total fallback", "METER-0001", -5, func(s int) bool { return s == 0 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MeterShard(tt.meterID, tt.total)
			if !tt.wantOK(got) {
				t.Errorf("MeterShard(%q,%d)=%d", tt.meterID, tt.total, got)
			}
		})
	}
}

func TestMeterShardStable(t *testing.T) {
	// Для одного и того же id и total результат всегда одинаков.
	t.Parallel()
	for total := 1; total <= 8; total++ {
		s1 := MeterShard("METER-0123", total)
		s2 := MeterShard("METER-0123", total)
		if s1 != s2 {
			t.Errorf("unstable shard for total=%d: %d != %d", total, s1, s2)
		}
	}
}

func TestMeterShardEvenDistribution(t *testing.T) {
	// На 1000 счётчиках каждый из 4 шардов должен получить хотя бы 200.
	t.Parallel()
	const total = 4
	counts := make([]int, total)
	for i := 0; i < 1000; i++ {
		s := MeterShard(fmt.Sprintf("METER-%04d", i), total)
		counts[s]++
	}
	for i, c := range counts {
		if c < 200 {
			t.Errorf("shard %d underloaded: %d", i, c)
		}
	}
}

func TestAssignmentOwns(t *testing.T) {
	// Для total=3 каждый id принадлежит ровно одному шарду.
	t.Parallel()
	const total = 3
	assignments := []Assignment{
		{ShardID: 0, Total: total, Owner: "pod-0"},
		{ShardID: 1, Total: total, Owner: "pod-1"},
		{ShardID: 2, Total: total, Owner: "pod-2"},
	}
	for i := 0; i < 100; i++ {
		id := fmt.Sprintf("METER-%04d", i)
		owners := 0
		for _, a := range assignments {
			if a.Owns(id) {
				owners++
			}
		}
		if owners != 1 {
			t.Errorf("meter %s claimed by %d shards, want 1", id, owners)
		}
	}
}
