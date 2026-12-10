package main

import (
	. "fmt"
	"sort"
)

// https://github.com/EndlessCheng
func cf2219B2() {
	p := [2003]any{}
	for i := range p {
		p[i] = i - 2
	}
	var T, n, uni int
	for Scan(&T); T > 0; T-- {
		Scan(&n)
		last := n * 2
		for i := range 3 {
			j := sort.Search(last, func(m int) bool {
				k := m + 1 + i
				Print("? ", k, " ")
				Println(p[3-i : m+4]...)
				Scan(&uni)
				return (k-uni)%2 > 0
			})
			p[2-i] = j + 1
			last = j - 1
		}
		Println("!", p[2], p[1], p[0])
	}
}

//func main() { cf2219B2() }
