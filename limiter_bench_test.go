package antiflood

import (
	"fmt"
	"testing"
	"time"
)

func BenchmarkAllowAtCapacity(b *testing.B) {
	for _, capacity := range []int{16, 4096} {
		for _, tc := range []struct {
			name   string
			member int64
			delay  time.Duration
			err    error
		}{
			{"existing", 1, time.Second, nil},
			{"unseen", int64(capacity + 1), 0, ErrCapacity},
		} {
			b.Run(fmt.Sprintf("%s/%d", tc.name, capacity), func(b *testing.B) {
				limiter, err := New(1, time.Second, capacity)
				if err != nil {
					b.Fatal(err)
				}
				now := time.Unix(0, 0)
				limiter.now = func() time.Time { return now }
				for member := 1; member <= capacity; member++ {
					if delay, err := limiter.Allow(1, int64(member)); err != nil || delay != 0 {
						b.Fatalf("populate member %d: delay %v, err %v", member, delay, err)
					}
				}
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					if delay, err := limiter.Allow(1, tc.member); delay != tc.delay || err != tc.err {
						b.Fatalf("Allow returned (%v, %v), want (%v, %v)", delay, err, tc.delay, tc.err)
					}
				}
				b.StopTimer()
				for member := 1; member <= capacity; member++ {
					if delay, err := limiter.Allow(1, int64(member)); err != nil || delay != time.Second {
						b.Fatalf("live member %d: delay %v, err %v", member, delay, err)
					}
				}
			})
		}
	}
}
