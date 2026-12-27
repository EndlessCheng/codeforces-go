package main

// https://space.bilibili.com/206214
func findPermutationDifference1(s, t string) (ans int64) {
	posS := [26][]int{}
	posT := [26][]int{}
	for i, ch := range s {
		posS[ch-'a'] = append(posS[ch-'a'], i)
		posT[t[i]-'a'] = append(posT[t[i]-'a'], i)
	}

	for i := range 26 {
		for j, p := range posS[i] {
			ans += int64(abs(p - posT[i][j]))
		}
	}

	return
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func findPermutationDifference(s, t string) (ans int64) {
	d := [26]int{}
	sumD := 0
	for i, ch := range s {
		if d[ch-'a'] < 0 {
			sumD--
		} else {
			sumD++
		}
		d[ch-'a']++

		d[t[i]-'a']--
		if d[t[i]-'a'] < 0 {
			sumD++
		} else {
			sumD--
		}

		ans += int64(sumD)
	}
	return
}
