package main

import (
	"bufio"
	. "fmt"
	"io"
)

// https://github.com/EndlessCheng
func cf1917E(in io.Reader, _w io.Writer) {
	out := bufio.NewWriter(_w)
	defer out.Flush()
	var t, n, k int
	for Fscan(in, &t); t > 0; t-- {
		Fscan(in, &n, &k)
		if k&1 != 0 || n > 2 && (k == 2 || k == n*n-2) {
			Fprintln(out, "No")
			continue
		}

		Fprintln(out, "Yes")
		a := make([][]int, n)
		for i := range a {
			a[i] = make([]int, n)
		}

		if k == 2 {
			Fprintln(out, "1 0")
			Fprintln(out, "1 0")
			continue
		}

		if k&2 != 0 {
			a[0][1] = 1
			a[1][0] = 1
			a[0][2] = 1
			a[2][0] = 1
			a[1][2] = 1
			a[2][1] = 1
			k -= 6
		}

		for i := 0; i < n && k > 0; i += 2 {
			for j := 0; j < n && k > 0; j += 2 {
				if a[i][j]+a[i+1][j]+a[i][j+1]+a[i+1][j+1] == 0 {
					a[i][j] = 1
					a[i+1][j] = 1
					a[i][j+1] = 1
					a[i+1][j+1] = 1
					k -= 4
				}
			}
		}

		for _, row := range a {
			for _, v := range row {
				Fprint(out, v, " ")
			}
			Fprintln(out)
		}
	}
}

//func main() { cf1917E(bufio.NewReader(os.Stdin), os.Stdout) }
