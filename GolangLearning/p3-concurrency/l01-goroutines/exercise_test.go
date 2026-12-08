package goroutines

import (
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestFetchAll(t *testing.T) {
	fetch := func(u string) (string, error) {
		time.Sleep(100 * time.Millisecond)
		if u == "bad" {
			return "", errors.New("x")
		}
		return "ok:" + u, nil
	}
	start := time.Now()
	got := FetchAll([]string{"a", "bad", "c", "d", "e"}, fetch)
	if !reflect.DeepEqual(got, []string{"ok:a", "ERR", "ok:c", "ok:d", "ok:e"}) {
		t.Errorf("got %v", got)
	}
	if time.Since(start) > 300*time.Millisecond {
		t.Error("chưa chạy song song")
	}
}
