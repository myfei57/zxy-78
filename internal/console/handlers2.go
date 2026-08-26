package console

import (
	"net/http"
	"strconv"

	"dredgeship/internal/store"
)

func (s *Service) apiPumpPressure(w http.ResponseWriter, r *http.Request) {
	head, _ := strconv.ParseFloat(r.URL.Query().Get("head"), 64)
	flow, _ := strconv.ParseFloat(r.URL.Query().Get("flow"), 64)
	writeJSON(w, http.StatusOK, map[string]any{
		"pressure": s.pu.Pressure(head, flow),
		"boost":    s.pu.BoostPressure(s.pu.Pressure(head, flow), 120),
		"state":    s.pu.PressureState(),
	})
}

func (s *Service) apiPumpPower(w http.ResponseWriter, r *http.Request) {
	speed, _ := strconv.ParseFloat(r.URL.Query().Get("speed"), 64)
	head, _ := strconv.ParseFloat(r.URL.Query().Get("head"), 64)
	power := s.pu.Power(speed, head)
	writeJSON(w, http.StatusOK, map[string]any{
		"power":    power,
		"factor":   s.pu.PowerFactor(power, 800),
		"overload": s.pu.Overload(power, 800),
	})
}

func (s *Service) apiHopperProbes(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"probes":  s.hp.Probes(),
		"average": s.hp.AverageLevel(),
	})
}

type probeRequest struct {
	Name  string  `json:"name"`
	Level float64 `json:"level"`
}

func (s *Service) apiHopperProbe(w http.ResponseWriter, r *http.Request) {
	var req probeRequest
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	if err := s.hp.SetProbe(req.Name, req.Level); err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, s.hp.Probes())
}

func (s *Service) apiHopperWash(w http.ResponseWriter, r *http.Request) {
	state, err := s.hp.WashStatus()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, state)
}

func (s *Service) apiHopperWashStart(w http.ResponseWriter, r *http.Request) {
	if err := s.hp.StartWash(); err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"running": true})
}

func (s *Service) apiHopperWashStop(w http.ResponseWriter, r *http.Request) {
	if err := s.hp.StopWash(); err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"running": false})
}

func (s *Service) apiOverflowFlow(w http.ResponseWriter, r *http.Request) {
	level, _ := strconv.ParseFloat(r.URL.Query().Get("level"), 64)
	rate, _ := strconv.ParseFloat(r.URL.Query().Get("rate"), 64)
	writeJSON(w, http.StatusOK, map[string]any{
		"flow":     s.ov.Flow(level, rate),
		"spill":    s.ov.SpillVerdict(level, s.hp.Capacity()),
		"residual": s.ov.Residual(level),
	})
}

type waypointRequest struct {
	Name string  `json:"name"`
	Lat  float64 `json:"lat"`
	Lon  float64 `json:"lon"`
}

func (s *Service) apiPosWaypointGet(w http.ResponseWriter, r *http.Request) {
	wp, ok, err := s.ps.Waypoint()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"waypoint": wp, "present": ok})
}

func (s *Service) apiPosWaypointPost(w http.ResponseWriter, r *http.Request) {
	var req waypointRequest
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	if err := s.ps.SetWaypoint(req.Name, req.Lat, req.Lon); err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	distance, present, err := s.ps.DistanceTo(req.Lat, req.Lon)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"waypoint": req, "distance": distance, "present": present})
}

func (s *Service) apiPosGeometry(w http.ResponseWriter, r *http.Request) {
	start, _ := strconv.ParseFloat(r.URL.Query().Get("start"), 64)
	spacing, _ := strconv.ParseFloat(r.URL.Query().Get("spacing"), 64)
	lines, _ := strconv.Atoi(r.URL.Query().Get("lines"))
	if lines <= 0 {
		lines = 5
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"origins": s.ps.Geometry(start, spacing, lines),
		"origin3": s.ps.LineOrigin(3, spacing),
	})
}

