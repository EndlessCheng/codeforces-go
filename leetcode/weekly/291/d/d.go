package main

// github.com/EndlessCheng/codeforces-go
func appealSum1(s string) (ans int64) {
	last := [26]int{}
	for i := range last {
		last[i] = -1
	}
	n := len(s)
	for i, c := range s {
		c -= 'a'
		ans += int64(i-last[c]) * int64(n-i)
		last[c] = i
	}
	return
}

func appealSum(s string) (ans int64) {
	last := [26]int{}
	for i := range last {
		last[i] = -1
	}
	f := 0
	for i, ch := range s {
		ch -= 'a'
		f += i - last[ch]
		ans += int64(f)
		last[ch] = i
	}
	return
}
