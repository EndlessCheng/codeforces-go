package main

import (
	"bufio"
	. "fmt"
	"io"
)

// https://github.com/EndlessCheng
func cf1452G(in io.Reader, _w io.Writer) {
	out := bufio.NewWriter(_w)
	defer out.Flush()
	var n, q int
	Fscan(in, &n)
	g := make([][]int, n+1)
	for i := 2; i <= n; i++ {
		var x, y int
		Fscan(in, &x, &y)
		g[x] = append(g[x], y)
		g[y] = append(g[y], x)
	}

	dis := make([]int, n+1)
	for i := 1; i <= n; i++ {
		dis[i] = -1
	}
	Fscan(in, &q)
	st := []int{}
	for range q {
		var x int
		Fscan(in, &x)
		st = append(st, x)
		dis[x] = 0
	}

	t := make([][]int, n+1)
	for i := 0; i < len(st); i++ {
		x := st[i]
		t[dis[x]] = append(t[dis[x]], x)
		for _, y := range g[x] {
			if dis[y] < 0 {
				dis[y] = dis[x] + 1
				st = append(st, y)
			}
		}
	}

	now := make([]int, n+1)
	ans := make([]int, n+1)
	for k := n; k >= 1; k-- {
		if len(t[k]) == 0 {
			continue
		}
		st = st[:0]
		for _, x := range t[k] {
			if now[x] < k {
				if ans[x] == 0 {
					ans[x] = k
				}
				now[x] = k
				st = append(st, x)
			}
		}

		for i := 0; i < len(st); i++ {
			x := st[i]
			res := now[x] - 1
			for _, y := range g[x] {
				if now[y] < res {
					if ans[y] == 0 {
						ans[y] = k
					}
					now[y] = res
					st = append(st, y)
				}
			}
		}
	}

	for _, v := range ans[1:] {
		Fprint(out, v, " ")
	}
}

//func main() { cf1452G(bufio.NewReader(os.Stdin), os.Stdout) }
