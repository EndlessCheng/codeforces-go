package main

import (
	"bufio"
	. "fmt"
	"io"
)

// https://github.com/EndlessCheng
func cf2107F2(in io.Reader, _w io.Writer) {
	out := bufio.NewWriter(_w)
	defer out.Flush()
	type data struct{ x, id, cnt int }
	var T, n int
	for Fscan(in, &T); T > 0; T-- {
		Fscan(in, &n)
		a := make([]int, n+1)
		for i := 1; i <= n; i++ {
			Fscan(in, &a[i])
		}

		p := make([]data, n+1)
		m := 0
		for i := 1; i <= n; i++ {
			for m > 0 && p[m].x > a[i] {
				m--
			}
			if m == 0 {
				m = 1
				p[1] = data{a[i], i, 1}
			} else if p[m].x+1 == a[i] {
				m++
				p[m] = data{a[i], i, 1}
			} else if p[m].x == a[i] {
				p[m].cnt++
				p[m].id = i
			}

			ans := (p[m].x + 2) * (i - p[m].id)
			for j := m; j >= 1; j-- {
				v := (p[j].x + 2) * (i - p[j].id)
				if v < ans {
					ans = v
					m = min(m, j+3)
				}
				ans += (p[j].id-p[j-1].id)*(p[j].x+1) - p[j].cnt
			}
			Fprint(out, ans, " ")
		}
		Fprintln(out)
	}
}

//func main() { cf2107F2(bufio.NewReader(os.Stdin), os.Stdout) }
