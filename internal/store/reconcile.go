package store

import "github.com/EshaanOPatel/gossip-kv/internal/clock"

func Reconcile(existing []Version, incoming Version) []Version {
	result := make([]Version, 0, len(existing)+1)
	keepIncoming := true

	for _, current := range existing {
		relation := clock.Compare(current.Clock, incoming.Clock)

		switch relation {
		case clock.Ancestor:
			// current older than incoming
		case clock.Descendant:
			// current  newer than incoming
			result = append(result, current)
			keepIncoming = false
		case clock.Equal:
			result = append(result, current)
			keepIncoming = false
		case clock.Concurrent:
			result = append(result, current)
		}
	}

	if keepIncoming {
		result = append(result, incoming)
	}

	return result
}
