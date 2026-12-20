## 题意

有一个 $n$ 行 $3$ 列的网格，起点是第一行，终点是最后一行。

每一步可以从 $(i,j)$ 移动到 $(i+1,c)$。

- 如果 $c\ne j$，那么支付 $\textit{transitionCost}[j][c]$。
- 如果 $c = j$（也就是直着往下走），设我们连续直着往下走了 $k$ 步（包括当前这一步），那么需要支付 $\textit{decay}[c]\cdot k$。

得分为 $(路径格子值之和 - 支付之和)$。

返回最大得分。

## 方法一：二维 DP + 枚举 k

类似 [64. 最小路径和](https://leetcode.cn/problems/minimum-path-sum/)，定义 $f[i][j]$ 表示从起点移动到 $(i,j)$ 的最大得分。

枚举直着移动的起始行是 $x = 0,1,2,\ldots,i$ 行。

那么连续直着往下走了 $k = i-x$ 步。一共支付

$$
\textit{decay}[j]\cdot(1+2+\cdots+k) = \textit{decay}[j]\cdot \dfrac{k(k+1)}{2} = \textit{decay}[j]\cdot \dfrac{(i-x)(i-x+1)}{2}
$$

如果 $x>0$，枚举我们从 $(x-1,p)$（$p\ne j$）移动过来，问题变成从起点移动到 $(x-1,p)$ 的最大得分，即 $f[x-1][p]$，减去 $\textit{transitionCost}[p][j]$。

定义

$$
g(x,j) =
\begin{cases} 
0, & x = 0     \\
\max\limits_{\substack{p\in [0,2] \\ p\ne j}} f[x-1][p] - \textit{transitionCost}[p][j], & x > 0     \\
\end{cases}
$$

设 $\textit{events}$ 的 $j$ 列的 [前缀和](https://leetcode.cn/problems/range-sum-query-immutable/solution/qian-zhui-he-ji-qi-kuo-zhan-fu-ti-dan-py-vaar/) 为 $s_j$，那么从 $x$ 行到 $i$ 行的格子值之和为 $s_j[i+1] - s_j[x]$。

转移方程为

$$
f[i][j] = \max_{x = 0}^{i} \left\{g(x,j) + s_j[i+1] - s_j[x] - \textit{decay}[j]\cdot \dfrac{(i-x)(i-x+1)}{2} \right\}
$$

答案为 $\max(f[n-1])$。

```py [sol-Python3]
class Solution:
    def maxScore(self, events: list[list[int]], transitionCost: list[list[int]], decay: list[int]) -> int:
        n = len(events)
        s = [[0] * 3 for _ in range(n + 1)]
        f = [[0] * 3 for _ in range(n)]
        for i, row in enumerate(events):
            for j, score in enumerate(row):
                s[i + 1][j] = s[i][j] + score
                res = -inf
                for x in range(i + 1):
                    r = s[i + 1][j] - s[x][j] - (i - x) * (i - x + 1) // 2 * decay[j]
                    if x > 0:
                        mx = -inf
                        for p in range(3):
                            if p != j:
                                mx = max(mx, f[x - 1][p] - transitionCost[p][j])
                        r += mx
                    res = max(res, r)
                f[i][j] = res
        return max(f[-1])
```

```java [sol-Java]
class Solution {
    public long maxScore(int[][] events, int[][] transitionCost, int[] decay) {
        int n = events.length;
        long[][] s = new long[n + 1][3];
        long[][] f = new long[n][3];
        for (int i = 0; i < n; i++) {
            for (int j = 0; j < 3; j++) {
                s[i + 1][j] = s[i][j] + events[i][j];
                long res = Long.MIN_VALUE;
                for (int x = 0; x <= i; x++) {
                    long r = s[i + 1][j] - s[x][j] - (long) (i - x) * (i - x + 1) / 2 * decay[j];
                    if (x > 0) {
                        long mx = Long.MIN_VALUE;
                        for (int p = 0; p < 3; p++) {
                            if (p != j) {
                                mx = Math.max(mx, f[x - 1][p] - transitionCost[p][j]);
                            }
                        }
                        r += mx;
                    }
                    res = Math.max(res, r);
                }
                f[i][j] = res;
            }
        }
        return Math.max(Math.max(f[n - 1][0], f[n - 1][1]), f[n - 1][2]);
    }
}
```

```cpp [sol-C++]
class Solution {
public:
    long long maxScore(vector<vector<int>>& events, vector<vector<int>>& transitionCost, vector<int>& decay) {
        int n = events.size();
        vector<array<long long, 3>> s(n + 1), f(n);
        for (int i = 0; i < n; i++) {
            for (int j = 0; j < 3; j++) {
                s[i + 1][j] = s[i][j] + events[i][j];
                long long res = LLONG_MIN;
                for (int x = 0; x <= i; x++) {
                    long long r = s[i + 1][j] - s[x][j] - 1LL * (i - x) * (i - x + 1) / 2 * decay[j];
                    if (x > 0) {
                        long long mx = LLONG_MIN;
                        for (int p = 0; p < 3; p++) {
                            if (p != j) {
                                mx = max(mx, f[x - 1][p] - transitionCost[p][j]);
                            }
                        }
                        r += mx;
                    }
                    res = max(res, r);
                }
                f[i][j] = res;
            }
        }
        return ranges::max(f[n - 1]);
    }
};
```

```go [sol-Go]
func maxScore(events [][]int, transitionCost [][]int, decay []int) int64 {
	n := len(events)
	s := make([][3]int, n+1)
	f := make([][3]int, n)
	for i, row := range events {
		for j, score := range row {
			s[i+1][j] = s[i][j] + score
			res := math.MinInt
			for x := range i + 1 {
				r := s[i+1][j] - s[x][j] - (i-x)*(i-x+1)/2*decay[j]
				if x > 0 {
					mx := math.MinInt
					for p := range 3 {
						if p != j {
							mx = max(mx, f[x-1][p]-transitionCost[p][j])
						}
					}
					r += mx
				}
				res = max(res, r)
			}
			f[i][j] = res
		}
	}
	return int64(slices.Max(f[n-1][:]))
}
```

#### 复杂度分析

- 时间复杂度：$\mathcal{O}(n^2)$，其中 $n$ 是 $\textit{events}$ 的长度。
- 空间复杂度：$\mathcal{O}(n)$。

## 方法二：斜率优化 DP

[斜率优化原理](https://leetcode.cn/problems/minimum-partition-score/solutions/3893573/hua-fen-xing-dp-xie-lu-you-hua-tu-bao-yo-5cb0/)。

设 $d = \textit{decay}[j]$。

把转移方程中的括号展开，得

$$
\begin{aligned}
f[i][j] &= \max_{x = 0}^{i} \left\{g(x,j) + s_j[i+1] - s_j[x] - d \dfrac{i(i+1)}{2} - d \dfrac{x(x-1)}{2} + dix \right\}         \\
        &= s_j[i+1] - d \dfrac{i(i+1)}{2} + \max_{x = 0}^{i} \left\{g(x,j) - s_j[x] - d \dfrac{x(x-1)}{2} + dix \right\}           \\
\end{aligned}
$$

把其中的

$$
g(x,j) - s_j[x] - d \dfrac{x(x-1)}{2} + dix
$$

改成点积的形式，这样我们能得到来自几何意义上的观察。

设向量 $\mathbf{v}_x = \left(dx, g(x,j) - s_j[x] - d \dfrac{x(x-1)}{2}\right)$。

设向量 $\mathbf{p} = (i, 1)$。

那么我们求的是

$$
\max_{x=0}^{i} \mathbf{p}\cdot \mathbf{v}_x
$$

用单调队列维护 $\mathbf{v}_x$ 的**上凸包**，即可快速求出上式，详见上面贴的斜率优化原理讲解。

本题有三列，需要维护三个上凸包。

```py [sol-Python3]
# 注：由于把运算封装到了单独的方法，跑得比较慢，直接把计算逻辑写在 DP 中更快
class Vec:
    __slots__ = 'x', 'y'

    def __init__(self, x: int, y: int):
        self.x = x
        self.y = y

    def __sub__(self, b: "Vec") -> "Vec":
        return Vec(self.x - b.x, self.y - b.y)

    def det(self, b: "Vec") -> int:
        return self.x * b.y - self.y * b.x

    def dot(self, b: "Vec") -> int:
        return self.x * b.x + self.y * b.y


class Solution:
    def maxScore(self, events: list[list[int]], transitionCost: list[list[int]], decay: list[int]) -> int:
        n = len(events)
        s = [[0] * 3 for _ in range(n + 1)]
        f = [[0] * 3 for _ in range(n)]
        qs = [deque() for _ in range(3)]

        for i, row in enumerate(events):
            for j, score in enumerate(row):
                s[i + 1][j] = s[i][j] + score
                if i > 0:
                    g = max(f[i - 1][p] - transitionCost[p][j] for p in range(3) if p != j)
                else:
                    g = 0

                # 本题 x 最大可以是 i，所以要先入队
                d = decay[j]
                v = Vec(d * i, g - s[i][j] - d * i * (i - 1) // 2)
                q = qs[j]
                while len(q) > 1 and (q[-1] - q[-2]).det(v - q[-1]) >= 0:
                    q.pop()
                q.append(v)

                p = Vec(i, 1)
                while len(q) > 1 and p.dot(q[0]) <= p.dot(q[1]):
                    q.popleft()

                f[i][j] = s[i + 1][j] - d * i * (i + 1) // 2 + p.dot(q[0])

        return max(f[-1])
```

```java [sol-Java]
class Solution {
    private static class Vec {
        long x;
        long y;

        Vec(long x, long y) {
            this.x = x;
            this.y = y;
        }
    }

    private Vec sub(Vec a, Vec b) {
        return new Vec(a.x - b.x, a.y - b.y);
    }

    private long dot(Vec a, Vec b) {
        return a.x * b.x + a.y * b.y;
    }

    private long det(Vec a, Vec b) {
        return a.x * b.y - a.y * b.x;
    }

    public long maxScore(int[][] events, int[][] transitionCost, int[] decay) {
        int n = events.length;
        long[][] s = new long[n + 1][3];
        long[][] f = new long[n][3];
        Vec[][] qs = new Vec[3][n];
        int[] head = new int[3];
        int[] tail = new int[3];

        for (int i = 0; i < n; i++) {
            for (int j = 0; j < 3; j++) {
                s[i + 1][j] = s[i][j] + events[i][j];
                long g = 0;
                if (i > 0) {
                    g = Long.MIN_VALUE;
                    for (int p = 0; p < 3; p++) {
                        if (p != j) {
                            g = Math.max(g, f[i - 1][p] - transitionCost[p][j]);
                        }
                    }
                }

                // 本题 x 最大可以是 i，所以要先入队
                long d = decay[j];
                Vec v = new Vec(d * i, g - s[i][j] - d * i * (i - 1) / 2);
                Vec[] q = qs[j];
                while (tail[j] - head[j] > 1 && det(sub(q[tail[j] - 1], q[tail[j] - 2]), sub(v, q[tail[j] - 1])) >= 0) {
                    tail[j]--;
                }
                q[tail[j]++] = v;

                Vec p = new Vec(i, 1);
                while (tail[j] - head[j] > 1 && dot(p, q[head[j]]) <= dot(p, q[head[j] + 1])) {
                    head[j]++;
                }

                f[i][j] = s[i + 1][j] - d * i * (i + 1) / 2 + dot(p, q[head[j]]);
            }
        }

        return Math.max(Math.max(f[n - 1][0], f[n - 1][1]), f[n - 1][2]);
    }
}
```

```cpp [sol-C++]
struct vec {
    long long x, y;
};

vec sub(vec a, vec b) {
    return vec{a.x - b.x, a.y - b.y};
}

long long dot(vec a, vec b) {
    return a.x * b.x + a.y * b.y;
}

// 注：如果乘法会溢出，用 __int128
long long det(vec a, vec b) {
    return a.x * b.y - a.y * b.x;
}

class Solution {
public:
    long long maxScore(vector<vector<int>>& events, vector<vector<int>>& transitionCost, vector<int>& decay) {
        int n = events.size();
        vector<array<long long, 3>> s(n + 1), f(n);
        array<deque<vec>, 3> qs;

        for (int i = 0; i < n; i++) {
            for (int j = 0; j < 3; j++) {
                s[i + 1][j] = s[i][j] + events[i][j];
                long long g = 0;
                if (i > 0) {
                    g = LLONG_MIN;
                    for (int p = 0; p < 3; p++) {
                        if (p != j) {
                            g = max(g, f[i - 1][p] - transitionCost[p][j]);
                        }
                    }
                }

                // 本题 x 最大可以是 i，所以要先入队
                long long d = decay[j];
                vec v = {d * i, g - s[i][j] - d * i * (i - 1) / 2};
                auto& q = qs[j];
                while (q.size() > 1 && det(sub(q.back(), q[q.size() - 2]), sub(v, q.back())) >= 0) {
                    q.pop_back();
                }
                q.push_back(v);

                vec p = {i, 1};
                while (q.size() > 1 && dot(p, q[0]) <= dot(p, q[1])) {
                    q.pop_front();
                }

                f[i][j] = s[i + 1][j] - d * i * (i + 1) / 2 + dot(p, q.front());
            }
        }

        return ranges::max(f[n - 1]);
    }
};
```

```go [sol-Go]
type vec struct{ x, y int }

func (a vec) sub(b vec) vec { return vec{a.x - b.x, a.y - b.y} }
func (a vec) dot(b vec) int { return a.x*b.x + a.y*b.y }
func (a vec) det(b vec) int { return a.x*b.y - a.y*b.x }

func maxScore(events [][]int, transitionCost [][]int, decay []int) int64 {
	n := len(events)
	s := make([][3]int, n+1)
	f := make([][3]int, n)
	qs := [3][]vec{}
	for i, row := range events {
		for j, score := range row {
			s[i+1][j] = s[i][j] + score
			g := 0
			if i > 0 {
				g = math.MinInt
				for p := range 3 {
					if p != j {
						g = max(g, f[i-1][p]-transitionCost[p][j])
					}
				}
			}

			// 本题 x 最大可以是 i，所以要先入队
			d := decay[j]
			v := vec{d * i, g - s[i][j] - d*i*(i-1)/2}
			q := qs[j]
			for len(q) > 1 && q[len(q)-1].sub(q[len(q)-2]).det(v.sub(q[len(q)-1])) >= 0 {
				q = q[:len(q)-1]
			}
			q = append(q, v)

			p := vec{i, 1}
			for len(q) > 1 && p.dot(q[0]) <= p.dot(q[1]) {
				q = q[1:]
			}

			f[i][j] = s[i+1][j] - d*i*(i+1)/2 + p.dot(q[0])
			qs[j] = q
		}
	}
	return int64(slices.Max(f[n-1][:]))
}
```

#### 复杂度分析

- 时间复杂度：$\mathcal{O}(n)$，其中 $n$ 是 $\textit{events}$ 的长度。
- 空间复杂度：$\mathcal{O}(n)$。

## 专题训练

见下面动态规划题单的「**二、网格图 DP**」和「**§11.7 斜率优化 DP**」。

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
