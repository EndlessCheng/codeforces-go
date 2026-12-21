package main

import (
	. "fmt"
	"io"
	"sort"
)

// https://github.com/EndlessCheng
func cf2091E(in io.Reader, out io.Writer) {
	const mx = 1e7 + 1
	np := [mx]bool{}
	primes := []int{}
	for i := 2; i < mx; i++ {
		if !np[i] {
			primes = append(primes, i)
			for j := i * i; j < mx; j += i {
				np[j] = true
			}
		}
	}

	var T, n int
	for Fscan(in, &T); T > 0; T-- {
		Fscan(in, &n)
		i := sort.SearchInts(primes, n+1) - 1
		ans := 0
		for a := 1; a <= n/2; a++ {
			for i >= 0 && a*primes[i] > n {
				i--
			}
			ans += i + 1
		}
		Fprintln(out, ans)
	}
}

//func main() { cf2091E(bufio.NewReader(os.Stdin), os.Stdout) }
