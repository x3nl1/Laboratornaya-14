package main

import (
	"context"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/x3nl1/laboratornaya-14/go-collector/internal/meter"
	"github.com/x3nl1/laboratornaya-14/go-collector/internal/shard"
	"github.com/x3nl1/laboratornaya-14/go-collector/internal/sink"
	"github.com/x3nl1/laboratornaya-14/go-collector/internal/window"
)

func TestBuildGeneratorsRespectsShard(t *testing.T) {
	const total = 100
	tests := []struct {
		shardID, shardTotal int
	}{
		{0, 1}, {0, 3}, {1, 3}, {2, 3}, {0, 4}, {3, 4},
	}
	for _, tt := range tests {
		t.Run("shard_"+strconv.Itoa(tt.shardID)+"_of_"+strconv.Itoa(tt.shardTotal), func(t *testing.T) {
			a := shard.Assignment{ShardID: tt.shardID, Total: tt.shardTotal, Owner: "test"}
			gens := buildGenerators(a, total)

			expected := 0
			for i := 0; i < total; i++ {
				if a.Owns(meter.FormatID(i)) {
					expected++
				}
			}
			if len(gens) != expected {
				t.Errorf("got %d generators, want %d (shard %d/%d)", len(gens), expected, tt.shardID, tt.shardTotal)
			}
		})
	}
}

func TestBuildSinksRequiresAtLeastOne(t *testing.T) {
	cfg := config{} // ни out, ни nats
	if _, err := buildSinks(cfg); err == nil {
		t.Error("expected error when no sink configured")
	}
}

func TestBuildSinksJSONLOnly(t *testing.T) {
	dir := t.TempDir()
	cfg := config{
		output:     filepath.Join(dir, "out.jsonl"),
		batchSize:  10,
		flushEvery: time.Second,
	}
	sinks, err := buildSinks(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(sinks) != 1 {
		t.Errorf("want 1 sink, got %d", len(sinks))
	}
	for _, s := range sinks {
		_ = s.Close()
	}
}

func TestRunPipelineRespectsContextTimeout(t *testing.T) {
	dir := t.TempDir()
	js, err := sink.NewJSONLSink(filepath.Join(dir, "out.jsonl"), 5, 100*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	multi := sink.NewMultiSink(js)
	defer multi.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 600*time.Millisecond)
	defer cancel()

	w := window.New(time.Now().UTC().Truncate(200*time.Millisecond), 200*time.Millisecond)
	gens := []*meter.Generator{meter.NewGenerator("METER-0001", 1)}

	cfg := config{
		tickEvery:  50 * time.Millisecond,
		windowSize: 200 * time.Millisecond,
	}
	if err := runPipeline(ctx, cfg, w, gens, multi); err != nil {
		t.Errorf("runPipeline returned error: %v", err)
	}
}
