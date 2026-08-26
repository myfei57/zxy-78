package event

const (
	TopicLowered        = "drag.lowered"
	TopicLifted         = "drag.lifted"
	TopicLineStarted    = "drag.line.started"
	TopicPumpStarted    = "pump.started"
	TopicPumpStopped    = "pump.stopped"
	TopicPumpPersisted  = "pump.persisted"
	TopicJetOpened      = "jet.opened"
	TopicGateOpened     = "hopper.gate.opened"
	TopicSeaOpened      = "valve.sea.opened"
	TopicOverflowClosed = "overflow.closed"
	TopicLineDone       = "pos.line.done"
	TopicBaselineSet    = "dens.baseline.set"
	TopicCurveSet       = "pump.curve.set"
	TopicMapRebuilt     = "hopper.map.rebuilt"
	TopicDischargeLock  = "hopper.discharge.locked"
	TopicDischargeFree  = "hopper.discharge.freed"
	TopicAlarmCleared   = "valve.alarm.cleared"
	TopicSnapshot       = "state.snapshot"
)
