package receiver

import (
	"errors"

	"cspplant/internal/store"
)

func (r *Receiver) Save(st *store.Store) error {
	return st.Save("receiver/config", r.Config())
}

func (r *Receiver) Restore(st *store.Store) error {
	var cfg Config
	if err := st.Load("receiver/config", &cfg); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil
		}
		return err
	}
	r.flowThreshold = cfg.FlowThreshold
	r.inletSetpoint = cfg.InletSetpoint
	r.interlockReduction = cfg.InterlockReduction
	return nil
}
