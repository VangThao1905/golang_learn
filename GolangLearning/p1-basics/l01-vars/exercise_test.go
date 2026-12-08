package vars

import "testing"

func TestTemp(t *testing.T) {
	if got := CtoF(100); got != 212 {
		t.Errorf("CtoF(100)=%v", got)
	}
	if got := FtoC(32); got != 0 {
		t.Errorf("FtoC(32)=%v", got)
	}
	if got := FtoC(212); got != 100 {
		t.Errorf("FtoC(212)=%v", got)
	}
	if got := FtoC(CtoF(37)); got < 36.999 || got > 37.001 {
		t.Errorf("round trip 37 -> %v", got)
	}
}

func TestWeekday(t *testing.T) {
	// Sau khi khai báo hằng bằng iota, đổi 2 dòng dưới cho dùng hằng của bạn.
	if Weekday(0).String() != "Sunday" || Weekday(6).String() != "Saturday" {
		t.Error("Weekday.String sai")
	}
}
