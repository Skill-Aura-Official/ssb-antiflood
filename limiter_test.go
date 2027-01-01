package antiflood

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func fixed(t *testing.T, n, c int) (*Limiter, *time.Time) {
	t.Helper()
	l, err := New(n, time.Second, c)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(0, 0)
	l.now = func() time.Time { return now }
	return l, &now
}
func check(t *testing.T, l *Limiter, r, m int64, want time.Duration, expected error) {
	t.Helper()
	if d, e := l.Allow(r, m); d != want || e != expected {
		t.Fatalf("got %s %v, want %s %v", d, e, want, expected)
	}
}
func TestWindow(t *testing.T) {
	l, now := fixed(t, 1, 2)
	check(t, l, -1, 2, 0, nil)
	*now = now.Add(time.Millisecond)
	check(t, l, -1, 2, 999*time.Millisecond, nil)
	*now = now.Add(999 * time.Millisecond)
	check(t, l, -1, 2, 0, nil)
}
func TestIsolation(t *testing.T) {
	l, _ := fixed(t, 1, 3)
	check(t, l, 1, 2, 0, nil)
	check(t, l, 2, 1, 0, nil)
	check(t, l, 1, 3, 0, nil)
	check(t, l, 1, 2, time.Second, nil)
}
func TestCapacity(t *testing.T) {
	l, now := fixed(t, 1, 1)
	check(t, l, 1, 2, 0, nil)
	check(t, l, 1, 3, 0, ErrCapacity)
	check(t, l, 1, 2, time.Second, nil)
	*now = now.Add(time.Second)
	check(t, l, 1, 3, 0, nil)
}
func TestInvalid(t *testing.T) {
	if _, e := New(0, time.Second, 1); e != ErrInvalid {
		t.Fatal(e)
	}
	if _, e := New(1, -1, 1); e != ErrInvalid {
		t.Fatal(e)
	}
	if _, e := New(1, time.Second, 0); e != ErrInvalid {
		t.Fatal(e)
	}
	check(t, &Limiter{}, 1, 1, 0, ErrInvalid)
	l, _ := fixed(t, 1, 1)
	check(t, l, 0, 2, 0, ErrInvalid)
	check(t, l, 1, -2, 0, ErrInvalid)
}
func TestConcurrent(t *testing.T) {
	l, _ := fixed(t, 5, 1)
	var count atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if d, e := l.Allow(1, 2); e == nil && d == 0 {
				count.Add(1)
			}
		}()
	}
	wg.Wait()
	if count.Load() != 5 {
		t.Fatalf("accepted %d", count.Load())
	}
}

func TestRenewalOrder(t *testing.T) {
	l, now := fixed(t, 1, 2)
	check(t, l, 1, 1, 0, nil)
	check(t, l, 1, 2, 0, nil)
	*now = now.Add(time.Second)
	check(t, l, 1, 1, 0, nil)
	check(t, l, 1, 3, 0, nil)
	check(t, l, 1, 1, time.Second, nil)
	if l.expiry.Len() != 2 {
		t.Fatal("stale slots")
	}
}
