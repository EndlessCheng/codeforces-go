package main

import (
	. "fmt"
	"io"
	"math/bits"
)

// https://github.com/EndlessCheng
func cf53E(in io.Reader, out io.Writer) {
	var n, m, t int
	Fscan(in, &n, &m, &t)
	has := make([][]bool, n)
	for i := range has {
		has[i] = make([]bool, n)
	}

	u := 1 << n
	f := make([][]int, u)
	for i := range f {
		f[i] = make([]int, u)
	}

	for range m {
		var x, y int
		Fscan(in, &x, &y)
		x--
		y--
		has[x][y] = true
		has[y][x] = true
		f[1<<x|1<<y][1<<x|1<<y] = 1
	}

	for i := range u {
		for j := i; j > 0; j = (j - 1) & i {
			if f[i][j] == 0 {
				continue
			}
			for x := range n {
				for y := range n {
					if i>>x&1 != 0 && i>>y&1 == 0 && has[x][y] {
						v := j&^(1<<x) | 1<<y
						if v>>(y+1) == 0 {
							f[i|1<<y][v] += f[i][j]
						}
					}
				}
			}
		}
	}

	ans := 0
	for i := range uint(u) {
		if bits.OnesCount(i) == t {
			ans += f[u-1][i]
		}
	}
	Fprint(out, ans)
}

//func main() { cf53E(bufio.NewReader(os.Stdin), os.Stdout) }
