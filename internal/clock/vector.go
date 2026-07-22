package clock

type VectorClock map[string]uint64

type Relation int

const (
	Equal Relation = iota // equal
	Ancestor // first clock is older
	Descendant // first clock is newer
	Concurrent // conflicting histories
)

func Compare(a, b VectorClock) Relation {
	aGreater := false
	bGreater := false

	seen := map[string]bool{}

	for node := range a {
		seen[node] = true
	}

	for node := range b {
		seen[node] = true
	}

	for node := range seen {
		aCount := a[node]
		bCount := b[node]

		if aCount > bCount {
			aGreater = true
		}

		if bCount > aCount {
			bGreater = true
		}
	}

	switch {
	case !aGreater && !bGreater:
		return Equal
	case !aGreater && bGreater:
		return Ancestor
	case aGreater && !bGreater:
		return Descendant
	default:
		return Concurrent
	}
}
