package main

// https://space.bilibili.com/206214/dynamic
func matchReplacement(s, sub string, mappings [][]byte) bool {
	canReplace := ['z' + 1]['z' + 1]bool{}
	for _, p := range mappings {
		canReplace[p[0]][p[1]] = true
	}

	// 枚举 s 的长为 len(sub) 的子串
next:
	for i := len(sub); i <= len(s); i++ {
		for j, ch := range s[i-len(sub) : i] {
			// 如果 sub[j] 不是 ch，看能否通过 mappings 变成 ch
			if sub[j] != byte(ch) && !canReplace[sub[j]][ch] {
				continue next
			}
		}
		return true
	}
	return false
}
