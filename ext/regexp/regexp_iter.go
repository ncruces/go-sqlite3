//go:build go1.28

package regexp

import (
	"iter"
	"regexp"
)

func countMatches(re *regexp.Regexp, text []byte) (n int) {
	for range re.All(text) {
		n++
	}
	return n
}

func findMatchN(re *regexp.Regexp, text []byte, n int, submatch bool) []int {
	var seq iter.Seq[[]int]
	if submatch {
		seq = re.AllSubmatchIndex(text)
	} else {
		seq = re.AllIndex(text)
	}
	for loc := range seq {
		if n--; n <= 0 {
			return loc
		}
	}
	return nil
}
