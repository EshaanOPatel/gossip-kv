package clock

import "testing"

func TestCompareEqual(t *testing.T) {
	a := VectorClock{"node1": 2, "node2": 1}
	b := VectorClock{"node1": 2, "node2": 1}

	if got := Compare(a, b); got != Equal {
		t.Fatalf("Compare() = %v, want %v", got, Equal)
	}
}

func TestCompareAncestor(t *testing.T) {
	a := VectorClock{"node1": 1}
	b := VectorClock{"node1": 2}

	if got := Compare(a, b); got != Ancestor {
		t.Fatalf("Compare() = %v, want %v", got, Ancestor)
	}
}

func TestCompareDescendant(t *testing.T) {
	a := VectorClock{"node1": 2, "node2": 1}
	b := VectorClock{"node1": 1}

	if got := Compare(a, b); got != Descendant {
		t.Fatalf("Compare() = %v, want %v", got, Descendant)
	}
}

func TestCompareConcurrent(t *testing.T) {
	a := VectorClock{"node1": 1}
	b := VectorClock{"node2": 1}

	if got := Compare(a, b); got != Concurrent {
		t.Fatalf("Compare() = %v, want %v", got, Concurrent)
	}
}
