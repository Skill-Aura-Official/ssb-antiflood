// Package antiflood limits events per room and member in a single process.
package antiflood

import (
	"container/list"
	"errors"
	"sync"
	"time"
)

type key struct{ room, member int64 }
type bucket struct {
	next  time.Time
	count int
	order *list.Element
}

type Limiter struct {
	mu            sync.Mutex
	now           func() time.Time
	window        time.Duration
	max, capacity int
	users         map[key]bucket
	expiry        list.List
}

var ErrCapacity = errors.New("no free limiter slots")
var ErrInvalid = errors.New("invalid configuration or identity")

// New creates a fixed-window limiter. The first event opens the window.
func New(max int, window time.Duration, capacity int) (*Limiter, error) {
	if max < 1 || window <= 0 || capacity < 1 {
		return nil, ErrInvalid
	}
	return &Limiter{now: time.Now, window: window, max: max, capacity: capacity, users: make(map[key]bucket)}, nil
}

// Allow returns zero on success or the remaining delay on rate limit.
// Check err first. Capacity errors must not be treated as accepted events.
func (l *Limiter) Allow(room, member int64) (time.Duration, error) {
	if room == 0 || member <= 0 || l == nil || l.now == nil {
		return 0, ErrInvalid
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	k := key{room, member}
	b, ok := l.users[k]
	// Equal window lengths keep expiration order identical to insertion order.
	// Reuse at most one expired slot, even when many entries have expired.
	if !ok && len(l.users) >= l.capacity {
		oldest := l.expiry.Front()
		id := oldest.Value.(key)
		if l.users[id].next.After(now) {
			return 0, ErrCapacity
		}
		delete(l.users, id)
		l.expiry.Remove(oldest)
	}
	if !ok || !b.next.After(now) {
		if ok {
			l.expiry.Remove(b.order)
		}
		b = bucket{next: now.Add(l.window), order: l.expiry.PushBack(k)}
	}
	if b.count >= l.max {
		return b.next.Sub(now), nil
	}
	b.count++
	l.users[k] = b
	return 0, nil
}
