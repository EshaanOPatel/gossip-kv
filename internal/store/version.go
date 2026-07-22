package store

import (
	"time"

	"github.com/EshaanOPatel/gossip-kv/internal/clock"
)

type Version struct {
	Value     string
	Clock     clock.VectorClock
	Tombstone bool
	Timestamp time.Time
	Origin    string
}

func NewVersion(value string, vc clock.VectorClock, tombstone bool, origin string) Version {
	return Version{
		Value:     value,
		Clock:     vc,
		Tombstone: tombstone,
		Timestamp: time.Now().UTC(),
		Origin:    origin,
	}
}
