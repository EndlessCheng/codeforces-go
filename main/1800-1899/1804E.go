package main

import (
	"bufio"
	. "fmt"
	"io"
	"math/bits"
)

// https://github.com/EndlessCheng
func cf1804E(in io.Reader, _w io.Writer) {
	out := bufio.NewWriter(_w)
	defer out.Flush()
	var n, m int
	Fscan(in, &n, &m)
	g := make([]int, n)
	for i := 0; i < m; i++ {
		var v, w int
		Fscan(in, &v, &w)
		v--
		w--
		g[v] |= 1 << w
		g[w] |= 1 << v
	}

	f := make([]int, 1<<n)
	for i := range n {
		f[1<<i] = 1 << i
	}

	u := (1 << n) - 1
	for s := 0; s <= u; s++ {
		if bits.OnesCount(uint(s)) > 1 {
			for i := range n {
				if s>>i&1 != 0 && bits.Len(uint(s&-s))-1 != i && f[s^1<<i]&g[i] != 0 {
					f[s] |= 1 << i
				}
			}
		}
	}

	p := make([]int, n)
o:
	for s := 1; s <= u; s++ {
		x := bits.Len(uint(s&-s)) - 1
		if g[x]&f[s] == 0 {
			continue
		}

		for i := range n {
			if s>>i&1 != 0 {
				continue
			}
			if g[i]&s == 0 {
				continue o
			}
		}

		for i := range n {
			if s>>i&1 == 0 {
				v := s & g[i]
				p[i] = bits.Len(uint(v&-v)) - 1
			}
		}

		for t := s; t != 0; {
			for i := range n {
				if f[t]>>i&1 != 0 && g[x]>>i&1 != 0 {
					p[x] = i
					t -= 1 << i
					x = i
					break
				}
			}
		}

		Fprintln(out, "Yes")
		for _, v := range p {
			Fprint(out, v+1, " ")
		}
		return
	}
	Fprint(out, "No")
}

//func main() { cf1804E(bufio.NewReader(os.Stdin), os.Stdout) }
