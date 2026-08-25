package salt

import (
	"errors"

	"cspplant/internal/store"
)

func (l *Loop) Save(st *store.Store) error {
	return st.Save("salt/config", l.Config())
}

func (l *Loop) Restore(st *store.Store) error {
	var cfg Config
	if err := st.Load("salt/config", &cfg); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil
		}
		return err
	}
	l.calibrationCoeff = cfg.CalibrationCoeff
	return nil
}
