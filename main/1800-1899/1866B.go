package main

import (
	. "fmt"
	"io"
)

// https://github.com/EndlessCheng
func cf1866B(in io.Reader, out io.Writer) {
	read := func() (p, e []int) {
		var n int
		Fscan(in, &n)
		p = make([]int, n)
		for i := range p {
			Fscan(in, &p[i])
		}
		e = make([]int, n)
		for i := range e {
			Fscan(in, &e[i])
		}
		return
	}
	p, e := read()
	q, f := read()

	const mod = 998244353
	ans := 1
	j := 0
	for i, v := range p {
		c := 2
		if j < len(q) && q[j] == v {
			if e[i] < f[j] {
				Fprint(out, 0)
				return
			}
			if e[i] == f[j] {
				c = 1
			}
			j++
		}
		ans = ans * c % mod
	}
	if j < len(q) {
		ans = 0
	}
	Fprint(out, ans)
}

//func main() { cf1866B(bufio.NewReader(os.Stdin), os.Stdout) }
