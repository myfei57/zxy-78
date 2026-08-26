package console

import (
	"net/http"
	"strconv"
)

func (s *Service) apiDensVerdict(w http.ResponseWriter, r *http.Request) {
	reading, err := strconv.ParseFloat(r.URL.Query().Get("reading"), 64)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"verdict":    s.ds.VerdictOf(reading),
		"efficiency": s.ds.Efficiency(reading),
		"baseline":   s.ds.Baseline(),
		"offset":     s.ds.Offset(),
		"revision":   s.ds.Revision(),
	})
}

func (s *Service) apiHopperVerdict(w http.ResponseWriter, r *http.Request) {
	level, err := strconv.ParseFloat(r.URL.Query().Get("level"), 64)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"full":     s.hp.FullVerdict(level),
		"fullness": s.hp.Fullness(level),
	})
}

func (s *Service) apiHopperLevel(w http.ResponseWriter, r *http.Request) {
	speed, err := strconv.ParseFloat(r.URL.Query().Get("speed"), 64)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"level": s.hp.EstimateLevel(s.pu, speed),
		"full":  s.hp.FullVerdict(s.hp.EstimateLevel(s.pu, speed)),
	})
}

func (s *Service) apiPumpRate(w http.ResponseWriter, r *http.Request) {
	speed, err := strconv.ParseFloat(r.URL.Query().Get("speed"), 64)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"rate":         s.pu.RateAt(speed),
		"time_to_fill": s.pu.TimeToFill(speed, s.hp.Capacity()),
	})
}

func (s *Service) apiDragLine(w http.ResponseWriter, r *http.Request) {
	rec, err := s.dr.LineRecord()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, rec)
}

func (s *Service) apiDragHead(w http.ResponseWriter, r *http.Request) {
	reading, err := strconv.ParseFloat(r.URL.Query().Get("reading"), 64)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, s.dr.Head(s.ds, reading))
}

func (s *Service) apiOverflowJudge(w http.ResponseWriter, r *http.Request) {
	level, err := strconv.ParseFloat(r.URL.Query().Get("level"), 64)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"full": s.ov.JudgeFull(s.hp, level),
	})
}

func (s *Service) apiPosTrack(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.ps.Track())
}
