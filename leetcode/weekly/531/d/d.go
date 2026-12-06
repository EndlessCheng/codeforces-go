package main

import (
	"container/heap"
	"slices"
)

// https://space.bilibili.com/206214
func sortArray(nums []int, pre []int, cost []int) int {
	n := len(nums)
	_start := make([]byte, n)
	_target := make([]byte, n)
	for i, x := range nums {
		_start[i] = byte(x)
		_target[i] = byte(i)
	}
	start := string(_start)
	target := string(_target)

	dis := map[string]int{start: 0}
	h := &hp{{0, start}}

	for h.Len() > 0 {
		cur := heap.Pop(h).(pair)
		d, x := cur.d, cur.x
		if x == target {
			return d
		}
		if d > dis[x] {
			continue
		}

		for i, k := range pre {
			t := []byte(x)
			slices.Reverse(t[:k])
			y := string(t)
			newD := d + cost[i]
			if oldD, ok := dis[y]; !ok || newD < oldD {
				dis[y] = newD
				heap.Push(h, pair{newD, y})
			}
		}
	}

	return -1
}

type pair struct {
	d int
	x string
}
type hp []pair

func (h hp) Len() int           { return len(h) }
func (h hp) Less(i, j int) bool { return h[i].d < h[j].d }
func (h hp) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *hp) Push(v any)        { *h = append(*h, v.(pair)) }
func (h *hp) Pop() any          { a := *h; v := a[len(a)-1]; *h = a[:len(a)-1]; return v }
