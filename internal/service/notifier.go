package service

import (
	"context"
	"log/slog"
	"time"
)

type Notification struct{ Text string }

// Notifier nunca bloqueia quem notifica.
type Notifier interface {
	Notify(n Notification)
}

type Sender interface {
	Send(ctx context.Context, text string) error
}

// NopNotifier é usado quando o Telegram está desligado.
type NopNotifier struct{}

func (NopNotifier) Notify(Notification) {}

// Dispatcher entrega as notificações numa goroutine própria, por um canal com buffer.
type Dispatcher struct {
	ch     chan Notification
	sender Sender
}

func NewDispatcher(sender Sender, buffer int) *Dispatcher {
	return &Dispatcher{ch: make(chan Notification, buffer), sender: sender}
}

func (d *Dispatcher) Notify(n Notification) {
	select {
	case d.ch <- n:
	default:
		slog.Warn("notification dropped: queue is full")
	}
}

// Run bloqueia até o ctx ser cancelado e, ao sair, entrega o que ainda estiver na fila.
func (d *Dispatcher) Run(ctx context.Context) {
	for {
		select {
		case n := <-d.ch:
			d.deliver(ctx, n)
		case <-ctx.Done():
			d.drain()
			return
		}
	}
}

func (d *Dispatcher) deliver(ctx context.Context, n Notification) {
	sendCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := d.sender.Send(sendCtx, n.Text); err != nil {
		slog.Warn("notification failed", "err", err)
	}
}

func (d *Dispatcher) drain() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for {
		select {
		case n := <-d.ch:
			d.deliver(ctx, n)
		default:
			return
		}
	}
}
