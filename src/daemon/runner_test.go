package daemon

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestCombineErrors(t *testing.T) {
	first, last := errors.New("first"), errors.New("last")
	if got := combineErrors(nil, nil); got != nil {
		t.Fatalf("expected nil, got %v", got)
	}
	if got := combineErrors(nil, nil, first, nil); got != first {
		t.Fatalf("expected first error, got %v", got)
	}
	got := combineErrors(first, nil, last)
	if !errors.Is(got, last) || !strings.Contains(got.Error(), "first") {
		t.Fatalf("combined error lost details: %v", got)
	}
}

func TestRunUntilStoppedAlreadyClosed(t *testing.T) {
	stop := make(chan struct{})
	close(stop)
	done := make(chan struct{})
	go func() {
		RunUntilStopped(stop)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("daemon did not stop")
	}
}
