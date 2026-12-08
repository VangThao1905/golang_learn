package selects

import (
	"errors"
	"time"
)

var ErrTimeout = errors.New("timeout")

// FirstResult chạy tất cả fns song song, trả kết quả đầu tiên về.
// Nếu quá timeout mà chưa có kết quả: trả ErrTimeout.
// Gợi ý: channel có buffer = len(fns) để goroutine chậm không bị kẹt mãi (leak).
func FirstResult(timeout time.Duration, fns ...func() string) (string, error) { panic("TODO") }
