package main

import (
	. "fmt"
	"sort"
)

// https://github.com/EndlessCheng
func cf1146C() {
	var T, n int
	q := func(v, l, r int) (d int) {
		b := []any{}
		for i := l; i <= r; i++ {
			if i != v {
				b = append(b, i)
			}
		}
		Println(append([]any{1, len(b), v}, b...)...)
		Scan(&d)
		return
	}
	for Scan(&T); T > 0; T-- {
		Scan(&n)
		d := q(1, 2, n)
		x := 2 + sort.Search(n-2, func(m int) bool { return q(1, 2, m+2) == d })
		Println(-1, q(x, 1, n))
	}
}

//func main() { cf1146C() }
