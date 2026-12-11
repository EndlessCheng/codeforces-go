package main

import . "fmt"

// https://github.com/EndlessCheng
func q(l, r int) (c int) {
	Println("?", l, r)
	Scan(&c)
	return
}

func cf1425F() {
	var n int
	Scan(&n)
	c12 := q(1, 2)
	c23 := q(2, 3)
	a2 := c12 + c23 - q(1, 3)
	a := make([]any, n)
	a[0] = c12 - a2
	pre := c23 - a2
	a[2] = pre
	for i := 3; i < n; i++ {
		v := q(i, i+1) - pre
		a[i] = v
		pre = v
	}
	Print("! ")
	Println(a...)
}

//func main() { cf1425F() }
