package main

const mx = 8
var c [mx][mx]int

func init() {
	for i := 0; i < mx; i++ {
		c[i][0], c[i][i] = 1, 1
		for j := 1; j < i; j++ {
			c[i][j] = c[i-1][j-1] + c[i-1][j] // 预处理组合数
		}
	}
}

func numTilePossibilities(tiles string) (ans int) {
	counts := map[rune]int{}
	for _, ch := range tiles {
		counts[ch]++ // 统计每个字母的出现次数
	}
	f := make([]int, len(tiles)+1)
	f[0] = 1 // 构造空序列的方案数
	n := 0
	for _, cnt := range counts { // 枚举第 i 种字母
		n += cnt // 常数优化：相比从 tiles.length() 开始要更快
		for j := n; j > 0; j-- { // 枚举序列长度 j
			// 枚举第 i 种字母选了 k 个，注意 k=0 时的方案数已经在 f[j] 中了
			for k := 1; k <= j && k <= cnt; k++ {
				f[j] += f[j-k] * c[j][k]
			}
		}
	}
	for _, x := range f[1:] {
		ans += x
	}
	return
}
