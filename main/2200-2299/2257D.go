package main

import (
	"bufio"
	. "fmt"
	"io"
	"slices"
	"sort"
)

// https://github.com/EndlessCheng
func cf2257D(in io.Reader, _w io.Writer) {
	out := bufio.NewWriter(_w)
	defer out.Flush()
	var T, s, q, x, y int
	for Fscan(in, &T); T > 0; T-- {
		Fscan(in, &s, &q)
		ds := []int{}
		t := []int{}
		for d := 1; d*d <= s; d++ {
			if s%d == 0 {
				ds = append(ds, d)
				if d*d < s {
					t = append(t, s/d)
				}
			}
		}
		slices.Reverse(t)
		ds = append(ds, t...)

		sum := make([]int, len(ds)+1)
		pre := 0
		for i, d := range ds {
			sum[i+1] = sum[i] + s/d*(d-pre)
			pre = d
		}

		for range q {
			Fscan(in, &x, &y)
			i := sort.SearchInts(ds, s/y+1)
			j := sort.SearchInts(ds, x+1)
			if j < i {
				Fprintln(out, x*y)
				continue
			}
			ans := ds[i-1]*y + sum[j] - sum[i]
			if j < len(ds) {
				ans += s / ds[j] * (x - ds[j-1])
			}
			Fprintln(out, ans)
		}
	}
}

//func main() { cf2257D(bufio.NewReader(os.Stdin), os.Stdout) }
