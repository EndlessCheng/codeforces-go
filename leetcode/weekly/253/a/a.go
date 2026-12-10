package main

// github.com/EndlessCheng/codeforces-go
func isPrefixString(s string, words []string) bool {
	sum := 0
	for _, word := range words {
		sum += len(word)
		if sum > len(s) || word != s[sum-len(word):sum] {
			return false
		}
		if sum == len(s) {
			return true
		}
	}
	return false
}
