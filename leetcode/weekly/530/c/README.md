本题是 [1235. 规划兼职工作](https://leetcode.cn/problems/maximum-profit-in-job-scheduling/) 的进阶版本，下面接着 [我的题解](https://leetcode.cn/problems/maximum-profit-in-job-scheduling/solutions/1913089/dong-tai-gui-hua-er-fen-cha-zhao-you-hua-zkcg/) 继续讲。

本质上来说，我们要从 $\textit{revenue}$ 中选一个合法子序列（满足距离约束），把其中至多一个数乘以 $\textit{boost}$，求所选元素之和的最大值。

在从左到右选数的过程中，我们会经历三个阶段：

1. 尚未用过 $\textit{boost}$。
2. 上一个选的数乘了 $\textit{boost}$。
3. 已经用过 $\textit{boost}$。

于是，在 1235 题的基础上，增加一个维度 $j=0,1,2$，定义：

- $f[i+1][0]$ 表示在 $[0,i]$ 中选一个合法子序列，没用过 $\textit{boost}$，所选元素之和的最大值。
- $f[i+1][1]$ 表示在 $[0,i]$ 中选一个合法子序列，把子序列的最后一个数乘以 $\textit{boost}$，所选元素之和的最大值。
- $f[i+1][2]$ 表示在 $[0,i]$ 中选一个合法子序列，没用过 $\textit{boost}$，或者之前用过 $\textit{boost}$（没用在子序列最后一个数上），所选元素之和的最大值。

讨论 $\textit{revenue}[i]$ **选或不选**：

- 不选，问题变成在 $[0,i-1]$ 中选一个合法子序列，所选元素之和的最大值，即 $f[i+1][j] = f[i][j]$。
- 选，设 $k$ 是满足 $\textit{position}[i] - \textit{position}[k]\ge \textit{gap}$ 的最大下标（如果不存在则为 $-1$），设 $k_2$ 是满足 $\textit{position}[i] - \textit{position}[k]\ge 2\cdot\textit{gap}$ 的最大下标（如果不存在则为 $-1$），那么问题变成在 $[0,k]$ 中选一个合法子序列，所选元素之和的最大值，即 $f[k+1][j]$；在 $[0,k_2]$ 中选一个合法子序列，所选元素之和的最大值，即 $f[k_2+1][j]$。
    - 对于 $j=0$，从 $f[k+1][0]$ 转移过来，即 $f[i+1][0] = f[k+1][0] + \textit{revenue}[i]$。
    - 对于 $j=1$，从 $f[k_2+1][0]$ 转移过来，即 $f[i+1][1] = f[k_2+1][0] + \textit{boost}\cdot \textit{revenue}[i]$。
    - 对于 $j=2$，如果子序列上一个数没用 $\textit{boost}$，则从 $f[k+1][2]$ 转移过来，否则从 $f[k_2+1][1]$ 转移过来，二者取最大值，即 $f[i+1][2] = \max(f[k+1][2],f[k_2+1][1]) + \textit{revenue}[i]$。

选或不选取最大值，即为 $f[i+1][j]$。

初始值：$f[0][j] = 0$。注：本题没有负数，无需初始化成 $-\infty$。

答案：$\max(f[n][1],f[n][2])$。由于 $f[n][2]$ 包含了不用 $\textit{boost}$ 的方案，所以 $f[n][2]\ge f[n][0]$。

[本题视频讲解](https://www.bilibili.com/video/BV1ou1jzgEXC/?t=4m46s)，欢迎点赞关注~

## 写法一：二分查找

```py [sol-Python3]
class Solution:
    def maxRevenue(self, positions: list[int], revenue: list[int], gap: int, boost: int) -> int:
        n = len(positions)
        f = [[0] * 3 for _ in range(n + 1)]

        for i, (p, r) in enumerate(zip(positions, revenue)):
            k = bisect_right(positions, p - gap, hi=i)
            k2 = bisect_right(positions, p - gap * 2, hi=i)
            # 状态转移中，为什么是 k 不是 k+1：上面算出了 > p-gap 的下标，-1 后得到 <= p-gap 的下标，但由于转移方程中还要 +1，抵消了
            f[i + 1][0] = max(f[i][0], f[k][0] + r)
            f[i + 1][1] = max(f[i][1], f[k2][0] + boost * r)
            f[i + 1][2] = max(f[i][2], f[k][2] + r, f[k2][1] + r)

        return max(f[n][1], f[n][2])
```

```java [sol-Java]
class Solution {
    public long maxRevenue(int[] positions, int[] revenue, int gap, int boost) {
        int n = positions.length;
        long[][] f = new long[n + 1][3];

        for (int i = 0; i < n; i++) {
            int p = positions[i];
            // positions 没有重复元素，可以用库函数二分
            int k = Arrays.binarySearch(positions, 0, i, p - gap + 1);
            if (k < 0) k = ~k; // 见 Arrays.binarySearch 源码
            int k2 = Arrays.binarySearch(positions, 0, i, p - gap * 2 + 1);
            if (k2 < 0) k2 = ~k2;
            int r = revenue[i];
            // 状态转移中，为什么是 k 不是 k+1：上面算出了 > p-gap 的下标，-1 后得到 <= p-gap 的下标，但由于转移方程中还要 +1，抵消了
            f[i + 1][0] = Math.max(f[i][0], f[k][0] + r);
            f[i + 1][1] = Math.max(f[i][1], f[k2][0] + (long) boost * r);
            f[i + 1][2] = Math.max(f[i][2], Math.max(f[k][2], f[k2][1]) + r);
        }

        return Math.max(f[n][1], f[n][2]);
    }
}
```

```cpp [sol-C++]
class Solution {
public:
    long long maxRevenue(vector<int>& positions, vector<int>& revenue, int gap, int boost) {
        int n = positions.size();
        vector<array<long long, 3>> f(n + 1);

        for (int i = 0; i < n; i++) {
            int p = positions[i];
            int k = upper_bound(positions.begin(), positions.begin() + i, p - gap) - positions.begin();
            int k2 = upper_bound(positions.begin(), positions.begin() + i, p - gap * 2) - positions.begin();
            int r = revenue[i];
            // 状态转移中，为什么是 k 不是 k+1：上面算出了 > p-gap 的下标，-1 后得到 <= p-gap 的下标，但由于转移方程中还要 +1，抵消了
            f[i + 1][0] = max(f[i][0], f[k][0] + r);
            f[i + 1][1] = max(f[i][1], f[k2][0] + 1LL * boost * r);
            f[i + 1][2] = max(f[i][2], max(f[k][2], f[k2][1]) + r);
        }

        return max(f[n][1], f[n][2]);
    }
};
```

```go [sol-Go]
func maxRevenue(positions []int, revenue []int, gap int, boost int) int64 {
	n := len(positions)
	f := make([][3]int, n+1)

	for i, p := range positions {
		k := sort.SearchInts(positions[:i], p-gap+1)
		k2 := sort.SearchInts(positions[:i], p-gap*2+1)
		r := revenue[i]
		// 状态转移中，为什么是 k 不是 k+1：上面算出了 > p-gap 的下标，-1 后得到 <= p-gap 的下标，但由于转移方程中还要 +1，抵消了
		f[i+1][0] = max(f[i][0], f[k][0]+r)
		f[i+1][1] = max(f[i][1], f[k2][0]+boost*r)
		f[i+1][2] = max(f[i][2], max(f[k][2], f[k2][1])+r)
	}

	return int64(max(f[n][1], f[n][2]))
}
```

#### 复杂度分析

- 时间复杂度：$\mathcal{O}(n\log n)$，其中 $n$ 是 $\textit{positions}$ 的长度。
- 空间复杂度：$\mathcal{O}(n)$。

## 写法二：三指针

```py [sol-Python3]
class Solution:
    def maxRevenue(self, positions: list[int], revenue: list[int], gap: int, boost: int) -> int:
        n = len(positions)
        f = [[0] * 3 for _ in range(n + 1)]
        k = k2 = 0

        for i, (p, r) in enumerate(zip(positions, revenue)):
            while positions[k] <= p - gap:
                k += 1
            while positions[k2] <= p - gap * 2:
                k2 += 1
            f[i + 1][0] = max(f[i][0], f[k][0] + r)
            f[i + 1][1] = max(f[i][1], f[k2][0] + boost * r)
            f[i + 1][2] = max(f[i][2], f[k][2] + r, f[k2][1] + r)

        return max(f[n][1], f[n][2])
```

```java [sol-Java]
class Solution {
    public long maxRevenue(int[] positions, int[] revenue, int gap, int boost) {
        int n = positions.length;
        long[][] f = new long[n + 1][3];
        int k = 0;
        int k2 = 0;

        for (int i = 0; i < n; i++) {
            int p = positions[i];
            while (positions[k] <= p - gap) {
                k++;
            }
            while (positions[k2] <= p - gap * 2) {
                k2++;
            }
            int r = revenue[i];
            f[i + 1][0] = Math.max(f[i][0], f[k][0] + r);
            f[i + 1][1] = Math.max(f[i][1], f[k2][0] + (long) boost * r);
            f[i + 1][2] = Math.max(f[i][2], Math.max(f[k][2], f[k2][1]) + r);
        }

        return Math.max(f[n][1], f[n][2]);
    }
}
```

```cpp [sol-C++]
class Solution {
public:
    long long maxRevenue(vector<int>& positions, vector<int>& revenue, int gap, int boost) {
        int n = positions.size();
        vector<array<long long, 3>> f(n + 1);
        int k = 0, k2 = 0;

        for (int i = 0; i < n; i++) {
            int p = positions[i];
            while (positions[k] <= p - gap) {
                k++;
            }
            while (positions[k2] <= p - gap * 2) {
                k2++;
            }
            int r = revenue[i];
            f[i + 1][0] = max(f[i][0], f[k][0] + r);
            f[i + 1][1] = max(f[i][1], f[k2][0] + 1LL * boost * r);
            f[i + 1][2] = max(f[i][2], max(f[k][2], f[k2][1]) + r);
        }

        return max(f[n][1], f[n][2]);
    }
};
```

```go [sol-Go]
func maxRevenue(positions []int, revenue []int, gap int, boost int) int64 {
	n := len(positions)
	f := make([][3]int, n+1)
	k, k2 := 0, 0

	for i, p := range positions {
		for positions[k] <= p-gap {
			k++
		}
		for positions[k2] <= p-gap*2 {
			k2++
		}
		r := revenue[i]
		f[i+1][0] = max(f[i][0], f[k][0]+r)
		f[i+1][1] = max(f[i][1], f[k2][0]+boost*r)
		f[i+1][2] = max(f[i][2], max(f[k][2], f[k2][1])+r)
	}

	return int64(max(f[n][1], f[n][2]))
}
```

#### 复杂度分析

- 时间复杂度：$\mathcal{O}(n)$，其中 $n$ 是 $\textit{positions}$ 的长度。
- 空间复杂度：$\mathcal{O}(n)$。

## 附：二分查找常用转化表

| **需求**  | **写法**  |  **如果不存在** | 
|---|---|---|
| $\ge x$ 的第一个元素的下标  | $\texttt{lowerBound}(\textit{nums},x)$  | 结果为 $n$ |
| $> x$ 的第一个元素的下标 | $\texttt{lowerBound}(\textit{nums},x+1)$  | 结果为 $n$ |
| $< x$ 的最后一个元素的下标  | $\texttt{lowerBound}(\textit{nums},x)-1$  | 结果为 $-1$ |
| $\le x$ 的最后一个元素的下标  | $\texttt{lowerBound}(\textit{nums},x+1)-1$  | 结果为 $-1$ |

## 思考题

额外输入整数 $k$，表示至多建造 $k$ 个数字广告牌（本题相当于 $k=1$）。返回所能获得的最大总收益。

欢迎在评论区分享你的思路/代码。

## 专题训练

见下面动态规划题单的「**六、状态机 DP**」。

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
