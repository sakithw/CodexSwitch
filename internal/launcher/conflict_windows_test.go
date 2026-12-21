package launcher

import (
	"codexswitch/internal/profile"
	"os"
	"testing"
)

func TestLiveConflict(t *testing.T) {
	pid := uint32(os.Getpid())
	stamp := processStamp(pid)
	editors := []profile.Editor{{Profile: "A", PID: pid, Created: stamp}}
	if stamp == 0 || !conflict(editors, "B") || conflict(editors, "A") {
		t.Fatal("live process check")
	}
	editors[0].Created++
	if conflict(editors, "B") || conflict(nil, "B") {
		t.Fatal("stale process warning")
	}
}
