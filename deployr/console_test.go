package main

import (
	"testing"
	"time"
)

func TestBlockedConsole(t *testing.T) {
	// No console consumer in the test. Fill the buffer and keep reporting.
	done := make(chan struct{})
	go func() {
		for i := 0; i < cap(consoleLines)+2; i++ {
			report("test")
		}
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("blocked console stopped progress")
	}
}
