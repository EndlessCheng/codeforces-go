package main

// https://space.bilibili.com/206214
type fenwick [][2]int

func (t fenwick) update(i, v int) {
	iv := i * v
	for ; i < len(t); i += i & -i {
		t[i][0] += v
		t[i][1] += iv
	}
}

func (t fenwick) pre(i int) (res [2]int) {
	for ; i > 0; i &= i - 1 {
		res[0] += t[i][0]
		res[1] += t[i][1]
	}
	return
}

func rangeWeightedSum(nums []int, queries [][]int) (ans []int64) {
	t := make(fenwick, len(nums)+1)
	for i, x := range nums {
		t.update(i+1, x)
	}

	for _, q := range queries {
		if q[0] == 1 {
			i, v := q[1], q[2]
			t.update(i+1, v-nums[i])
			nums[i] = v
		} else {
			l, r := q[1], q[2]
			sl := t.pre(l)
			sr := t.pre(r + 1)
			ans = append(ans, int64(sr[1]-sl[1]-l*(sr[0]-sl[0])))
		}
	}

	return
}
