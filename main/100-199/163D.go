package main

import (
	. "fmt"
	"io"
	"math"
)

// https://github.com/EndlessCheng
func cf163D(in io.Reader, out io.Writer) {
	var T, n int
	for Fscan(in, &T); T > 0; T-- {
		Fscan(in, &n)
		p := make([]int, n+1)
		q := make([]int, n+1)
		v := 1
		for i := 1; i <= n; i++ {
			Fscan(in, &p[i], &q[i])
			for j := 1; j <= q[i]; j++ {
				v *= p[i]
			}
		}

		ans := int(5e18)
		A, B, C := 0, 0, 0
		M := 0
		MA := int(math.Pow(float64(v), 1.0/3) + 1e-8)
		a, b, c := 0, 0, 0

		var cal func(int, int)
		cal = func(s, now int) {
			if now > M {
				return
			}
			if s > n {
				if now < a {
					return
				}
				b = now
				c = v / a / b
				if a*b+a*c+b*c < ans {
					ans = a*b + a*c + b*c
					A, B, C = a, b, c
				}
				return
			}
			if q[s] > 0 {
				q[s]--
				cal(s, now*p[s])
				q[s]++
			}
			cal(s+1, now)
		}

		var dfs func(int, int)
		dfs = func(s, now int) {
			if now > MA {
				return
			}
			if s > n {
				a = now
				if v/a+2*a*int(math.Sqrt(float64(v/a))) < ans {
					M = int(math.Sqrt(float64(v/a)) + 1e-8)
					cal(1, 1)
				}
				return
			}
			if q[s] > 0 {
				q[s]--
				dfs(s, now*p[s])
				q[s]++
			}
			dfs(s+1, now)
		}

		dfs(1, 1)
		Fprintln(out, ans*2, A, B, C)
	}
}

//func main() { cf163D(bufio.NewReader(os.Stdin), os.Stdout) }
