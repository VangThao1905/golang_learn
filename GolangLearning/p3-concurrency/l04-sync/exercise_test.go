package syncs

import (
	"sync"
	"testing"
)

func TestSafeCounter(t *testing.T) {
	var c SafeCounter
	var wg sync.WaitGroup
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); c.Inc("k") }()
	}
	wg.Wait()
	if c.Get("k") != 1000 {
		t.Errorf("got %d", c.Get("k"))
	}
}

func TestCache(t *testing.T) {
	c := NewCache()
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(2)
		go func() { defer wg.Done(); c.Set("a", "1") }()
		go func() { defer wg.Done(); c.Get("a") }()
	}
	wg.Wait()
	if v, ok := c.Get("a"); !ok || v != "1" {
		t.Error("Cache sai")
	}
}
