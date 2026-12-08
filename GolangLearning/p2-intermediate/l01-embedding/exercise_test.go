package embedding

import "testing"

func TestService(t *testing.T) {
	s := NewService("api")
	s.Run()
	if len(s.Lines) != 1 || s.Lines[0] != "api: running" {
		t.Errorf("Lines=%v", s.Lines) // gợi ý: Prefix của Logger = tên service
	}
}
