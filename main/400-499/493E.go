package main

import (
	. "fmt"
	"io"
)

// https://github.com/EndlessCheng
func cf493E(in io.Reader, out io.Writer) {
	var a, b, c int
	Fscan(in, &a, &b, &c)

	var f func(int, int) int
	f = func(x, y int) int {
		if x == 0 || y == 0 {
			return 0
		}
		v := y % b
		res := 0
		if (x-v)%a == 0 {
			res = f((x-v)/a, (y-v)/b)
		}
		if x == y {
			res++
		}
		return res
	}

	if a == 1 && b == 1 {
		if c > 1 {
			Fprint(out, 0)
		} else {
			Fprint(out, "inf")
		}
	} else {
		Fprint(out, f(b, c))
	}
}

//func main() { cf493E(bufio.NewReader(os.Stdin), os.Stdout) }
