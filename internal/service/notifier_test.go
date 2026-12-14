package service

import (
	"context"
	"sync"
	"testing"
	"time"
)

type fakeSender struct {
	mu   sync.Mutex
	sent []string
	ch   chan string
}

func (f *fakeSender) Send(_ context.Context, text string) error {
	f.mu.Lock()
	f.sent = append(f.sent, text)
	f.mu.Unlock()
	if f.ch != nil {
		select {
		case f.ch <- text:
		default:
		}
	}
	return nil
}

func (f *fakeSender) snapshot() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.sent...)
}

func TestDispatcherDeliversInOrder(t *testing.T) {
	s := &fakeSender{ch: make(chan string, 10)}
	d := NewDispatcher(s, 10)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); d.Run(ctx) }()

	want := []string{"a", "b", "c"}
	for _, m := range want {
		d.Notify(Notification{Text: m})
	}
	for _, w := range want {
		select {
		case got := <-s.ch:
			if got != w {
				t.Errorf("got %q, want %q", got, w)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("notificação não entregue")
		}
	}
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Run não parou")
	}
}

func TestDispatcherDropsWhenQueueIsFull(t *testing.T) {
	d := NewDispatcher(&fakeSender{}, 1)
	d.Notify(Notification{Text: "a"})
	d.Notify(Notification{Text: "b"}) // fila cheia: descartada, sem bloquear
	if len(d.ch) != 1 {
		t.Errorf("fila tem %d itens, want 1", len(d.ch))
	}
}

func TestDispatcherDrainsOnShutdown(t *testing.T) {
	s := &fakeSender{}
	d := NewDispatcher(s, 10)
	d.Notify(Notification{Text: "a"})
	d.Notify(Notification{Text: "b"})

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // já cancelado: Run deve esvaziar a fila e sair
	d.Run(ctx)

	if got := s.snapshot(); len(got) != 2 {
		t.Errorf("entregues = %v, want 2 mensagens", got)
	}
}
