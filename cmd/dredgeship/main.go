package main

import (
	"log"
	"net/http"
	"os"

	"dredgeship/internal/audit"
	"dredgeship/internal/config"
	"dredgeship/internal/console"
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

func main() {
	cfg, err := config.Load(os.Args[1:])
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	st, err := store.New(cfg.DataDir)
	if err != nil {
		log.Fatalf("store: %v", err)
	}
	bus := event.New()
	au, err := audit.New(st, bus)
	if err != nil {
		log.Fatalf("audit: %v", err)
	}
	pu := pump.New(st, bus)
	jt := jet.New(st, bus)
	hp := hopper.New(st, bus)
	vl := valve.New(st, bus)
	ov := overflow.New(st, bus)
	dr := drag.New(st, bus)
	ps := pos.New(st, bus)
	ds := dens.New(st, bus)
	if err := pu.Reload(); err != nil {
		log.Fatalf("pump reload: %v", err)
	}
	if err := jt.Reload(); err != nil {
		log.Fatalf("jet reload: %v", err)
	}
	if err := ds.Reload(); err != nil {
		log.Fatalf("dens reload: %v", err)
	}
	sv := state.New(st, bus, pu, dr, jt, vl, hp, ov, ps, ds)
	cn := console.New(cfg, st, bus, au, pu, jt, hp, vl, ov, dr, ps, ds, sv)
	addr := cfg.Listen()
	log.Printf("dredgeship listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, cn.Router()))
}
