package main

import (
	. "fmt"
)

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
		if x > n {
			Println("!", 1+q97(1, x), x)
		} else if x > m {
			Println("!", x, 1+q97(x, 1))
		} else {
			d := q97(x, x)
			if q97(x, x-d) == 0 {
				Println("!", x, x-d)
			} else {
				Println("!", x-d, x)
			}
		}
	}
}

//func main() { cf1797C() }
