package main

import . "fmt"

// https://github.com/EndlessCheng
func cf2155D() {
	var T, n, r int
	for Scan(&T); T > 0; T-- {
		Scan(&n)
	o:
		for d := 1; ; d++ {
			for i := range n {
				Println(i+1, (i+d)%n+1)
				Scan(&r)
				if r > 0 {
					break o
				}
			}
		}
	}
}

//func main() { cf2155D() }
