package main

import (
	. "fmt"
	"io"
)

// https://github.com/EndlessCheng
func cf2231B(in io.Reader, out io.Writer) {
	var T, n, pre, v int
	for Fscan(in, &T); T > 0; T-- {
		Fscan(in, &n, &pre)
		low, upp, maxGap := 0, int(1e9), -1
		for range n - 1 {
			Fscan(in, &v)
			if pre > v {
				low = max(low, pre-v)
				if maxGap >= 0 {
					upp = min(upp, maxGap)
				}
				maxGap = 0
			} else if maxGap >= 0 {
				maxGap = max(maxGap, v-pre)
			}
			pre = v
		}
		if low <= upp {
			Fprintln(out, "YES")
		} else {
			Fprintln(out, "NO")
		}
	}
}

//func main() { cf2231B(bufio.NewReader(os.Stdin), os.Stdout) }
