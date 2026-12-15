package main

import . "fmt"

// https://github.com/EndlessCheng
func q35(op string, k int) (d int) {
	Println("?", op, k)
	Scan(&d)
	return
}

func cf2135B() {
	var T, n, x, y int
	for Scan(&T); T > 0; T-- {
		Scan(&n)
		mx1 := int(-2e9)
		mx2 := int(-2e9)
		for range n {
			Scan(&x, &y)
			mx1 = max(mx1, x+y)
			mx2 = max(mx2, y-x)
		}

		q35("R", 1e9)
		q35("R", 1e9)
		q35("U", 1e9)
		d := q35("U", 1e9)

		q35("L", 1e9)
		q35("L", 1e9)
		q35("L", 1e9)
		e := q35("L", 1e9)

		// x0+y0 = d + mx1 - 4e9
		// y0-x0 = e + mx2 - 4e9
		x = (d + mx1 - e - mx2) / 2
		y = d + mx1 - 4e9 - x
		Println("!", x, y)
	}
}

//func main() { cf2135B() }
