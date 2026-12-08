package ctxs

import (
	"context"
	"time"
)

// SlowOp "làm việc" trong d; nếu ctx bị huỷ/hết hạn trước đó thì trả ctx.Err() ngay.
func SlowOp(ctx context.Context, d time.Duration) error { panic("TODO") }

// Stream phát 0,1,2,... tới khi ctx bị huỷ thì close channel và THOÁT goroutine.
func Stream(ctx context.Context) <-chan int { panic("TODO") }
