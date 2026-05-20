package iteration

import "strings"

const repeatCount = 5

func Repeat(char string, count int) string {
	var repeated strings.Builder
	repeated.Grow(len(char) * count)
	for i := 0; i < count; i++ {
		repeated.WriteString(char)
	}
	return repeated.String()
}

func RepeatImproved(char string, count int) string {
	var b strings.Builder
	b.Grow(len(char) * count)
	b.WriteString(char)
	for b.Len() < b.Cap() {
		chunk := min(b.Cap()-b.Len(), b.Len())
		b.WriteString(b.String()[:chunk])
	}
	return b.String()
}
