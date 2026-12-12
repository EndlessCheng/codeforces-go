package main

import (
	. "fmt"
	"io"
	"slices"
)

// https://github.com/EndlessCheng
func cf377E(in io.Reader, out io.Writer) {
	var n, s int
	Fscan(in, &n, &s)
	v := make([]int, n)
	c := make([]int, n)
	p := make([]int, n)
	for i := range v {
		Fscan(in, &v[i], &c[i])
		p[i] = i
	}
	slices.SortFunc(p, func(i, j int) int { return c[i] - c[j] })

	f := make([]int, n)
	getV := func(s, i int) int {
		return max((s-f[i]+v[i]-1)/v[i], 0)
	}

	less := func(i, j, s int) bool {
		di, dj := getV(s, i), getV(s, j)
		if di != dj {
			return di > dj
		}
		return f[i]+di*v[i] <= f[j]+dj*v[j]
	}

	getK := func(i, j int) int {
		return (f[i] - f[j]) / (v[j] - v[i])
	}

	q := []int{}
	pre := 0
	ans := int(1e18)

	for _, i := range p {
		if v[i] <= pre {
			continue
		}
		pre = v[i]

		for len(q) > 1 && less(q[0], q[1], c[i]) {
			q = q[1:]
		}

		if len(q) > 0 {
			j := q[0]
			f[i] = f[j] - c[i] - getV(c[i], j)*(v[i]-v[j])
		}

		ans = min(ans, getV(s, i))

		for len(q) > 1 && getK(q[len(q)-2], q[len(q)-1]) >= getK(q[len(q)-1], i) {
			q = q[:len(q)-1]
		}
		q = append(q, i)
	}

	Fprint(out, ans)
}

//func main() { cf377E(bufio.NewReader(os.Stdin), os.Stdout) }
