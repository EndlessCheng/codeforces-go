package main

import . "fmt"

// https://github.com/EndlessCheng
func q25(l, r int) (c int) {
	Println("?", l, r)
	Scan(&c)
	return
}

func cf1425F() {
	var n int
	Scan(&n)
	s12 := q25(1, 2)
	s23 := q25(2, 3)
	a2 := s12 + s23 - q25(1, 3)
	a := make([]any, n)
	a[0] = s12 - a2
	a[1] = a2
	pre := s23 - a2
	a[2] = pre
	for i := 3; i < n; i++ {
		v := q25(i, i+1) - pre
		a[i] = v
		pre = v
	}
	Print("! ")
	Println(a...)
}

//func main() { cf1425F() }
