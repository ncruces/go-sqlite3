//go:build !go1.28

package regexp

import "regexp"

func countMatches(re *regexp.Regexp, text []byte) int {
	return len(re.FindAll(text, -1))
}

func findMatchN(re *regexp.Regexp, text []byte, n int, submatch bool) []int {
	var all [][]int
	if submatch {
		all = re.FindAllSubmatchIndex(text, n)
	} else {
		all = re.FindAllIndex(text, n)
	}
	if n <= len(all) {
		return all[n-1]
	}
	return nil
}
