package main

import (
	"cmp"
	. "fmt"
	"io"
	"slices"
	"time"
)

// https://github.com/EndlessCheng
type node89[K comparable] struct {
	son      [2]*node89[K]
	priority uint
	key      K
	keyCnt   int
	subSize  int
}

func (o *node89[K]) size() int {
	if o != nil {
		return o.subSize
	}
	return 0
}

func (o *node89[K]) maintain() {
	o.subSize = o.keyCnt + o.son[0].size() + o.son[1].size()
}

func (o *node89[K]) rotate(d int) *node89[K] {
	x := o.son[d^1]
	o.son[d^1] = x.son[d]
	x.son[d] = o
	o.maintain()
	x.maintain()
	return x
}

type treap89[K comparable] struct {
	rd         uint
	root       *node89[K]
	comparator func(a, b K) int
}

func (t *treap89[K]) fastRand() uint {
	t.rd ^= t.rd << 13
	t.rd ^= t.rd >> 17
	t.rd ^= t.rd << 5
	return t.rd
}

func (t *treap89[K]) size() int   { return t.root.size() }
func (t *treap89[K]) empty() bool { return t.size() == 0 }

func (t *treap89[K]) _put(o *node89[K], key K) *node89[K] {
	if o == nil {
		o = &node89[K]{priority: t.fastRand(), key: key, keyCnt: 1}
	} else {
		c := t.comparator(key, o.key)
		if c == 0 {
			o.keyCnt++
		} else {
			d := 0
			if c > 0 {
				d = 1
			}
			o.son[d] = t._put(o.son[d], key)
			if o.son[d].priority > o.priority {
				o = o.rotate(d ^ 1)
			}
		}
	}
	o.maintain()
	return o
}

func (t *treap89[K]) put(key K) { t.root = t._put(t.root, key) }

func (t *treap89[K]) _delete(o *node89[K], key K) *node89[K] {
	if o == nil {
		return nil
	}
	if c := t.comparator(key, o.key); c != 0 {
		d := 0
		if c > 0 {
			d = 1
		}
		o.son[d] = t._delete(o.son[d], key)
	} else {
		if o.keyCnt > 1 {
			o.keyCnt--
		} else {
			if o.son[1] == nil {
				return o.son[0]
			}
			if o.son[0] == nil {
				return o.son[1]
			}
			d := 0
			if o.son[0].priority > o.son[1].priority {
				d = 1
			}
			o = o.rotate(d)
			o.son[d] = t._delete(o.son[d], key)
		}
	}
	o.maintain()
	return o
}

func (t *treap89[K]) delete(key K) { t.root = t._delete(t.root, key) }

func (t *treap89[K]) min() *node89[K] { return t.kth(0) }
func (t *treap89[K]) max() *node89[K] { return t.kth(t.size() - 1) }

func (t *treap89[K]) lowerBoundIndex(key K) (kth int) {
	for o := t.root; o != nil; {
		c := t.comparator(key, o.key)
		if c < 0 {
			o = o.son[0]
		} else if c > 0 {
			kth += o.son[0].size() + o.keyCnt
			o = o.son[1]
		} else {
			kth += o.son[0].size()
			break
		}
	}
	return
}

func (t *treap89[K]) upperBoundIndex(key K) (kth int) {
	for o := t.root; o != nil; {
		c := t.comparator(key, o.key)
		if c < 0 {
			o = o.son[0]
		} else if c > 0 {
			kth += o.son[0].size() + o.keyCnt
			o = o.son[1]
		} else {
			kth += o.son[0].size() + o.keyCnt
			break
		}
	}
	return
}

func (t *treap89[K]) kth(k int) (o *node89[K]) {
	if k < 0 || k >= t.root.size() {
		return
	}
	for o = t.root; o != nil; {
		leftSize := o.son[0].size()
		if k < leftSize {
			o = o.son[0]
		} else {
			k -= leftSize + o.keyCnt
			if k < 0 {
				break
			}
			o = o.son[1]
		}
	}
	return
}

func (t *treap89[K]) prev(key K) *node89[K] { return t.kth(t.lowerBoundIndex(key) - 1) }
func (t *treap89[K]) next(key K) *node89[K] { return t.kth(t.upperBoundIndex(key)) }

func (t *treap89[K]) find(key K) *node89[K] {
	o := t.kth(t.lowerBoundIndex(key))
	if o == nil || o.key != key {
		return nil
	}
	return o
}

func newMultiset89[K cmp.Ordered]() *treap89[K] {
	return &treap89[K]{
		rd:         uint(time.Now().UnixNano()),
		comparator: cmp.Compare[K],
	}
}

func cf1389F(in io.Reader, out io.Writer) {
	var n int
	Fscan(in, &n)
	type tuple struct{ l, r, t int }
	a := make([]tuple, n)
	for i := range a {
		Fscan(in, &a[i].l, &a[i].r, &a[i].t)
		a[i].t--
	}
	slices.SortFunc(a, func(x, y tuple) int { return cmp.Or(x.r-y.r, x.l-y.l) })

	sets := [2]*treap89[int]{newMultiset89[int](), newMultiset89[int]()}
	ans := n

	for _, v := range a {
		st := sets[1-v.t]
		k := st.lowerBoundIndex(v.l)
		if k == st.size() {
			sets[v.t].put(v.r)
		} else {
			st.delete(st.kth(k).key)
			ans--
		}
	}

	Fprint(out, ans)
}

//func main() { cf1389F(bufio.NewReader(os.Stdin), os.Stdout) }
