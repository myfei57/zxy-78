package console

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"dredgeship/internal/audit"
	"dredgeship/internal/config"
	"dredgeship/internal/dens"
	"dredgeship/internal/drag"
	"dredgeship/internal/event"
	"dredgeship/internal/hopper"
	"dredgeship/internal/jet"
	"dredgeship/internal/overflow"
	"dredgeship/internal/pos"
	"dredgeship/internal/pump"
	"dredgeship/internal/state"
	"dredgeship/internal/store"
	"dredgeship/internal/valve"
)

type Service struct {
	cfg config.Config
	st  *store.Store
	bus *event.Bus
	au  *audit.Service
	pu  *pump.Service
	jt  *jet.Service
	hp  *hopper.Service
	vl  *valve.Service
	ov  *overflow.Service
	dr  *drag.Service
	ps  *pos.Service
	ds  *dens.Service
	sv  *state.Service
}

func New(cfg config.Config, st *store.Store, bus *event.Bus, au *audit.Service, pu *pump.Service, jt *jet.Service, hp *hopper.Service, vl *valve.Service, ov *overflow.Service, dr *drag.Service, ps *pos.Service, ds *dens.Service, sv *state.Service) *Service {
	return &Service{
		cfg: cfg,
		st:  st,
		bus: bus,
		au:  au,
		pu:  pu,
		jt:  jt,
		hp:  hp,
		vl:  vl,
		ov:  ov,
		dr:  dr,
		ps:  ps,
		ds:  ds,
		sv:  sv,
	}
}

func (s *Service) Router() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Get("/healthz", s.health)
	r.Get("/", s.pageIndex)
	r.Get("/operations.html", s.pageOperations)
	r.Get("/lines.html", s.pageLines)
	r.Get("/audit.html", s.pageAudit)
	r.Get("/api/state", s.apiState)
	r.Get("/api/audit", s.apiAudit)
	r.Get("/api/audit/keys", s.apiAuditKeys)
	r.Get("/api/audit/summary", s.apiAuditSummary)
	r.Get("/api/audit/topic", s.apiAuditTopic)
	r.Get("/api/audit/filter", s.apiAuditFilter)
	r.Get("/api/event/records", s.apiEventRecords)
	r.Get("/api/state/counters", s.apiStateCounters)
	r.Get("/api/summary", s.apiSummary)
	r.Get("/api/dens/verdict", s.apiDensVerdict)
	r.Get("/api/dens/samples", s.apiDensSamples)
	r.Post("/api/dens/sample", s.apiDensSample)
	r.Get("/api/hopper/verdict", s.apiHopperVerdict)
	r.Get("/api/hopper/level", s.apiHopperLevel)
	r.Get("/api/hopper/probes", s.apiHopperProbes)
	r.Post("/api/hopper/probe", s.apiHopperProbe)
	r.Get("/api/hopper/wash", s.apiHopperWash)
	r.Post("/api/hopper/wash/start", s.apiHopperWashStart)
	r.Post("/api/hopper/wash/stop", s.apiHopperWashStop)
	r.Get("/api/pump/rate", s.apiPumpRate)
	r.Get("/api/pump/pressure", s.apiPumpPressure)
	r.Get("/api/pump/power", s.apiPumpPower)
	r.Get("/api/drag/line", s.apiDragLine)
	r.Get("/api/drag/head", s.apiDragHead)
	r.Get("/api/drag/winch", s.apiDragWinchGet)
	r.Post("/api/drag/winch", s.apiDragWinchPost)
	r.Get("/api/drag/pressure", s.apiDragPressure)
	r.Get("/api/jet/pressure", s.apiJetPressure)
	r.Get("/api/valve/stroke", s.apiValveStrokeGet)
	r.Post("/api/valve/stroke", s.apiValveStrokePost)
	r.Get("/api/overflow/flow", s.apiOverflowFlow)
	r.Get("/api/overflow/judge", s.apiOverflowJudge)
	r.Get("/api/pos/track", s.apiPosTrack)
	r.Get("/api/pos/waypoint", s.apiPosWaypointGet)
	r.Post("/api/pos/waypoint", s.apiPosWaypointPost)
	r.Get("/api/pos/geometry", s.apiPosGeometry)
	r.Get("/api/store/stats", s.apiStoreStats)
	r.Post("/api/store/maintenance", s.apiStoreMaintenance)
	r.Post("/api/drag/lower", s.apiDragLower)
	r.Post("/api/drag/lift", s.apiDragLift)
	r.Post("/api/drag/restart", s.apiDragRestart)
	r.Post("/api/jet/open", s.apiJetOpen)
	r.Post("/api/jet/close", s.apiJetClose)
	r.Post("/api/pump/start", s.apiPumpStart)
	r.Post("/api/pump/resume", s.apiPumpResume)
	r.Post("/api/pump/stop", s.apiPumpStop)
	r.Post("/api/pump/emergency", s.apiPumpEmergency)
	r.Post("/api/pump/shutdown", s.apiPumpShutdown)
	r.Post("/api/pump/curve", s.apiPumpCurve)
	r.Post("/api/hopper/gate", s.apiHopperGate)
	r.Post("/api/hopper/gate/close", s.apiHopperGateClose)
	r.Post("/api/hopper/rebuild", s.apiHopperRebuild)
	r.Post("/api/valve/sea", s.apiValveSea)
	r.Post("/api/valve/sea/reopen", s.apiValveReOpen)
	r.Post("/api/valve/alarm", s.apiValveAlarm)
	r.Post("/api/valve/alarm/clear", s.apiValveAlarmClear)
	r.Post("/api/overflow/close", s.apiOverflowClose)
	r.Post("/api/overflow/open", s.apiOverflowOpen)
	r.Post("/api/dens/calibrate", s.apiDensCalibrate)
	r.Post("/api/pos/line/done", s.apiPosLineDone)
	r.Post("/api/pos/line/next", s.apiPosLineNext)
	r.Post("/api/audit/clear", s.apiAuditClear)
	return r
}
