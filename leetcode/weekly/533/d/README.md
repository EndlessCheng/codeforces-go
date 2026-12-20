## 前置题目

1. **单调栈贡献法**：[907. 子数组的最小值之和](https://leetcode.cn/problems/sum-of-subarray-minimums/)，[我的题解](https://leetcode.cn/problems/sum-of-subarray-minimums/solutions/1930857/gong-xian-fa-dan-diao-zhan-san-chong-shi-gxa5/)。
2. **线段树二分**：[3479. 水果成篮 III](https://leetcode.cn/problems/fruits-into-baskets-iii/)，视频讲解 [从线段树二分的角度，带你发明线段树](https://www.bilibili.com/video/BV15gRaYZE5o/)。

## 横看成岭侧成峰

一个最小值为 $\textit{mn}$，最大值为 $\textit{mx}$ 的子数组 $A$，对答案的贡献为 $k = \left\lfloor\dfrac{\textit{mx}}{\textit{mn}}\right\rfloor$。这可以拆分为 $k$ 类：

- $A$ 属于最小值为 $\textit{mn}$，最大值至少为 $\textit{mn}$ 的子数组。
- $A$ 属于最小值为 $\textit{mn}$，最大值至少为 $2\cdot \textit{mn}$ 的子数组。
- $A$ 属于最小值为 $\textit{mn}$，最大值至少为 $3\cdot \textit{mn}$ 的子数组。
- ……
- $A$ 属于最小值为 $\textit{mn}$，最大值至少为 $k\cdot \textit{mn}$ 的子数组。
- 每类都贡献了 $1$，一共贡献 $k$。

问题等价于：

- 计算每一类的子数组的个数。

枚举 $x = \textit{nums}[i]$ 作为子数组的最小值，枚举 $x,2x,3x,\ldots$ 作为子数组最大值的下界，求出对应的子数组个数，加到答案中。

由于 $\textit{nums}$ 所有元素互不相同，由调和级数可知，我们只会枚举 $\mathcal{O}(U\log n)$ 次，其中 $U=\max(\textit{nums})$。

## 具体思路

设 $U=\max(\textit{nums})$，根据上面的讨论，答案为

$$
\sum_{k=1}^U 满足\ \textit{mx}\ge k\cdot \textit{mn}\ 的子数组的个数
$$

正难则反，用所有子数组的个数，减去不满足要求的子数组的个数。设 $m = \dfrac{n(n+1)}{2}$，上式变为

$$
\begin{aligned}
    & \sum_{k=1}^U (m - 满足\ \textit{mx} < k\cdot \textit{mn}\ 的子数组的个数)      \\
={} & mU - \sum_{k=2}^U 满足\ \textit{mx} < k\cdot \textit{mn}\ 的子数组的个数        \\
\end{aligned}
$$

注意 $k=1$ 时 $\textit{mx}\ge \textit{mn}$ 恒成立，所以上式从 $k=2$ 开始。

定义：

- $\textit{left}[i]$ 是 $\textit{nums}[i]$ 左侧小于 $\textit{nums}[i]$ 的最近元素的下标。如果不存在则为 $-1$。这可以用**单调栈**求出。
- $\textit{right}[i]$ 是 $\textit{nums}[i]$ 右侧小于 $\textit{nums}[i]$ 的最近元素的下标。如果不存在则为 $n$。这可以用**单调栈**求出。
- $p[i]$ 是在 $[\textit{left}[i]+1, i]$ 中的 $\ge k\cdot \textit{nums}[i]$ 的最近元素的下标。如果不存在则为 $\textit{left}[i]$。这可以用**线段树二分**求出（也可以用 ST 表 + 二分）。
- $q[i]$ 是在 $[i,\textit{right}[i]-1]$ 中的 $\ge k\cdot \textit{nums}[i]$ 的最近元素的下标。如果不存在则为 $\textit{right}[i]$。这可以用**线段树二分**求出。

那么满足 $\textit{mx} < k\cdot \textit{mn}$ 的子数组：

- 左端点的范围为 $[p[i] + 1, i]$。
- 右端点的范围为 $[i, q[i] - 1]$。

根据乘法原理，满足 $\textit{mx} < k\cdot \textit{mn}$ 的子数组的个数为

$$
(i - p[i])\cdot(q[i] - i)
$$

**优化**：当 $k\cdot \textit{nums}[i] > U$ 时，可以跳出内层循环，对于剩下的 $k$，$\textit{mx} < k\cdot \textit{mn}$ 恒成立，这样的子数组的个数为

$$
(i - \textit{left}[i])\cdot(\textit{right}[i] - i)\cdot(U - \lfloor U/\textit{nums}[i] \rfloor)
$$

周日下午两点 [B站@灵茶山艾府](https://space.bilibili.com/206214) 直播讲题，欢迎关注~

```py [sol-Python3]
class SegmentTree:
    def __init__(self, nums: list[int]):
        n = len(nums)
        self.t = [0] * (2 << (n - 1).bit_length())
        self._build(nums, 1, 0, n - 1)

    def _build(self, nums: list[int], node: int, l: int, r: int) -> None:
        if l == r:
            self.t[node] = nums[l]
            return
        m = (l + r) >> 1
        self._build(nums, node * 2, l, m)
        self._build(nums, node * 2 + 1, m + 1, r)
        self.t[node] = max(self.t[node * 2], self.t[node * 2 + 1])

    # 查询 [ql, qr] 内第一个大于等于 target 的元素下标，不存在时返回 qr+1
    def find_first(self, node: int, l: int, r: int, ql: int, qr: int, target: int) -> int:
        if l > qr or r < ql or self.t[node] < target:
            return qr + 1
        if l == r:
            return l
        m = (l + r) >> 1
        i = self.find_first(node * 2, l, m, ql, qr, target)
        if i > qr:
            i = self.find_first(node * 2 + 1, m + 1, r, ql, qr, target)
        return i

    # 查询 [ql, qr] 内最后一个大于等于 target 的元素下标，不存在时返回 ql-1
    def find_last(self, node: int, l: int, r: int, ql: int, qr: int, target: int) -> int:
        if l > qr or r < ql or self.t[node] < target:
            return ql - 1
        if l == r:
            return l
        m = (l + r) >> 1
        i = self.find_last(node * 2 + 1, m + 1, r, ql, qr, target)
        if i < ql:
            i = self.find_last(node * 2, l, m, ql, qr, target)
        return i


class Solution:
    def extremumRatioSum(self, nums: list[int]) -> int:
        n = len(nums)
        # 对每个 i，求出左右两侧最近的小于 nums[i] 的数的下标
        # 左侧若不存在则为 -1，右侧若不存在则为 n
        left = [-1] * n
        right = [n] * n
        st = [-1]  # 哨兵
        for i, x in enumerate(nums):
            while len(st) > 1 and nums[st[-1]] >= x:
                right[st.pop()] = i
            left[i] = st[-1]
            st.append(i)

        t = SegmentTree(nums)
        mx = max(nums)
        ans = n * (n + 1) // 2 * mx
        for i, (x, l, r) in enumerate(zip(nums, left, right)):
            for y in range(x * 2, mx + 1, x):
                # 找到左右两侧最近的 >= y 的位置
                p = t.find_last(1, 0, n - 1, l + 1, i, y)
                q = t.find_first(1, 0, n - 1, i, r - 1, y)
                # 左端点在 [p+1, i]，右端点在 [i, q-1] 的子数组都不合法
                ans -= (i - p) * (q - i)
            # 对于 k > mx/x 的情况，这些子数组都不合法
            ans -= (i - l) * (r - i) * (mx - mx // x)
        return ans
```

```java [sol-Java]
class SegmentTree {
    private final int[] t;

    SegmentTree(int[] nums) {
        int n = nums.length;
        t = new int[2 << (32 - Integer.numberOfLeadingZeros(n - 1))];
        build(nums, 1, 0, n - 1);
    }

    private void build(int[] nums, int node, int l, int r) {
        if (l == r) {
            t[node] = nums[l];
            return;
        }
        int m = (l + r) >> 1;
        build(nums, node * 2, l, m);
        build(nums, node * 2 + 1, m + 1, r);
        t[node] = Math.max(t[node * 2], t[node * 2 + 1]);
    }

    // 查询 [ql, qr] 内第一个大于等于 target 的元素下标，不存在时返回 qr+1
    public int findFirst(int node, int l, int r, int ql, int qr, int target) {
        if (l > qr || r < ql || t[node] < target) {
            return qr + 1;
        }
        if (l == r) {
            return l;
        }
        int m = (l + r) >> 1;
        int i = findFirst(node * 2, l, m, ql, qr, target);
        if (i > qr) {
            i = findFirst(node * 2 + 1, m + 1, r, ql, qr, target);
        }
        return i;
    }

    // 查询 [ql, qr] 内最后一个大于等于 target 的元素下标，不存在时返回 ql-1
    public int findLast(int node, int l, int r, int ql, int qr, int target) {
        if (l > qr || r < ql || t[node] < target) {
            return ql - 1;
        }
        if (l == r) {
            return l;
        }
        int m = (l + r) >> 1;
        int i = findLast(node * 2 + 1, m + 1, r, ql, qr, target);
        if (i < ql) {
            i = findLast(node * 2, l, m, ql, qr, target);
        }
        return i;
    }
}

class Solution {
    public long extremumRatioSum(int[] nums) {
        int n = nums.length;
        // 对每个 i，求出左右两侧最近的小于 nums[i] 的数的下标
        // 左侧若不存在则为 -1，右侧若不存在则为 n
        int[] left = new int[n];
        int[] right = new int[n];
        Arrays.fill(right, n);
        ArrayDeque<Integer> st = new ArrayDeque<>();
        st.push(-1); // 哨兵
        int mx = 0;
        for (int i = 0; i < n; i++) {
            int x = nums[i];
            mx = Math.max(mx, x);
            while (st.size() > 1 && nums[st.peek()] >= x) {
                right[st.pop()] = i;
            }
            left[i] = st.peek();
            st.push(i);
        }

        SegmentTree t = new SegmentTree(nums);
        long ans = (long) n * (n + 1) / 2 * mx;
        for (int i = 0; i < n; i++) {
            int x = nums[i];
            int l = left[i];
            int r = right[i];
            for (int y = x * 2; y <= mx; y += x) {
                // 找到左右两侧最近的 >= y 的位置
                int p = t.findLast(1, 0, n - 1, l + 1, i, y);
                int q = t.findFirst(1, 0, n - 1, i, r - 1, y);
                // 左端点在 [p+1, i]，右端点在 [i, q-1] 的子数组都不合法
                ans -= (long) (i - p) * (q - i);
            }
            // 对于 k > mx/x 的情况，这些子数组都不合法
            ans -= (long) (i - l) * (r - i) * (mx - mx / x);
        }
        return ans;
    }
}
```

```cpp [sol-C++]
class SegmentTree {
    vector<int> t;

    void build(const vector<int>& nums, int node, int l, int r) {
        if (l == r) {
            t[node] = nums[l];
            return;
        }
        int m = (l + r) >> 1;
        build(nums, node * 2, l, m);
        build(nums, node * 2 + 1, m + 1, r);
        t[node] = max(t[node * 2], t[node * 2 + 1]);
    }

public:
    SegmentTree(const vector<int>& nums) {
        size_t n = nums.size();
        t.resize(2 << bit_width(n - 1));
        build(nums, 1, 0, n - 1);
    }

    // 查询 [ql, qr] 内第一个大于等于 target 的元素下标，不存在时返回 qr+1
    int find_first(int node, int l, int r, int ql, int qr, int target) {
        if (l > qr || r < ql || t[node] < target) {
            return qr + 1;
        }
        if (l == r) {
            return l;
        }
        int m = (l + r) >> 1;
        int i = find_first(node * 2, l, m, ql, qr, target);
        if (i > qr) {
            i = find_first(node * 2 + 1, m + 1, r, ql, qr, target);
        }
        return i;
    }

    // 查询 [ql, qr] 内最后一个大于等于 target 的元素下标，不存在时返回 ql-1
    int find_last(int node, int l, int r, int ql, int qr, int target) {
        if (l > qr || r < ql || t[node] < target) {
            return ql - 1;
        }
        if (l == r) {
            return l;
        }
        int m = (l + r) >> 1;
        int i = find_last(node * 2 + 1, m + 1, r, ql, qr, target);
        if (i < ql) {
            i = find_last(node * 2, l, m, ql, qr, target);
        }
        return i;
    }
};

class Solution {
public:
    long long extremumRatioSum(vector<int>& nums) {
        int n = nums.size();
        // 对每个 i，求出左右两侧最近的小于 nums[i] 的数的下标
        // 左侧若不存在则为 -1，右侧若不存在则为 n
        vector<int> left(n), right(n, n);
        stack<int> st;
        st.push(-1); // 哨兵
        for (int i = 0; i < n; i++) {
            while (st.size() > 1 && nums[st.top()] >= nums[i]) {
                right[st.top()] = i;
                st.pop();
            }
            left[i] = st.top();
            st.push(i);
        }

        SegmentTree t(nums);
        int mx = ranges::max(nums);
        long long ans = 1LL * n * (n + 1) / 2 * mx;
        for (int i = 0; i < n; i++) {
            int x = nums[i], l = left[i], r = right[i];
            for (int y = x * 2; y <= mx; y += x) {
                // 找到左右两侧最近的 >= y 的位置
                int p = t.find_last(1, 0, n - 1, l + 1, i, y);
                int q = t.find_first(1, 0, n - 1, i, r - 1, y);
                // 左端点在 [p+1, i]，右端点在 [i, q-1] 的子数组都不合法
                ans -= 1LL * (i - p) * (q - i);
            }
            // 对于 k > mx/x 的情况，这些子数组都不合法
            ans -= 1LL * (i - l) * (r - i) * (mx - mx / x);
        }
        return ans;
    }
};
```

```go [sol-Go]
type seg []int

func newSegmentTree(nums []int) seg {
	n := len(nums)
	t := make(seg, 2<<bits.Len(uint(n-1)))
	t.build(nums, 1, 0, n-1)
	return t
}

func (t seg) build(nums []int, node, l, r int) {
	if l == r {
		t[node] = nums[l]
		return
	}
	m := (l + r) >> 1
	t.build(nums, node*2, l, m)
	t.build(nums, node*2+1, m+1, r)
	t[node] = max(t[node*2], t[node*2+1])
}

// 查询 [ql, qr] 内第一个大于等于 target 的元素下标，不存在时返回 qr+1
func (t seg) findFirst(node, l, r, ql, qr, target int) int {
	if l > qr || r < ql || t[node] < target {
		return qr + 1
	}
	if l == r {
		return l
	}
	m := (l + r) >> 1
	i := t.findFirst(node*2, l, m, ql, qr, target)
	if i > qr {
		i = t.findFirst(node*2+1, m+1, r, ql, qr, target)
	}
	return i
}

// 查询 [ql, qr] 内最后一个大于等于 target 的元素下标，不存在时返回 ql-1
func (t seg) findLast(node, l, r, ql, qr, target int) int {
	if l > qr || r < ql || t[node] < target {
		return ql - 1
	}
	if l == r {
		return l
	}
	m := (l + r) >> 1
	i := t.findLast(node*2+1, m+1, r, ql, qr, target)
	if i < ql {
		i = t.findLast(node*2, l, m, ql, qr, target)
	}
	return i
}

func extremumRatioSum(nums []int) int64 {
	n := len(nums)
	// 对每个 i，求出左右两侧最近的小于 nums[i] 的数的下标
	// 左侧若不存在则为 -1，右侧若不存在则为 n
	left := make([]int, n)
	right := make([]int, n)
	st := []int{-1} // 哨兵
	for i, x := range nums {
		for len(st) > 1 && nums[st[len(st)-1]] >= x {
			right[st[len(st)-1]] = i
			st = st[:len(st)-1]
		}
		left[i] = st[len(st)-1]
		st = append(st, i)
	}
	for _, i := range st[1:] {
		right[i] = n
	}

	t := newSegmentTree(nums)
	mx := slices.Max(nums)
	ans := n * (n + 1) / 2 * mx
	for i, x := range nums {
		l, r := left[i], right[i]
		for y := x * 2; y <= mx; y += x {
			// 找到左右两侧最近的 >= y 的位置
			p := t.findLast(1, 0, n-1, l+1, i, y)
			q := t.findFirst(1, 0, n-1, i, r-1, y)
			// 左端点在 [p+1, i]，右端点在 [i, q-1] 的子数组都不合法
			ans -= (i - p) * (q - i)
		}
		// 对于 k > mx/x 的情况，这些子数组都不合法
		ans -= (i - l) * (r - i) * (mx - mx/x)
	}
	return int64(ans)
}
```

#### 复杂度分析

- 时间复杂度：$\mathcal{O}(n + U\log ^2 n)$，其中 $n$ 是 $\textit{nums}$ 的长度，$U=\max(\textit{nums})$。单调栈以及初始化线段树均为 $\mathcal{O}(n)$。由调和级数可知，我们只会枚举 $\mathcal{O}(U\log n)$ 次，每次线段树二分需要 $\mathcal{O}(\log n)$ 的时间。
- 空间复杂度：$\mathcal{O}(n)$。

## 专题训练

1. 单调栈题单的「**三、贡献法**」。
2. 数据结构题单的「**§8.3 线段树（无区间更新）**」。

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
