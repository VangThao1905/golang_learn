package generics

import (
	"reflect"
	"strconv"
	"testing"
)

func TestFuncs(t *testing.T) {
	got := Map([]int{1, 2}, strconv.Itoa)
	if !reflect.DeepEqual(got, []string{"1", "2"}) {
		t.Error("Map sai")
	}
	ev := Filter([]int{1, 2, 3, 4}, func(n int) bool { return n%2 == 0 })
	if !reflect.DeepEqual(ev, []int{2, 4}) {
		t.Error("Filter sai")
	}
	if Reduce([]int{1, 2, 3}, 0, func(a, n int) int { return a + n }) != 6 {
		t.Error("Reduce sai")
	}
}

func TestSet(t *testing.T) {
	s := NewSet[string]()
	s.Add("a")
	s.Add("a")
	s.Add("b")
	if s.Len() != 2 || !s.Has("a") || s.Has("z") {
		t.Error("Set sai")
	}
}
