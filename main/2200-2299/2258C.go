package main

import . "fmt"

// https://github.com/EndlessCheng
func q58(x, y, d int) (ok bool) {
	Println("?", x, y, d)
	Scan(&ok)
	return
}

func cf2258C() {
	var T, n, end int
	for Scan(&T); T > 0; T-- {
		Scan(&n)
		x, d := 1, 0
		f := func() {
			for i := 2; i <= n; i++ {
				for q58(x, i, d+1) {
					d++
					end = i
				}
			}
		}
		f()
		x = end
		end = 1
		f()
		Println("!", x, end, d)
	}
}

//func main() { cf2258C() }
