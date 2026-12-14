package scheduler

import (
	"context"
	"log/slog"
	"time"
)

// Run executa o job imediatamente e depois a cada interval, até o ctx ser cancelado.
// As execuções nunca se sobrepõem (rodam na mesma goroutine; ticks perdidos são descartados)
// e um panic no job é registrado em vez de derrubar o processo.
func Run(ctx context.Context, name string, interval time.Duration, job func(context.Context)) {
	if ctx.Err() != nil {
		return
	}
	runSafely(ctx, name, job)

	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			runSafely(ctx, name, job)
		}
	}
}

func runSafely(ctx context.Context, name string, job func(context.Context)) {
	defer func() {
		if r := recover(); r != nil {
			slog.Error("scheduled job panicked", "job", name, "panic", r)
		}
	}()
	job(ctx)
}
