package verifycase

import (
	"testing"

	"cspplant/internal/receiver"
	"cspplant/internal/salt"
)

func TestCspReceiverFlowGate(t *testing.T) {
	recv := receiver.New()
	loop := salt.New()
	err := loop.Startup(recv)
	if err == nil {
		t.Fatal("startup must fail when salt flow is not confirmed")
	}
	if loop.PumpRunning() {
		t.Fatal("pump must not run before flow confirmation")
	}
}
