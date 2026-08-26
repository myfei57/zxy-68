package verifycase

import (
	"testing"

	"cspplant/internal/receiver"
	"cspplant/internal/salt"
)

func TestCspSaltFlowBaselineFresh(t *testing.T) {
	recv := receiver.New()
	loop := salt.New()
	loop.Calibrate(recv, 1.2)
	if recv.FlowThreshold() != 1200 {
		t.Fatalf("flow threshold = %v, want 1200", recv.FlowThreshold())
	}
}
