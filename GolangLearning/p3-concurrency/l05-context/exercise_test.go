package ctxs

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestSlowOp(t *testing.T) {
	if err := SlowOp(context.Background(), 10*time.Millisecond); err != nil {
		t.Error(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	start := time.Now()
	err := SlowOp(ctx, time.Second)
	if !errors.Is(err, context.DeadlineExceeded) || time.Since(start) > 200*time.Millisecond {
		t.Errorf("err=%v", err)
	}
}

func TestStream(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	ch := Stream(ctx)
	if <-ch != 0 || <-ch != 1 {
		t.Fatal("sai thứ tự")
	}
	cancel()
	select {
	case <-time.After(time.Second):
		t.Fatal("channel phải đóng sau cancel")
	default:
	}
	deadline := time.After(time.Second)
	for {
		select {
		case _, ok := <-ch:
			if !ok {
				return
			}
		case <-deadline:
			t.Fatal("channel không đóng")
		}
	}
}
