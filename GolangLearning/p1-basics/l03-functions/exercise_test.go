package functions

import (
	"reflect"
	"testing"
)

func TestDivide(t *testing.T) {
	if v, err := Divide(6, 3); err != nil || v != 2 {
		t.Errorf("got %v %v", v, err)
	}
	if _, err := Divide(1, 0); err == nil {
		t.Error("cần lỗi khi chia 0")
	}
}

func TestSum(t *testing.T) {
	if Sum() != 0 || Sum(1, 2, 3) != 6 {
		t.Error("Sum sai")
	}
	xs := []int{4, 5}
	if Sum(xs...) != 9 {
		t.Error("Sum(xs...) sai")
	}
}

func TestCounter(t *testing.T) {
	a, b := Counter(), Counter()
	a()
	a()
	if a() != 3 || b() != 1 {
		t.Error("mỗi Counter phải có state riêng")
	}
}

func TestTrace(t *testing.T) {
	var log []string
	Trace(&log, func() { log = append(log, "body") })
	if !reflect.DeepEqual(log, []string{"enter", "body", "exit"}) {
		t.Errorf("got %v", log)
	}
}
