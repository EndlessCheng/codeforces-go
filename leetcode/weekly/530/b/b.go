package main

// https://space.bilibili.com/206214
const mod = 1_000_000_007

func countValidStrings(n, k int) int {
	return pow(26, k) * pow(25, n-k) % mod
}

func pow(x, n int) int {
	res := 1
	for ; n > 0; n /= 2 {
		if n%2 > 0 {
			res = res * x % mod
		}
		x = x * x % mod
	}
	return res
}
