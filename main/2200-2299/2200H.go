package main

import (
	"bufio"
	. "fmt"
	"io"
)

// https://github.com/EndlessCheng
func cf2200H(in io.Reader, _w io.Writer) {
	out := bufio.NewWriter(_w)
	defer out.Flush()

	var f func([]int) int
	f = func(a []int) int {
		if len(a) == 0 {
			return 0
		}

		x := a[0] % 6
		for _, v := range a {
			if v%6 != x {
				return -1
			}
		}

		g := [7][]int{}
		y := (6 - x) % 6
		for _, v := range a {
			for d := range 7 {
				if (v+y+d*6)%7 == 0 {
					g[d] = append(g[d], (v+y+d*6)/42)
				}
			}
		}

		ans := int(2e18)
		for d := range 7 {
			if ans > d*6+y {
				w := f(g[d])
				if w != -1 {
					ans = min(ans, w*42+d*6+y)
				}
			}
		}

		if ans < 2e18 {
			return ans
		}
		return -1
	}

	var T, n int
	for Fscan(in, &T); T > 0; T-- {
		Fscan(in, &n)
		a := make([]int, n)
		for i := range a {
			Fscan(in, &a[i])
		}
		Fprintln(out, f(a))
	}
}

//func main() { cf2200H(bufio.NewReader(os.Stdin), os.Stdout) }
