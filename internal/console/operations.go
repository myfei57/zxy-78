package console

import (
	"net/http"

	"dredgeship/internal/event"
)

type lowerRequest struct {
	Depth int `json:"depth"`
}

func (s *Service) apiDragLower(w http.ResponseWriter, r *http.Request) {
	var req lowerRequest
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	s.pu.SetDepth(req.Depth)
	if err := s.dr.Lower(s.pu); err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"lowered": true, "depth": s.dr.Depth()})
}

func (s *Service) apiDragLift(w http.ResponseWriter, r *http.Request) {
	if err := s.dr.Lift(); err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"lifted": true})
}

func (s *Service) apiDragRestart(w http.ResponseWriter, r *http.Request) {
	if err := s.dr.Restart(s.pu); err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"lowered": true, "depth": s.dr.Depth()})
}

func (s *Service) apiJetOpen(w http.ResponseWriter, r *http.Request) {
	if err := s.jt.OpenJet(); err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"open": true})
}

func (s *Service) apiJetClose(w http.ResponseWriter, r *http.Request) {
	if err := s.jt.Close(); err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"open": false})
}

func (s *Service) apiPumpStart(w http.ResponseWriter, r *http.Request) {
	if err := s.pu.Start(s.jt); err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"running": true})
}

func (s *Service) apiPumpResume(w http.ResponseWriter, r *http.Request) {
	if err := s.pu.Resume(s.jt); err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"running": true, "resumed": true})
}

func (s *Service) apiPumpStop(w http.ResponseWriter, r *http.Request) {
	if err := s.pu.Stop(s.ov); err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"running": false})
}

func (s *Service) apiPumpEmergency(w http.ResponseWriter, r *http.Request) {
	if err := s.pu.EmergencyStop(s.ov); err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"running": false, "emergency": true})
}

func (s *Service) apiPumpShutdown(w http.ResponseWriter, r *http.Request) {
	if err := s.pu.Shutdown(s.dr, s.ov); err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"shutdown": true})
}

type curveRequest struct {
	Slope float64 `json:"slope"`
	Base  float64 `json:"base"`
}

func (s *Service) apiPumpCurve(w http.ResponseWriter, r *http.Request) {
	var req curveRequest
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	if err := s.pu.RecalibrateCurve(req.Slope, req.Base); err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, s.pu.CurveView())
}

func (s *Service) apiHopperGate(w http.ResponseWriter, r *http.Request) {
	if err := s.hp.Gate(); err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"gate_open": true})
}

func (s *Service) apiHopperGateClose(w http.ResponseWriter, r *http.Request) {
	if err := s.hp.CloseGate(); err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"gate_open": false})
}

type rebuildRequest struct {
	Compartments map[string]float64 `json:"compartments"`
}

func (s *Service) apiHopperRebuild(w http.ResponseWriter, r *http.Request) {
	var req rebuildRequest
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	if err := s.hp.Rebuild(req.Compartments); err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, s.hp.Compartments())
}

func (s *Service) apiValveSea(w http.ResponseWriter, r *http.Request) {
	if err := s.vl.OpenSea(s.hp); err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"sea_open": s.vl.SeaOpen()})
}

func (s *Service) apiValveReOpen(w http.ResponseWriter, r *http.Request) {
	if err := s.vl.ReopenSea(s.hp); err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"sea_open": true})
}

type alarmRequest struct {
	On bool `json:"on"`
}

func (s *Service) apiValveAlarm(w http.ResponseWriter, r *http.Request) {
	var req alarmRequest
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	if req.On {
		if err := s.vl.SetAlarm(s.hp); err != nil {
			writeErr(w, http.StatusConflict, err)
			return
		}
	} else {
		if err := s.vl.AlarmClear(s.hp); err != nil {
			writeErr(w, http.StatusConflict, err)
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"alarm":           s.vl.AlarmActive(),
		"discharge_ready": s.vl.DischargeReady(s.hp),
		"freed_events":    s.bus.Count(event.TopicDischargeFree),
	})
}

func (s *Service) apiValveAlarmClear(w http.ResponseWriter, r *http.Request) {
	if err := s.vl.AlarmClear(s.hp); err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"alarm":          false,
		"ready":          s.hp.CanDischarge(),
		"cleared_events": s.bus.Count(event.TopicAlarmCleared),
	})
}

func (s *Service) apiOverflowClose(w http.ResponseWriter, r *http.Request) {
	if err := s.ov.Close(); err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"closed": true})
}

func (s *Service) apiOverflowOpen(w http.ResponseWriter, r *http.Request) {
	if err := s.ov.OpenGate(); err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"closed": false})
}

type calibrateRequest struct {
	Baseline float64 `json:"baseline"`
}

func (s *Service) apiDensCalibrate(w http.ResponseWriter, r *http.Request) {
	var req calibrateRequest
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	if err := s.ds.Recalibrate(req.Baseline); err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, s.ds.View())
}

func (s *Service) apiPosLineDone(w http.ResponseWriter, r *http.Request) {
	if err := s.ps.LineDone(); err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"done": s.ps.DoneLines(), "latch": s.ps.Latch()})
}

type nextLineRequest struct {
	ID string `json:"id"`
}

func (s *Service) apiPosLineNext(w http.ResponseWriter, r *http.Request) {
	var req nextLineRequest
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	if err := s.dr.NextLine(s.ps, req.ID); err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"line": s.dr.ActiveLine(), "latch": s.ps.Latch()})
}
