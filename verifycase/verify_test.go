package verifycase

import (
	"testing"

	"cspplant/internal/alarm"
	"cspplant/internal/receiver"
)

func TestCspReceiverFaultLatchReset(t *testing.T) {
	recv := receiver.New()
	mgr := alarm.New()
	mgr.Raise("receiver-overheat")
	recv.SetDerate(0.4)
	mgr.Confirm(recv, "receiver-overheat", 300)
	if mgr.Latched("receiver-overheat") {
		t.Fatal("latch must be cleared after confirm")
	}
	if recv.Derate() != 1.0 {
		t.Fatalf("derate = %v, want 1.0", recv.Derate())
	}
}
