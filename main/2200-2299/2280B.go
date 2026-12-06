package main

import . "fmt"

// https://github.com/EndlessCheng
func q80(r int) (c int) {
	Println("? 1", r)
	Scan(&c)
	return
}

func cf2280B() {
	var T, n int
	for Scan(&T); T > 0; T-- {
		Scan(&n)
		c := q80(n)
		if c == 0 || c == n || q80(c) == c {
			Println("! NO")
		} else {
			Println("! YES")
		}
	}
}

//func main() { cf2280B() }
