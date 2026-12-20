package main

// https://space.bilibili.com/206214
func calculateScore(word, chars string, limits []int) (ans int) {
	cnt := [26]int{}
	for _, ch := range word {
		cnt[ch-'a']++
	}

	for i, limit := range limits {
		ans += min(cnt[chars[i]-'a'], limit)
	}
	return
}