func (s *Service) apiDensSamples(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"samples": s.ds.Samples(),
		"average": s.ds.SampleAverage(),
	})
}

type sampleRequest struct {
	Reading float64 `json:"reading"`
}

func (s *Service) apiDensSample(w http.ResponseWriter, r *http.Request) {
	var req sampleRequest
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	if err := s.ds.AddSample(req.Reading); err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"samples": len(s.ds.Samples()), "average": s.ds.SampleAverage()})
}

func (s *Service) apiDragWinchGet(w http.ResponseWriter, r *http.Request) {
	state, ok, err := s.dr.Winch()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"winch": state, "present": ok})
}

type winchRequest struct {
	CableOut float64 `json:"cable_out"`
	Angle    float64 `json:"angle"`
}

func (s *Service) apiDragWinchPost(w http.ResponseWriter, r *http.Request) {
	var req winchRequest
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	if err := s.dr.SetWinch(req.CableOut, req.Angle); err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"winch":   req,
		"limited": s.dr.AngleLimit(req.Angle, 70),
	})
}

func (s *Service) apiDragPressure(w http.ResponseWriter, r *http.Request) {
	depth, _ := strconv.Atoi(r.URL.Query().Get("depth"))
	density, _ := strconv.ParseFloat(r.URL.Query().Get("density"), 64)
	head := s.dr.HeadPressure(depth, density)
	writeJSON(w, http.StatusOK, map[string]any{
		"head":    head,
		"suction": s.dr.SuctionPressure(head),
	})
}

func (s *Service) apiJetPressure(w http.ResponseWriter, r *http.Request) {
	flow, _ := strconv.ParseFloat(r.URL.Query().Get("flow"), 64)
	writeJSON(w, http.StatusOK, map[string]any{
		"pressure": s.jt.Pressure(flow),
		"nozzle":   s.jt.NozzleState(),
	})
}

func (s *Service) apiValveStrokeGet(w http.ResponseWriter, r *http.Request) {
	state, ok, err := s.vl.Stroke()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"stroke": state, "present": ok})
}

type strokeRequest struct {
	Position float64 `json:"position"`
	Target   float64 `json:"target"`
}

func (s *Service) apiValveStrokePost(w http.ResponseWriter, r *http.Request) {
	var req strokeRequest
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	if err := s.vl.SetStroke(req.Position, req.Target); err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"stroke":  req,
		"verdict": s.vl.StrokeVerdict(req.Position, req.Target),
	})
}

func (s *Service) apiStoreStats(w http.ResponseWriter, r *http.Request) {
	stats := s.st.Stats()
	writeJSON(w, http.StatusOK, map[string]any{
		"stats":          stats,
		"has_pump_state": s.st.Has(store.KeyPumpState),
	})
}

type maintenanceRequest struct {
	On bool `json:"on"`
}

func (s *Service) apiStoreMaintenance(w http.ResponseWriter, r *http.Request) {
	var req maintenanceRequest
	if err := readJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	s.st.SetFailWrites(req.On)
	writeJSON(w, http.StatusOK, map[string]bool{"maintenance": s.st.FailWrites()})
}

func (s *Service) apiAuditFilter(w http.ResponseWriter, r *http.Request) {
	topic := r.URL.Query().Get("topic")
	limit := 20
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			limit = parsed
		}
	}
	records, err := s.au.Filter(topic, limit)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"topic": topic, "records": records})
}

func (s *Service) apiStateCounters(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.sv.Counters())
}

func (s *Service) apiSummary(w http.ResponseWriter, r *http.Request) {
	view, err := s.sv.Snapshot()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	auditSum, err := s.au.Summary()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	line, err := s.dr.LineRecord()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	wp, ok, err := s.ps.Waypoint()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"state":        view,
		"counters":     s.sv.Counters(),
		"audit":        auditSum,
		"store":        s.st.Stats(),
		"line":         line,
		"waypoint":     wp,
		"has_waypoint": ok,
		"release":      store.KeyHopperRelease,
	})
}
