package visualtest

import (
	"os/exec"
	"testing"
)

// TestStopProcessEndsAndReaps pins the teardown TestMain relies on for the
// route-golden demo server: a started process is gone and reaped when
// stopProcess returns, and nothing started is a no-op.
func TestStopProcessEndsAndReaps(t *testing.T) {
	t.Parallel()

	server := exec.CommandContext(t.Context(), "sleep", "30")

	if err := server.Start(); err != nil {
		t.Fatalf("start sleeper: %v", err)
	}

	t.Cleanup(func() { stopProcess(server) })

	stopProcess(server)

	// ProcessState is set by the Wait that reaped the process; a killed
	// one reports a signal, so Exited() alone would read as "still alive".
	if server.ProcessState == nil {
		t.Fatal("the stopped process was not reaped")
	}

	stopProcess(nil)
	stopProcess(exec.CommandContext(t.Context(), "sleep", "30"))
}
