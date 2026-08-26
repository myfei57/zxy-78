package store

import "fmt"

const (
	KeyPumpState     = "pump/state"
	KeyPumpRunning   = "pump/running"
	KeyPumpCurve     = "pump/curve"
	KeyJetOpen       = "jet/open"
	KeyValveSea      = "valve/sea"
	KeyHopperGate    = "hopper/gate"
	KeyHopperMap     = "hopper/map"
	KeyHopperRelease = "hopper/release"
	KeyOverflowGate  = "overflow/gate"
	KeyPosLatch      = "pos/latch"
	KeyPosLine       = "pos/line"
	KeyDragLower     = "drag/lower"
	KeyDragLift      = "drag/lift"
	KeyDragLine      = "drag/line"
	KeyDragWinch     = "drag/winch"
	KeyDensBaseline  = "dens/baseline"
	KeyDensSamples   = "dens/samples"
	KeyAuditSeq      = "audit/seq"
	KeyStateSnap     = "state/snap"
	KeyHopperProbes  = "hopper/probes"
	KeyHopperWash    = "hopper/wash"
	KeyPosWaypoint   = "pos/waypoint"
	KeyValveStroke   = "valve/stroke"
)

func AuditKey(seq int64) string {
	return "audit/rec/" + fmt.Sprintf("%020d", seq)
}

func PrefixAudit() string {
	return "audit/rec/"
}
