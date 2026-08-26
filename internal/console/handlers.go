package console

import (
	"net/http"
	"strconv"

	"dredgeship/internal/store"
)

func (s *Service) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status":  "ok",
		"service": "dredgeship",
		"store":   s.st.Dir(),
	})
}

func (s *Service) apiState(w http.ResponseWriter, r *http.Request) {
	view, err := s.sv.Snapshot()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (s *Service) apiAudit(w http.ResponseWriter, r *http.Request) {
	limit := 100
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			limit = parsed
		}
	}
	records, err := s.au.Query(limit)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"records": records, "seq": s.bus.Seq()})
}

func (s *Service) apiAuditKeys(w http.ResponseWriter, r *http.Request) {
	keys, err := s.st.Keys(store.PrefixAudit())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	out := make([]map[string]any, 0, len(keys))
	for _, key := range keys {
		seq, ok := s.au.SeqFromKey(key)
		out = append(out, map[string]any{"key": key, "seq": seq, "parsed": ok})
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Service) apiAuditSummary(w http.ResponseWriter, r *http.Request) {
	summary, err := s.au.Summary()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, summary)
}

func (s *Service) apiAuditTopic(w http.ResponseWriter, r *http.Request) {
	topic := r.URL.Query().Get("topic")
	records, err := s.au.ByTopic(topic)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	count, err := s.au.Count(topic)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"topic": topic, "records": records, "count": count})
}

func (s *Service) apiEventRecords(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"records": s.bus.Records(), "seq": s.bus.Seq()})
}

func (s *Service) apiAuditClear(w http.ResponseWriter, r *http.Request) {
	keys, err := s.st.Keys(store.PrefixAudit())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	cleared := 0
	for _, key := range keys {
		if err := s.st.Delete(key); err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		cleared++
	}
	writeJSON(w, http.StatusOK, map[string]int{"cleared": cleared})
}
