package main

import (
	. "fmt"
	"io"
)

// https://github.com/EndlessCheng
func cf1623E(in io.Reader, out io.Writer) {
	var n, k int
	var s string
	Fscan(in, &n, &k, &s)
	s = " " + s

	l := make([]int, n+1)
	r := make([]int, n+1)
	for i := 1; i <= n; i++ {
		Fscan(in, &l[i], &r[i])
	}

	inorder := make([]int, 0, n)
	var dfs func(int)
	dfs = func(x int) {
		if x == 0 {
			return
		}
		dfs(l[x])
		inorder = append(inorder, x)
		dfs(r[x])
	}
	dfs(1)

	ok := make([]bool, n+1)
	vals := s[inorder[len(inorder)-1]]
	for i := len(inorder) - 2; i >= 0; i-- {
		x := inorder[i]
		if s[x] != s[inorder[i+1]] {
			vals = s[inorder[i+1]]
		}
		ok[x] = s[x] < vals
	}

	f := make([]bool, n+1)
	var solve func(int, int)
	solve = func(x, e int) {
		if x == 0 || e > k {
			return
		}
		solve(l[x], e+1)
		if f[l[x]] {
			f[x] = true
		} else if ok[x] {
			f[x] = true
			k -= e
		}
		if f[x] {
			solve(r[x], 1)
		}
	}
	solve(1, 1)

	ans := []byte{}
	for _, x := range inorder {
		ans = append(ans, s[x])
		if f[x] {
			ans = append(ans, s[x])
		}
	}
	Fprintf(out, "%s", ans)
}

//func main() { cf1623E(bufio.NewReader(os.Stdin), os.Stdout) }
