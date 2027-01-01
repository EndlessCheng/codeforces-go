package main

import (
	"bufio"
	. "fmt"
	"io"
)

// https://github.com/EndlessCheng
func cf1738G(in io.Reader, _w io.Writer) {
	out := bufio.NewWriter(_w)
	defer out.Flush()
	var T, n, k int
o:
	for Fscan(in, &T); T > 0; T-- {
		Fscan(in, &n, &k)
		m := n - k + 1
		a := make([]string, n+1)
		ans := make([][]byte, n+1)
		for i := 1; i <= n; i++ {
			Fscan(in, &a[i])
			a[i] = " " + a[i]
			ans[i] = make([]byte, n+1)
			for j := 1; j <= n; j++ {
				ans[i][j] = '1'
			}
		}

		f := make([][]int, n+1)
		for i := range f {
			f[i] = make([]int, n+1)
		}
		for i := 1; i <= m; i++ {
			for j := 1; j <= m; j++ {
				f[i][j] = max(f[i-1][j], f[i][j-1])
				for max(i, j)+f[i][j] <= n && a[i+f[i][j]][j+f[i][j]] == '0' {
					f[i][j]++
				}
				v := f[i][j]
				if max(i, j)+v > n {
					Fprintln(out, "NO")
					continue o
				}
				ans[i+v][j+v] = '0'
			}
		}

		Fprintln(out, "YES")
		for i := 1; i <= n; i++ {
			Fprintf(out, "%s\n", ans[i][1:])
		}
	}
}

//func main() { cf1738G(bufio.NewReader(os.Stdin), os.Stdout) }
