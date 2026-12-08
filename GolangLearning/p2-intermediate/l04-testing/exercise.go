package testing101

import "strings"

// Slugify: "Hello,  World!" -> "hello-world". (Cố ý có bug: hãy tìm bằng test.)
func Slugify(s string) string {
	s = strings.ToLower(s)
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == ' ':
			b.WriteRune('-')
		}
	}
	return b.String()
}
