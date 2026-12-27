请先完成 [上一题](https://leetcode.cn/problems/number-of-subarrays-with-bitwise-and-equal-to-gcd-i/)。

本题先把询问按照右端点分组（离线），然后在计算 LogTrick 的过程中，回答右端点为 $i$ 的所有询问。

定义 $\textit{cnt}[L]$ 表示左端点为 $L$ 的合法子数组的个数。那么询问 $[\ell,i]$ 等价于：

- 计算 $\textit{cnt}[\ell] + \textit{cnt}[\ell+1] + \cdots + \textit{cnt}[i]$。

LogTrick 帮我们找到了左端点在 $[\textit{left}, \textit{right}]$ 中，右端点固定为 $i$ 的子数组，与值都是同一个值，GCD 都是同一个值。如果这两个值相等，那么左端点在 $[\textit{left}, \textit{right}]$ 中，右端点固定为 $i$ 的子数组都是合法子数组。相应地，把 $\textit{cnt}$ 的子数组 $[\textit{left}, \textit{right}]$ 都增加 $1$。

如此更新后，查询 $\textit{cnt}$ 的 $[\ell,i]$ 子数组和，即为询问 $[\ell,i]$ 的答案。

所以我们需要一个支持**区间加、区间求和**的数据结构，这可以用 Lazy 线段树，也可以用差分树状数组，我用的后者。

[本题视频讲解](https://www.bilibili.com/video/BV1jv25zBEoE/?t=26m52s)，欢迎点赞关注~

```py [sol-Python3]
# 支持区间加、区间求和
class FenwickTree:
    def __init__(self, n: int):
        self.f = [0] * (n + 1)
        self.g = [0] * (n + 1)

    def _add(self, i: int, val: int) -> None:
        f = self.f  # 避免在循环中反复执行 self.
        g = self.g
        iv = i * val
        while i < len(f):
            f[i] += val
            g[i] += iv
            i += i & -i

    # a[l] 到 a[r] 都增加 val
    # 1<=l<=r<=n
    def add(self, l: int, r: int, val: int) -> None:
        self._add(l, val)
        self._add(r + 1, -val)

    # 求前缀和 a[1] + ... + a[i]
    # 1<=i<=n
    def pre(self, i: int) -> int:
        f = self.f  # 避免在循环中反复执行 self.
        g = self.g
        s0 = s1 = 0
        i0 = i
        while i > 0:
            s0 += f[i]
            s1 += g[i]
            i &= i - 1
        return (i0 + 1) * s0 - s1

    # 求区间和 a[l] + ... + a[r]
    # 1<=l<=r<=n
    def query(self, l: int, r: int) -> int:
        return self.pre(r) - self.pre(l - 1)

class Solution:
    def countSubarrays(self, nums: list[int], queries: list[list[int]]) -> list[int]:
        n = len(nums)
        # 离线：把询问按照右端点分组
        groups = [[] for _ in range(n)]
        for i, (l, r) in enumerate(queries):
            groups[r].append((l, i))

        data = []  # (子数组与值，子数组 GCD，最小左端点)
        f = FenwickTree(n)
        ans = [0] * len(queries)

        for i, x in enumerate(nums):
            # 计算右端点为 i 的子数组与值
            for t in data:
                t[0] &= x
                t[1] = gcd(t[1], x)
            # x 单独一个数作为子数组
            data.append([x, x, i])

            # 原地去重（相同与值和 GCD 只保留最左边的）
            idx = 1
            for j in range(1, len(data)):
                if data[j][0] != data[j - 1][0] or data[j][1] != data[j - 1][1]:
                    data[idx] = data[j]
                    idx += 1
            del data[idx:]

            for k, (and_val, gcd_val, left) in enumerate(data):
                # 对于左端点在 [left, right]，右端点为 i 的子数组，与值都是 and_val，GCD 都是 gcd_val
                if and_val == gcd_val:
                    right = data[k + 1][2] - 1 if k < len(data) - 1 else i
                    f.add(left + 1, right + 1, 1)  # 树状数组的下标从 1 开始

            for l, qid in groups[i]:
                ans[qid] = f.query(l + 1, i + 1)  # 树状数组的下标从 1 开始

        return ans
```

```java [sol-Java]
// 支持区间加、区间求和
class FenwickTree {
    private final int[] f;
    private final long[] g;

    public FenwickTree(int n) {
        f = new int[n + 1];
        g = new long[n + 1];
    }

    private void add(int i, int val) {
        int iv = i * val; // 本题 val 只有 ±1，乘法不会溢出
        while (i < f.length) {
            f[i] += val;
            g[i] += iv;
            i += i & -i;
        }
    }

    // a[l] 到 a[r] 都增加 val
    // 1<=l<=r<=n
    public void update(int l, int r, int val) {
        add(l, val);
        add(r + 1, -val);
    }

    // 求前缀和 a[1] + ... + a[i]
    // 1<=i<=n
    public long pre(int i) {
        int s0 = 0;
        long s1 = 0;
        int i0 = i;
        while (i > 0) {
            s0 += f[i];
            s1 += g[i];
            i &= i - 1;
        }
        return (long) (i0 + 1) * s0 - s1;
    }

    // 求区间和 a[l] + ... + a[r]
    // 1<=l<=r<=n
    public long query(int l, int r) {
        return pre(r) - pre(l - 1);
    }
}

class Solution {
    public long[] countSubarrays(int[] nums, int[][] queries) {
        int n = nums.length;
        // 把询问按照右端点分组
        List<int[]>[] groups = new ArrayList[n];
        Arrays.setAll(groups, _ -> new ArrayList<>());
        for (int i = 0; i < queries.length; i++) {
            int l = queries[i][0];
            int r = queries[i][1];
            groups[r].add(new int[]{l, i});
        }

        List<int[]> data = new ArrayList<>(); // int[3]{子数组与值，子数组 GCD，最小左端点}
        FenwickTree f = new FenwickTree(n);
        long[] ans = new long[queries.length];

        for (int i = 0; i < nums.length; i++) {
            int x = nums[i];
            // 计算右端点为 i 的子数组与值和 GCD
            for (int[] t : data) {
                t[0] &= x;
                t[1] = gcd(t[1], x);
            }
            // x 单独一个数作为子数组
            data.add(new int[]{x, x, i});

            // 原地去重（相同与值和 GCD 只保留最左边的）
            int m = 1;
            for (int j = 1; j < data.size(); j++) {
                if (data.get(j)[0] != data.get(j - 1)[0] || data.get(j)[1] != data.get(j - 1)[1]) {
                    data.set(m++, data.get(j));
                }
            }
            data.subList(m, data.size()).clear();

            for (int k = 0; k < m; k++) {
                // 对于左端点在 [left, right]，右端点为 i 的子数组，与值都是 andVal，GCD 都是 gcdVal
                int[] d = data.get(k);
                int andVal = d[0];
                int gcdVal = d[1];
                if (andVal == gcdVal) {
                    int left = d[2];
                    int right = k < m - 1 ? data.get(k + 1)[2] - 1 : i;
                    f.update(left + 1, right + 1, 1); // 树状数组的下标从 1 开始
                }
            }

            for (int[] q : groups[i]) {
                ans[q[1]] = f.query(q[0] + 1, i + 1); // 树状数组的下标从 1 开始
            }
        }

        return ans;
    }

    private int gcd(int a, int b) {
        while (a != 0) {
            int tmp = a;
            a = b % a;
            b = tmp;
        }
        return b;
    }
}
```

```cpp [sol-C++]
// 支持区间加、区间求和
class FenwickTree {
    vector<int> f;
    vector<long long> g;

    void add(int i, int val) {
        int iv = i * val; // 本题 val 只有 ±1，乘法不会溢出
        while (i < f.size()) {
            f[i] += val;
            g[i] += iv;
            i += i & -i;
        }
    }

public:
    FenwickTree(int n) : f(n + 1), g(n + 1) {}

    // a[l] 到 a[r] 都增加 val
    // 1<=l<=r<=n
    void update(int l, int r, int val) {
        add(l, val);
        add(r + 1, -val);
    }

    // 求前缀和 a[1] + ... + a[i]
    // 1<=i<=n
    long long pre(int i) {
        int s0 = 0;
        long long s1 = 0;
        int i0 = i;
        while (i > 0) {
            s0 += f[i];
            s1 += g[i];
            i &= i - 1;
        }
        return 1LL * (i0 + 1) * s0 - s1;
    }

    // 求区间和 a[l] + ... + a[r]
    // 1<=l<=r<=n
    long long query(int l, int r) {
        return pre(r) - pre(l - 1);
    }
};

class Solution {
public:
    vector<long long> countSubarrays(vector<int>& nums, vector<vector<int>>& queries) {
        int n = nums.size();
        // 把询问按照右端点分组
        vector<vector<pair<int, int>>> groups(n);
        for (int i = 0; i < queries.size(); i++) {
            int l = queries[i][0];
            int r = queries[i][1];
            groups[r].emplace_back(l, i);
        }

        vector<array<int, 3>> data; // (子数组与值，子数组 GCD，最小左端点)
        FenwickTree f(n);
        vector<long long> ans(queries.size());

        for (int i = 0; i < nums.size(); i++) {
            int x = nums[i];
            // 计算右端点为 i 的子数组与值和 GCD
            for (auto& [and_val, gcd_val, _] : data) {
                and_val &= x;
                gcd_val = gcd(gcd_val, x);
            }
            // x 单独一个数作为子数组
            data.push_back({x, x, i});

            // 原地去重（相同与值和 GCD 只保留最左边的）
            data.erase(ranges::unique(data, {}, [](auto& a) { return pair{a[0], a[1]}; }).begin(), data.end());

            int m = data.size();
            for (int k = 0; k < m; k++) {
                auto& [and_val, gcd_val, left] = data[k];
                // 对于左端点在 [left, right]，右端点为 i 的子数组，与值都是 and_val，GCD 都是 gcd_val
                if (and_val == gcd_val) {
                    int right = k + 1 < m ? data[k + 1][2] - 1 : i;
                    f.update(left + 1, right + 1, 1); // 树状数组的下标从 1 开始
                }
            }

            for (auto& [l, qid] : groups[i]) {
                ans[qid] = f.query(l + 1, i + 1); // 树状数组的下标从 1 开始
            }
        }

        return ans;
    }
};
```

```go [sol-Go]
// 支持区间加、区间求和
type fenwick [][2]int

func newFenwickTree(n int) fenwick {
	return make(fenwick, n+1)
}

func (t fenwick) _add(i, val int) {
	for iv := i * val; i < len(t); i += i & -i {
		t[i][0] += val
		t[i][1] += iv
	}
}

// a[l] 到 a[r] 都增加 val
// 1<=l<=r<=n
func (t fenwick) add(l, r, val int) {
	t._add(l, val)
	t._add(r+1, -val)
}

// 求前缀和 a[1] + ... + a[i]
// 1<=i<=n
func (t fenwick) pre(i0 int) int {
	var s0, s1 int
	for i := i0; i > 0; i &= i - 1 {
		s0 += t[i][0]
		s1 += t[i][1]
	}
	return (i0+1)*s0 - s1
}

// 求区间和 a[l] + ... + a[r]
// 1<=l<=r<=n
func (t fenwick) query(l, r int) int {
	return t.pre(r) - t.pre(l-1)
}

func countSubarrays(nums []int, queries [][]int) []int64 {
	n := len(nums)
	// 离线：把询问按照右端点分组
	type pair struct{ l, qid int }
	groups := make([][]pair, n)
	for i, q := range queries {
		l, r := q[0], q[1]
		groups[r] = append(groups[r], pair{l, i})
	}

	type tuple struct{ and, gcd, left int } // 子数组与值，子数组 GCD，最小左端点
	data := []tuple{}
	f := newFenwickTree(n)
	ans := make([]int64, len(queries))

	for i, x := range nums {
		// 计算右端点为 i 的子数组与值和 GCD
		for j := range data {
			data[j].and &= x
			data[j].gcd = gcd(data[j].gcd, x)
		}
		// x 单独一个数作为子数组
		data = append(data, tuple{x, x, i})
		// 原地去重（相同与值和 GCD 只保留最左边的）
		data = slices.CompactFunc(data, func(p, q tuple) bool {
			return p.and == q.and && p.gcd == q.gcd
		})

		for k, t := range data {
			// 对于左端点在 [t.left, right]，右端点为 i 的子数组，与值都是 t.and，GCD 都是 t.gcd
			if t.and == t.gcd {
				right := i
				if k < len(data)-1 {
					right = data[k+1].left - 1
				}
				f.add(t.left+1, right+1, 1) // 树状数组的下标从 1 开始
			}
		}

		for _, q := range groups[i] {
			ans[q.qid] = int64(f.query(q.l+1, i+1)) // 树状数组的下标从 1 开始
		}
	}

	return ans
}

func gcd(a, b int) int {
	for a != 0 {
		a, b = b%a, a
	}
	return b
}
```

#### 复杂度分析

- 时间复杂度：$\mathcal{O}((n\log U + q)\log n)$，其中 $n$ 是 $\textit{nums}$ 的长度，$q$ 是 $\textit{queries}$ 的长度，$U=\max(\textit{nums})$。有 $\mathcal{O}(n\log U)$ 次更新操作（原理见上一题的复杂度分析）和 $\mathcal{O}(q)$ 次查询操作，每次 $\mathcal{O}(\log n)$ 时间。
- 空间复杂度：$\mathcal{O}(n + q)$。`data` 长度为 $\mathcal{O}(\log U)$，由于 `data` 长度 $\le n$，所以 $\mathcal{O}(n + q + \log U) = \mathcal{O}(n+q)$。

## 专题训练

1. 位运算题单的「**AND/OR LogTrick**」和「**GCD LogTrick**」。
2. 数据结构题单的「**§8.4 Lazy 线段树（有区间更新）**」和「**专题：离线算法**」。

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
