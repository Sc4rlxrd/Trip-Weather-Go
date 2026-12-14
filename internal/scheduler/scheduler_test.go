package scheduler

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func signal(ch chan struct{}) {
	select {
	case ch <- struct{}{}:
	default:
	}
}

func TestRunExecutesRepeatedlyAndStopsOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	calls := make(chan struct{}, 10)
	done := make(chan struct{})
	go func() {
		defer close(done)
		Run(ctx, "test", 5*time.Millisecond, func(context.Context) { signal(calls) })
	}()

	for range 3 {
		select {
		case <-calls:
		case <-time.After(2 * time.Second):
			t.Fatal("o job não executou")
		}
	}
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Run não parou depois do cancel")
	}
}

func TestRunSurvivesPanic(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := make(chan struct{}, 10)
	var n atomic.Int32

	go Run(ctx, "test", 5*time.Millisecond, func(context.Context) {
		if n.Add(1) == 1 {
			panic("boom")
		}
		signal(calls)
	})

	select {
	case <-calls:
	case <-time.After(2 * time.Second):
		t.Fatal("o scheduler morreu depois do panic")
	}
}
