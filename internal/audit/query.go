package audit

import (
	"sort"
	"strconv"
	"strings"

	"dredgeship/internal/store"
)

func (s *Service) Query(limit int) ([]Record, error) {
	keys, err := s.st.Keys(store.PrefixAudit())
	if err != nil {
		return nil, err
	}
	sort.Sort(sort.Reverse(sort.StringSlice(keys)))
	if limit > 0 && len(keys) > limit {
		keys = keys[:limit]
	}
	records := make([]Record, 0, len(keys))
	for _, key := range keys {
		var rec Record
		if ok, err := s.st.Get(key, &rec); err != nil {
			return nil, err
		} else if ok {
			records = append(records, rec)
		}
	}
	return records, nil
}

func (s *Service) ByTopic(topic string) ([]Record, error) {
	all, err := s.Query(0)
	if err != nil {
		return nil, err
	}
	out := make([]Record, 0, len(all))
	for _, rec := range all {
		if rec.Topic == topic {
			out = append(out, rec)
		}
	}
	return out, nil
}

func (s *Service) SeqFromKey(key string) (int64, bool) {
	parts := strings.Split(key, "/")
	if len(parts) == 0 {
		return 0, false
	}
	seq, err := strconv.ParseInt(parts[len(parts)-1], 10, 64)
	if err != nil {
		return 0, false
	}
	return seq, true
}
