package main

import "unicode"

// github.com/EndlessCheng/codeforces-go
func possiblyEquals(s1, s2 string) bool {
	const bias = 999
	const mx = bias*2 + 1
	n, m := len(s1), len(s2)
	vis := make([][][mx]bool, n+1)
	for i := range vis {
		vis[i] = make([][mx]bool, m+1)
	}

	var dfs func(int, int, int) bool
	dfs = func(i, j, d int) bool {
		if i == n && j == m {
			return d == 0
		}
		if vis[i][j][d+bias] {
			// 之前访问 (i,j,d) 的时候没有返回 true，那么重复递归也不会返回 true
			return false
		}
		vis[i][j][d+bias] = true

		// 展开 s1 的数字
		if i < n && unicode.IsDigit(rune(s1[i])) {
			x := 0
			for k := i; k < n && unicode.IsDigit(rune(s1[k])); k++ {
				x = x*10 + int(s1[k]-'0')
				if dfs(k+1, j, d+x) {
					return true
				}
			}
			return false // 所有展开方式都无法匹配
		}

		// 展开 s2 的数字
		if j < m && unicode.IsDigit(rune(s2[j])) {
			x := 0
			for k := j; k < m && unicode.IsDigit(rune(s2[k])); k++ {
				x = x*10 + int(s2[k]-'0')
				if dfs(i, k+1, d-x) {
					return true
				}
			}
			return false // 所有展开方式都无法匹配
		}

		// 现在 s1[i] 和 s2[j] 都是字母
		if d < 0 { // s2 的一个问号与字母 s1[i] 匹配
			return i < n && dfs(i+1, j, d+1)
		}
		if d > 0 { // s1 的一个问号与字母 s2[j] 匹配
			return j < m && dfs(i, j+1, d-1)
		}
		// 如果一个是字母另一个下标越界，或者两个字母不相等，那么匹配失败，否则继续匹配
		return i < n && j < m && s1[i] == s2[j] && dfs(i+1, j+1, 0)
	}

	return dfs(0, 0, 0)
}
