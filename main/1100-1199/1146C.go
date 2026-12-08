package main

import (
	"bufio"
	. "fmt"
	"os"
)

// https://github.com/EndlessCheng
func cf1146C() {
	out := bufio.NewWriter(os.Stdout)
	var T, n int
	q := func(v, l, r int) (d int) {
		sz := r - l + 1
		if l == 1 {
			sz--
		}
		Fprint(out, 1, sz, v)
		for i := l; i <= r; i++ {
			if i != v {
				Fprint(out, " ", i)
			}
		}
		Fprintln(out)
		out.Flush()
		Scan(&d)
		return
	}
	for Scan(&T); T > 0; T-- {
		Scan(&n)
		d := q(1, 2, n)
		l, r := 1, n
		for l+1 < r {
			m := (l + r) / 2
			if q(1, 2, m) == d {
				r = m
			} else {
				l = m
			}
		}
		Fprintln(out, -1, q(r, 1, n))
		out.Flush()
	}
}

//func main() { cf1146C() }
