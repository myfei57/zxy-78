package store

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"sort"
	"time"
)

type Snapshot struct {
	Keys    []string
	SHA     string
	AtNanos int64
}

func (s *Store) SnapshotKeys(keys []string) (Snapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows := make([]string, 0, len(keys))
	for _, key := range keys {
		if raw, ok := s.data[key]; ok {
			rows = append(rows, key+"\x00"+string(raw))
		}
	}
	sort.Strings(rows)
	var blob string
	for _, row := range rows {
		blob += row + "\n"
	}
	sum := sha256.Sum256([]byte(blob))
	snap := Snapshot{
		Keys:    append([]string(nil), keys...),
		SHA:     fmt.Sprintf("%x", sum),
		AtNanos: time.Now().UnixNano(),
	}
	if err := s.putLocked(KeyStateSnap, mustJSON(snap)); err != nil {
		return Snapshot{}, err
	}
	return snap, nil
}

func mustJSON(value any) []byte {
	raw, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	return raw
}
