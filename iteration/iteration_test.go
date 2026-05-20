package iteration

import (
	"strings"
	"testing"
)

func TestRepeat(t *testing.T) {
	repeated := Repeat("a", 10)
	expected := "aaaaaaaaaa"

	if repeated != expected {
		t.Errorf("expected %q but got %q", expected, repeated)
	}
}

func BenchmarkRepeat(b *testing.B) {
	for b.Loop() {
		Repeat("a", 100)
	}
}

func BenchmarkStringsRepeat(b *testing.B) {
	for b.Loop() {
		strings.Repeat("b", 100)
	}
}

func BenchmarkRepeatImproved(b *testing.B) {
	for b.Loop() {
		RepeatImproved("c", 100)
	}
}
