package verifycase

import (
	"testing"

	"cspplant/internal/audit"
	"cspplant/internal/field"
	"cspplant/internal/receiver"
	"cspplant/internal/store"
)

func TestCspReceiverCommandMerge(t *testing.T) {
	st := store.New(t.TempDir())
	ctrl := field.New(st, audit.New(st))
	recv := receiver.New()
	recv.SetInterlockReduction(40)
	ctrl.Dispatch(recv, 85)
	if recv.InletSetpoint() != 40 {
		t.Fatalf("inlet setpoint = %v, want 40 (interlock must win)", recv.InletSetpoint())
	}
}
