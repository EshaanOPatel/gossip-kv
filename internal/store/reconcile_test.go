package store

import (
	"testing"

	"github.com/EshaanOPatel/gossip-kv/internal/clock"
)

func TestReconcileIncomingDescendantReplacesOlderVersion(t *testing.T) {
	existing := []Version{
		NewVersion("old", clock.VectorClock{"node1": 1}, false, "node1"),
	}
	incoming := NewVersion("new", clock.VectorClock{"node1": 2}, false, "node1")

	got := Reconcile(existing, incoming)

	if len(got) != 1 {
		t.Fatalf("len(got) = %d, want 1", len(got))
	}
	if got[0].Value != "new" {
		t.Fatalf("got value %q, want %q", got[0].Value, "new")
	}
}

func TestReconcileIncomingAncestorIsIgnored(t *testing.T) {
	existing := []Version{
		NewVersion("new", clock.VectorClock{"node1": 2}, false, "node1"),
	}
	incoming := NewVersion("old", clock.VectorClock{"node1": 1}, false, "node1")

	got := Reconcile(existing, incoming)

	if len(got) != 1 {
		t.Fatalf("len(got) = %d, want 1", len(got))
	}
	if got[0].Value != "new" {
		t.Fatalf("got value %q, want %q", got[0].Value, "new")
	}
}

func TestReconcileEqualClockKeepsOneVersion(t *testing.T) {
	existing := []Version{
		NewVersion("first", clock.VectorClock{"node1": 1}, false, "node1"),
	}
	incoming := NewVersion("duplicate", clock.VectorClock{"node1": 1}, false, "node1")

	got := Reconcile(existing, incoming)

	if len(got) != 1 {
		t.Fatalf("len(got) = %d, want 1", len(got))
	}
	if got[0].Value != "first" {
		t.Fatalf("got value %q, want %q", got[0].Value, "first")
	}
}

func TestReconcileConcurrentVersionsBecomeSiblings(t *testing.T) {
	existing := []Version{
		NewVersion("from node1", clock.VectorClock{"node1": 1}, false, "node1"),
	}
	incoming := NewVersion("from node2", clock.VectorClock{"node2": 1}, false, "node2")

	got := Reconcile(existing, incoming)

	if len(got) != 2 {
		t.Fatalf("len(got) = %d, want 2", len(got))
	}
}

func TestReconcileTombstoneDescendantReplacesLiveValue(t *testing.T) {
	existing := []Version{
		NewVersion("live", clock.VectorClock{"node1": 1}, false, "node1"),
	}
	incoming := NewVersion("", clock.VectorClock{"node1": 2}, true, "node1")

	got := Reconcile(existing, incoming)

	if len(got) != 1 {
		t.Fatalf("len(got) = %d, want 1", len(got))
	}
	if !got[0].Tombstone {
		t.Fatal("got live value, want tombstone")
	}
}
