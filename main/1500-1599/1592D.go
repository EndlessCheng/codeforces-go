package main

import (
	. "fmt"
	"sort"
)

// https://github.com/EndlessCheng
func cf1592D() {
	var n, x, y, mx, t int
	Scan(&n)
	g := make([][]int, n+1)
	for range n - 1 {
		Scan(&x, &y)
		g[x] = append(g[x], y)
		g[y] = append(g[y], x)
	}

	a := make([]any, 2, n+2)
	pa := make([]int, n+1)
	var dfs func(int, int)
	dfs = func(x, fa int) {
		a = append(a, x)
		pa[x] = fa
		for _, y := range g[x] {
			if y != fa {
				dfs(y, x)
			}
		}
	}
	dfs(1, 0)

	a[0] = "?"
	a[1] = n
	Println(a...)
	Scan(&mx)

	i := sort.Search(n-2, func(i int) bool {
		a[1] = i + 2
		Println(a[:i+4]...)
		Scan(&t)
		return t == mx
	})
	x = a[i+3].(int)
	Println("!", x, pa[x])
}

//func main() { cf1592D() }
