package control

import (
	"reflect"
	"testing"
)

func TestFizzBuzz(t *testing.T) {
	want := []string{"1", "2", "Fizz", "4", "Buzz", "Fizz", "7", "8", "Fizz", "Buzz", "11", "Fizz", "13", "14", "FizzBuzz"}
	if got := FizzBuzz(15); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", got)
	}
}

func TestWordCount(t *testing.T) {
	got := WordCount("Go go  GO is fun")
	want := map[string]int{"go": 3, "is": 1, "fun": 1}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", got)
	}
}
