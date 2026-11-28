package main

import (
	"bufio"
	. "fmt"
	"io"
)

// https://github.com/EndlessCheng
func cf2148G(in io.Reader, _w io.Writer) {
	out := bufio.NewWriter(_w)
	defer out.Flush()
	const mx = 200_001
	divisors := [mx][]uint32{}
	for i := uint32(1); i < mx; i++ {
		for j := i; j < mx; j += i {
			divisors[j] = append(divisors[j], i)
		}
	}

	var T, n, v int
	for Fscan(in, &T); T > 0; T-- {
		Fscan(in, &n)
		cnt := make([]int, n+1)
		g := 0
		ans := 0
		for i := range n {
			Fscan(in, &v)
			for _, d := range divisors[v] {
				cnt[d]++
				if cnt[d] <= i {
					ans = max(ans, cnt[d])
				}
			}
			newG := gcd48(g, v)
			if newG < g {
				ans = max(ans, i)
			}
			Fprint(out, ans, " ")
			g = newG
		}
		Fprintln(out)
	}
}

//func main() { cf2148G(bufio.NewReader(os.Stdin), os.Stdout) }
func gcd48(a, b int) int { for a != 0 { a, b = b%a, a }; return b }
