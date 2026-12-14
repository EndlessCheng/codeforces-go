package main

import . "fmt"

// https://github.com/EndlessCheng
func q97(r, c int) (d int) {
	Println("?", r, c)
	Scan(&d)
	return
}

func cf1797C() {
	var T, n, m int
	for Scan(&T); T > 0; T-- {
		Scan(&n, &m)
		x := 1 + q97(1, 1)
		r := 1 + q97(1, min(x, m))
		c := 1 + q97(min(x, n), 1)
		Println("!", r, c)
	}
}

//func main() { cf1797C() }
