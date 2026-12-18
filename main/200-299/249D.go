package main

import (
	"cmp"
	. "fmt"
	"io"
	"slices"
	"sort"
)

// https://github.com/EndlessCheng
func cf249D(in io.Reader, out io.Writer) {
	var n, a, b, c, d int
	Fscanf(in, "%d\n%d/%d %d/%d", &n, &a, &b, &c, &d)
	type pair struct{ x, y int }
	ps := []pair{}
	for range n {
		var x, y int
		Fscan(in, &x, &y)
		v := pair{c*x - y*d, b*y - a*x}
		if v.y <= 0 || v.x <= 0 {
			continue
		}
		ps = append(ps, v)
	}
	slices.SortFunc(ps, func(a, b pair) int { return cmp.Or(a.x-b.x, b.y-a.y) })

	ys := []int{}
	for _, v := range ps {
		if len(ys) == 0 || v.y > ys[len(ys)-1] {
			ys = append(ys, v.y)
		} else {
			ys[sort.SearchInts(ys, v.y)] = v.y
		}
	}
	Fprint(out, len(ys))
}

//func main() { cf249D(bufio.NewReader(os.Stdin), os.Stdout) }
