package main

import (
	. "fmt"
	"io"
	. "strings"
)

// https://github.com/EndlessCheng
func cf2302A(in io.Reader, out io.Writer) {
	var T, n, k int
	var s string
	for Fscan(in, &T); T > 0; T-- {
		Fscan(in, &n, &k, &s)
		ans := 0
		if k > 1 {
			ans = min(Count(s[:n-2], "o")+k, n)
		}
		l := LastIndexByte(s, 'l')
		if k > 0 {
			w := max(LastIndexByte(s[:n-1], 'w'), l-1)
			if w > 0 {
				ans = max(ans, min(Count(s[:w], "o")+k-1, w)+2)
			}
		}
		if l > 1 {
			w := LastIndexByte(s[:l], 'w')
			if w > 0 {
				ans = max(ans, min(Count(s[:w], "o")+k, w)+2)
			}
		}
		if ans < 3 {
			ans = 0
		}
		Fprintln(out, ans)
	}
}

//func main() { cf2302A(bufio.NewReader(os.Stdin), os.Stdout) }
