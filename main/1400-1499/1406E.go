package main

import . "fmt"

// https://github.com/EndlessCheng
func q06(op string, v int) (c int) {
	Println(op, v)
	Scan(&c)
	return
}

func cf1406E() {
	var n int
	Scan(&n)
	np := make([]bool, n+1)
	ans := 1
	i := 2
	for ; i*i <= n; i++ {
		if np[i] {
			continue
		}
		q06("B", i)
		for pw := i; pw <= n && q06("A", pw) > 0; pw *= i {
			ans *= i
		}
		for j := i * i; j <= n; j += i {
			np[j] = true
		}
	}

	left := q06("A", 1)
o:
	for j := i; i <= n; i++ {
		if i < n && np[i] {
			continue
		}
		left -= q06("B", i)
		if left%98 == 0 || i == n {
			if q06("A", 1) > left {
				for ; j <= i; j++ {
					if !np[j] && q06("A", j) > 0 {
						ans *= j
						break o
					}
				}
			}
			j = i + 1
		}
	}

	Println("C", ans)
}

//func main() { cf1406E() }
