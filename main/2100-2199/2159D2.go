package main

import (
	"bufio"
	. "fmt"
	"io"
	"sort"
)

// https://github.com/EndlessCheng
func cf2159D2(in io.Reader, _w io.Writer) {
	out := bufio.NewWriter(_w)
	defer out.Flush()
	var T, n int
	for Fscan(in, &T); T > 0; T-- {
		Fscan(in, &n)
		a := make([]int, n+1)
		for i := 1; i <= n; i++ {
			Fscan(in, &a[i])
		}

		w := make([]int, n+1)
		st := make([]int, n+1)
		b := make([]int, n+1)
		c := make([]int, n+1)
		f := make([]int, 135)
		ans := 0
		m := 0
		for i := 1; i <= n; i++ {
			for m > 0 && a[st[m]] >= a[i] {
				m--
			}
			m++
			st[m] = i
			w[m] = a[i]

			b[m] = sort.Search(m+1, func(j int) bool { return w[j] >= (a[i]+1)/2 })
			c[m] = sort.Search(m+1, func(j int) bool { return w[j] >= (a[i]+2)/3 })

			for j := range f {
				f[j] = 1e18
			}
			f[0] = m

			for x := 0; f[x] != 0; x++ {
				ans += st[f[x]]
				f[x+1] = min(f[x+1], f[x]-1)
				f[x+2] = min(f[x+2], b[f[x]]-1)
				f[x+3] = min(f[x+3], c[f[x]]-1)
			}
		}

		Fprintln(out, ans)
	}
}

//func main() { cf2159D2(bufio.NewReader(os.Stdin), os.Stdout) }
