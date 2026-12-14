package gateway

import (
	"sync"
	"time"
)

const bucketTTL = 10 * time.Minute

type bucket struct {
	tokens float64
	last   time.Time
}

// Limiter é um token bucket por chave, em memória. Buckets ociosos são varridos
// no máximo uma vez por minuto, então o mapa não cresce sem limite
type Limiter struct {
	mu        sync.Mutex
	rate      float64 // tokens por segundo (deve ser > 0)
	burst     float64
	buckets   map[string]*bucket
	lastSweep time.Time
	now       func() time.Time
}

func NewLimiter(ratePerSecond float64, burst int) *Limiter {
	return &Limiter{
		rate: ratePerSecond, burst: float64(burst),
		buckets: make(map[string]*bucket), now: time.Now,
	}
}

// Allow consome um token da chave. Quando nega, devolve em quanto tempo haverá outro.
func (l *Limiter) Allow(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	l.sweep(now)

	b, ok := l.buckets[key]
	if !ok {
		b = &bucket{tokens: l.burst, last: now}
		l.buckets[key] = b
	}
	b.tokens = min(l.burst, b.tokens+now.Sub(b.last).Seconds()*l.rate)
	b.last = now

	if b.tokens < 1 {
		return false, time.Duration((1 - b.tokens) / l.rate * float64(time.Second))
	}
	b.tokens--
	return true, 0
}

func (l *Limiter) sweep(now time.Time) {
	if now.Sub(l.lastSweep) < time.Minute {
		return
	}
	l.lastSweep = now
	for k, b := range l.buckets {
		if now.Sub(b.last) > bucketTTL {
			delete(l.buckets, k)
		}
	}
}
