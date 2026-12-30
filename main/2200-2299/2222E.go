package main

import . "fmt"

// https://github.com/EndlessCheng
func q22(op string, x int) (sz int) {
	Println(op, x)
	Scan(&sz)
	return
}

func cf2222E() {
	var T, n, k int
	for Scan(&T); T > 0; T-- {
		Scan(&n)
		Println(0)
		ans := 0
		if q22("I", 0) == 1 {
			sz := 1
			for i := range n {
				if q22("I", 1<<i) > sz {
					ans |= 1 << i
					sz++
				}
			}
			k = 1
		} else {
			for i := n - 1; i >= 0; i-- {
				ans |= q22("Q", ans|1<<i) << i
			}
			lb := ans & -ans
			if lb < ans {
				k = q22("I", lb)
			} else {
				x := ans | (ans + 1)
				q22("I", x)
				k = 3 - q22("Q", x)
			}
		}
		Println("A", k, ans)
	}
}

//func main() { cf2222E() }
