package patterns

import (
	"reflect"
	"sync/atomic"
	"testing"
	"time"
)

func TestWorkerPool(t *testing.T) {
	var cur, peak int32
	f := func(x int) int {
		c := atomic.AddInt32(&cur, 1)
		for {
			p := atomic.LoadInt32(&peak)
			if c <= p || atomic.CompareAndSwapInt32(&peak, p, c) {
				break
			}
		}
		time.Sleep(10 * time.Millisecond)
		atomic.AddInt32(&cur, -1)
		return x * 2
	}
	jobs := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	got := WorkerPool(3, jobs, f)
	if !reflect.DeepEqual(got, []int{2, 4, 6, 8, 10, 12, 14, 16, 18, 20}) {
		t.Errorf("got %v", got)
	}
	if peak > 3 || peak < 2 {
		t.Errorf("peak=%d, cần <= 3 worker đồng thời", peak)
	}
}
