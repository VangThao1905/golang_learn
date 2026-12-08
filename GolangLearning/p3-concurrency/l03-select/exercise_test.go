package selects

import (
	"testing"
	"time"
)

func slow(d time.Duration, v string) func() string {
	return func() string { time.Sleep(d); return v }
}

func TestFirstResult(t *testing.T) {
	got, err := FirstResult(time.Second, slow(300*time.Millisecond, "slow"), slow(10*time.Millisecond, "fast"))
	if err != nil || got != "fast" {
		t.Errorf("got %q %v", got, err)
	}
	if _, err := FirstResult(50*time.Millisecond, slow(500*time.Millisecond, "x")); err != ErrTimeout {
		t.Errorf("cần ErrTimeout, got %v", err)
	}
}
