package plant

import (
	"cspplant/internal/alarm"
	"cspplant/internal/audit"
	"cspplant/internal/field"
	"cspplant/internal/receiver"
	"cspplant/internal/salt"
	"cspplant/internal/steam"
	"cspplant/internal/store"
	"cspplant/internal/wash"
)

type Plant struct {
	Store    *store.Store
	Audit    *audit.Recorder
	Field    *field.Controller
	Receiver *receiver.Receiver
	Salt     *salt.Loop
	Steam    *steam.Loop
	Alarm    *alarm.Manager
	Wash     *wash.Cart
}

func New(dataDir string) *Plant {
	st := store.New(dataDir)
	rec := audit.New(st)
	return &Plant{
		Store:    st,
		Audit:    rec,
		Field:    field.New(st, rec),
		Receiver: receiver.New(),
		Salt:     salt.New(),
		Steam:    steam.New(),
		Alarm:    alarm.New(),
		Wash:     wash.New(),
	}
}
