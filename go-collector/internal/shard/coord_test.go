package shard

import (
	"context"
	"testing"
)

func TestMemCoordinatorJoinAssignsUniqueShards(t *testing.T) {
	c := NewMemCoordinator()
	defer c.Close()
	ctx := context.Background()

	a1, err := c.Join(ctx, "pod-a")
	if err != nil {
		t.Fatal(err)
	}
	a2, err := c.Join(ctx, "pod-b")
	if err != nil {
		t.Fatal(err)
	}
	a3, err := c.Join(ctx, "pod-c")
	if err != nil {
		t.Fatal(err)
	}

	if a3.Total != 3 {
		t.Errorf("after third join total=%d, want 3", a3.Total)
	}
	// после трёх join'ов первый узел должен снова получить актуальное Total
	a1New, _ := c.Join(ctx, "pod-a")
	if a1New.Total != 3 {
		t.Errorf("re-join: total=%d, want 3", a1New.Total)
	}
	if a1.ShardID == a2.ShardID || a2.ShardID == a3.ShardID || a1.ShardID == a3.ShardID {
		t.Errorf("shard ids must be unique: %d %d %d", a1.ShardID, a2.ShardID, a3.ShardID)
	}
}

func TestMemCoordinatorLeaveTriggersUpdate(t *testing.T) {
	c := NewMemCoordinator()
	defer c.Close()
	ctx := context.Background()

	_, _ = c.Join(ctx, "pod-a")
	_, _ = c.Join(ctx, "pod-b")

	// drain
	drainUpdates(c.Updates())

	c.Leave("pod-b")

	got := waitUpdate(t, c.Updates())
	if got.Total != 1 {
		t.Errorf("after Leave total=%d, want 1", got.Total)
	}
}

func TestParseShardEnv(t *testing.T) {
	tests := []struct {
		name      string
		env       map[string]string
		wantID    int
		wantTotal int
		wantOK    bool
	}{
		{"empty", map[string]string{}, -1, -1, false},
		{"valid", map[string]string{"SHARD_ID": "1", "SHARD_TOTAL": "3"}, 1, 3, true},
		{"out of range", map[string]string{"SHARD_ID": "5", "SHARD_TOTAL": "3"}, -1, -1, false},
		{"non-numeric", map[string]string{"SHARD_ID": "x", "SHARD_TOTAL": "3"}, -1, -1, false},
		{"negative id", map[string]string{"SHARD_ID": "-1", "SHARD_TOTAL": "3"}, -1, -1, false},
		{"zero total", map[string]string{"SHARD_ID": "0", "SHARD_TOTAL": "0"}, -1, -1, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			get := func(k string) string { return tt.env[k] }
			id, total, ok := ParseShardEnv(get)
			if id != tt.wantID || total != tt.wantTotal || ok != tt.wantOK {
				t.Errorf("got (%d,%d,%v), want (%d,%d,%v)",
					id, total, ok, tt.wantID, tt.wantTotal, tt.wantOK)
			}
		})
	}
}

func drainUpdates(ch <-chan Assignment) {
	for {
		select {
		case <-ch:
		default:
			return
		}
	}
}

func waitUpdate(t *testing.T, ch <-chan Assignment) Assignment {
	t.Helper()
	select {
	case a, ok := <-ch:
		if !ok {
			t.Fatal("update channel closed unexpectedly")
		}
		return a
	default:
		t.Fatal("expected update")
		return Assignment{}
	}
}
