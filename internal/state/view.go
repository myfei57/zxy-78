package state

import (
	"dredgeship/internal/dens"
	"dredgeship/internal/drag"
	"dredgeship/internal/hopper"
	"dredgeship/internal/jet"
	"dredgeship/internal/overflow"
	"dredgeship/internal/pos"
	"dredgeship/internal/pump"
	"dredgeship/internal/valve"
)

type View struct {
	AtNanos  int64
	Pump     pump.View
	Drag     drag.View
	Jet      jet.View
	Valve    valve.View
	Hopper   hopper.View
	Overflow overflow.View
	Pos      pos.View
	Dens     dens.View
}
