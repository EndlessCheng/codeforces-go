如果只是计算子数组的元素和，那么本题就是 [307. 区域和检索 - 数组可修改](https://leetcode.cn/problems/range-sum-query-mutable/)，请看 [带你发明树状数组](https://leetcode.cn/problems/range-sum-query-mutable/solution/dai-ni-fa-ming-shu-zhuang-shu-zu-fu-shu-lyfll/)。

本题要计算子数组的加权和

$$
\sum_{i=\ell}^{r} (i-\ell+1)\cdot \textit{nums}[i]
$$

式子变形：

$$
\sum_{i=\ell}^{r} (i-\ell+1)\cdot \textit{nums}[i] = \sum_{i=\ell}^{r} (i+1)\cdot \textit{nums}[i] - \ell \sum_{i=\ell}^{r} \textit{nums}[i]
$$

于是，定义数组

$$
b[i] = (i+1)\cdot \textit{nums}[i]
$$

加权和就变成了两个普通子数组的和

$$
\sum_{i=\ell}^{r} b[i] - \ell \sum_{i=\ell}^{r} \textit{nums}[i]
$$

用两棵树状数组分别维护即可。也可以合并到同一棵树状数组中。

[本题视频讲解](https://www.bilibili.com/video/BV1ou1jzgEXC/?t=31m32s)，欢迎点赞关注~

```py [sol-Python3]
# 模板来源 https://leetcode.cn/discuss/post/3583665/
class FenwickTree:
    def __init__(self, n: int):
        self.tree = [0] * (n + 1)  # 使用下标 1 到 n

    # a[i] 增加 val
    # 1 <= i <= n
    # 时间复杂度 O(log n)
    def update(self, i: int, val: int) -> None:
        t = self.tree
        while i < len(t):
            t[i] += val
            i += i & -i

    # 计算前缀和 a[1] + ... + a[i]
    # 1 <= i <= n
    # 时间复杂度 O(log n)
    def pre(self, i: int) -> int:
        t = self.tree
        res = 0
        while i > 0:
            res += t[i]
            i &= i - 1
        return res

    # 计算区间和 a[l] + ... + a[r]
    # 1 <= l <= r <= n
    # 时间复杂度 O(log n)
    def query(self, l: int, r: int) -> int:
        return self.pre(r) - self.pre(l - 1)


class Solution:
    def rangeWeightedSum(self, nums: list[int], queries: list[list[int]]) -> list[int]:
        n = len(nums)
        t1 = FenwickTree(n)
        t2 = FenwickTree(n)
        for i, x in enumerate(nums, 1):  # 下标从 1 开始
            t1.update(i, x)
            t2.update(i, i * x)

        ans = []
        for op, i, v in queries:
            if op == 1:
                delta = v - nums[i]
                t1.update(i + 1, delta)
                t2.update(i + 1, (i + 1) * delta)
                nums[i] = v
            else:
                l, r = i, v
                s1 = t1.query(l + 1, r + 1)
                s2 = t2.query(l + 1, r + 1)
                ans.append(s2 - l * s1)

        return ans
```

```py [sol-Python3 O(n) 初始化]
# 模板来源 https://leetcode.cn/discuss/post/3583665/
class FenwickTree:
    def __init__(self, a: list[int]):
        n = len(a)
        t = [0] * (n + 1)  # 使用下标 1 到 n
        for i, x in enumerate(a, 1):  # i 从 1 开始
            t[i] += x
            nxt = i + (i & -i)  # 下一个关键区间的右端点
            if nxt <= n:
                t[nxt] += t[i]
        self.tree = t

    # a[i] 增加 val
    # 1 <= i <= n
    # 时间复杂度 O(log n)
    def update(self, i: int, val: int) -> None:
        t = self.tree
        while i < len(t):
            t[i] += val
            i += i & -i

    # 计算前缀和 a[1] + ... + a[i]
    # 1 <= i <= n
    # 时间复杂度 O(log n)
    def pre(self, i: int) -> int:
        t = self.tree
        res = 0
        while i > 0:
            res += t[i]
            i &= i - 1
        return res

    # 计算区间和 a[l] + ... + a[r]
    # 1 <= l <= r <= n
    # 时间复杂度 O(log n)
    def query(self, l: int, r: int) -> int:
        return self.pre(r) - self.pre(l - 1)


class Solution:
    def rangeWeightedSum(self, nums: list[int], queries: list[list[int]]) -> list[int]:
        t1 = FenwickTree(nums)
        t2 = FenwickTree([i * x for i, x in enumerate(nums, 1)])

        ans = []
        for op, i, v in queries:
            if op == 1:
                delta = v - nums[i]
                t1.update(i + 1, delta)
                t2.update(i + 1, (i + 1) * delta)
                nums[i] = v
            else:
                l, r = i, v
                s1 = t1.query(l + 1, r + 1)
                s2 = t2.query(l + 1, r + 1)
                ans.append(s2 - l * s1)

        return ans
```

```java [sol-Java]
// 模板来源 https://leetcode.cn/discuss/post/3583665/
class FenwickTree {
    private final long[] tree;

    public FenwickTree(int n) {
        tree = new long[n + 1]; // 使用下标 1 到 n
    }

    // a[i] 增加 val
    // 1 <= i <= n
    // 时间复杂度 O(log n)
    public void update(int i, long val) {
        for (; i < tree.length; i += i & -i) {
            tree[i] += val;
        }
    }

    // 求前缀和 a[1] + ... + a[i]
    // 1 <= i <= n
    // 时间复杂度 O(log n)
    public long pre(int i) {
        long res = 0;
        for (; i > 0; i &= i - 1) {
            res += tree[i];
        }
        return res;
    }

    // 求区间和 a[l] + ... + a[r]
    // 1 <= l <= r <= n
    // 时间复杂度 O(log n)
    public long query(int l, int r) {
        return pre(r) - pre(l - 1);
    }
}

class Solution {
    public List<Long> rangeWeightedSum(int[] nums, int[][] queries) {
        int n = nums.length;
        FenwickTree t1 = new FenwickTree(n);
        FenwickTree t2 = new FenwickTree(n);
        for (int i = 0; i < n; i++) {
            t1.update(i + 1, nums[i]);
            t2.update(i + 1, (long) (i + 1) * nums[i]);
        }

        List<Long> ans = new ArrayList<>();
        for (int[] q : queries) {
            if (q[0] == 1) {
                int i = q[1];
                int v = q[2];
                long delta = v - nums[i];
                t1.update(i + 1, delta);
                t2.update(i + 1, (long) (i + 1) * delta);
                nums[i] = v;
            } else {
                int l = q[1];
                int r = q[2];
                long s1 = t1.query(l + 1, r + 1);
                long s2 = t2.query(l + 1, r + 1);
                ans.add(s2 - (long) l * s1);
            }
        }

        return ans;
    }
}
```

```cpp [sol-C++]
// 模板来源 https://leetcode.cn/discuss/post/3583665/
class FenwickTree {
    vector<array<long long, 2>> tree;

public:
    // 使用下标 1 到 n
    FenwickTree(int n) : tree(n + 1) {}

    void update(int i, int v) {
        long long iv = 1LL * i * v;
        for (; i < tree.size(); i += i & -i) {
            tree[i][0] += v;
            tree[i][1] += iv;
        }
    }

    pair<long long, long long> pre(int i) const {
        long long s0 = 0, s1 = 0;
        for (; i > 0; i &= i - 1) {
            s0 += tree[i][0];
            s1 += tree[i][1];
        }
        return {s0, s1};
    }
};

class Solution {
public:
    vector<long long> rangeWeightedSum(vector<int>& nums, vector<vector<int>>& queries) {
        int n = nums.size();
        FenwickTree t(n);
        for (int i = 0; i < n; i++) {
            t.update(i + 1, nums[i]);
        }

        vector<long long> ans;
        for (auto& q : queries) {
            if (q[0] == 1) {
                int i = q[1], v = q[2];
                t.update(i + 1, v - nums[i]);
                nums[i] = v;
            } else {
                int l = q[1], r = q[2];
                auto [sl0, sl1] = t.pre(l);
                auto [sr0, sr1] = t.pre(r + 1);
                ans.push_back(sr1 - sl1 - 1LL * l * (sr0 - sl0));
            }
        }

        return ans;
    }
};
```

```go [sol-Go]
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
```

#### 复杂度分析

- 时间复杂度：$\mathcal{O}((n+q)\log n)$ 或 $\mathcal{O}(n + q\log n)$，其中 $n$ 是 $\textit{nums}$ 的长度。$\mathcal{O}(n)$ 初始化树状数组可以做到 $\mathcal{O}(n + q\log n)$ 的时间复杂度，见 Python3 写法二。
- 空间复杂度：$\mathcal{O}(n)$。返回值不计入。

**优化**：本题 $n$ 较小，可以在外面预处理所有 $26^i$ 和 $25^i$，从而做到 $\mathcal{O}(1)$ 时间复杂度。

## 专题训练

见下面数据结构题单的「**§8.1 树状数组**」。

## 分类题单

[如何科学刷题？](https://leetcode.cn/discuss/post/3141566/ru-he-ke-xue-shua-ti-by-endlesscheng-q3yd/)

1. [滑动窗口与双指针（定长/不定长/单序列/双序列/三指针/分组循环）](https://leetcode.cn/discuss/post/3578981/ti-dan-hua-dong-chuang-kou-ding-chang-bu-rzz7/)
2. [二分算法（二分答案/最小化最大值/最大化最小值/第K小）](https://leetcode.cn/discuss/post/3579164/ti-dan-er-fen-suan-fa-er-fen-da-an-zui-x-3rqn/)
3. [单调栈（基础/矩形面积/贡献法/最小字典序）](https://leetcode.cn/discuss/post/3579480/ti-dan-dan-diao-zhan-ju-xing-xi-lie-zi-d-u4hk/)
4. [网格图（DFS/BFS/综合应用）](https://leetcode.cn/discuss/post/3580195/fen-xiang-gun-ti-dan-wang-ge-tu-dfsbfszo-l3pa/)
5. [位运算（基础/性质/拆位/试填/恒等式/思维）](https://leetcode.cn/discuss/post/3580371/fen-xiang-gun-ti-dan-wei-yun-suan-ji-chu-nth4/)
6. [图论算法（DFS/BFS/拓扑排序/基环树/最短路/最小生成树/网络流）](https://leetcode.cn/discuss/post/3581143/fen-xiang-gun-ti-dan-tu-lun-suan-fa-dfsb-qyux/)
7. [动态规划（入门/背包/划分/状态机/区间/状压/数位/数据结构优化/树形/博弈/概率期望）](https://leetcode.cn/discuss/post/3581838/fen-xiang-gun-ti-dan-dong-tai-gui-hua-ru-007o/)
8. [常用数据结构（前缀和/差分/栈/队列/堆/字典树/并查集/树状数组/线段树）](https://leetcode.cn/discuss/post/3583665/fen-xiang-gun-ti-dan-chang-yong-shu-ju-j-bvmv/)
9. [数学算法（数论/组合/概率期望/博弈/计算几何/随机算法）](https://leetcode.cn/discuss/post/3584388/fen-xiang-gun-ti-dan-shu-xue-suan-fa-shu-gcai/)
10. [贪心与思维（基本贪心策略/反悔/区间/字典序/数学/思维/脑筋急转弯/构造）](https://leetcode.cn/discuss/post/3091107/fen-xiang-gun-ti-dan-tan-xin-ji-ben-tan-k58yb/)
11. [链表、树与回溯（前后指针/快慢指针/DFS/BFS/直径/LCA）](https://leetcode.cn/discuss/post/3142882/fen-xiang-gun-ti-dan-lian-biao-er-cha-sh-6srp/)
12. [字符串（KMP/Z函数/Manacher/字符串哈希/AC自动机/后缀数组/子序列自动机）](https://leetcode.cn/discuss/post/3144832/fen-xiang-gun-ti-dan-zi-fu-chuan-kmpzhan-ugt4/)

[我的题解精选（已分类）](https://github.com/EndlessCheng/codeforces-go/blob/master/leetcode/SOLUTIONS.md)

欢迎关注 [B站@灵茶山艾府](https://space.bilibili.com/206214)
