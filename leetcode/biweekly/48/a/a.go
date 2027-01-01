package main

import "unicode"

// https://space.bilibili.com/206214
func secondHighest(s string) int {
	mx, mx2 := '/', '/'
	for _, ch := range s {
		if unicode.IsDigit(ch) {
			if ch > mx {
				mx2 = mx
				mx = ch
			} else if ch < mx && ch > mx2 {
				mx2 = ch
			}
		}
	}
	return int(mx2 - '0')
}
