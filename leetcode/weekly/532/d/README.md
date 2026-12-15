设前缀 $s[0,i]$ 不同字母的个数为 $\textit{p}_i$，后缀 $s[i,n-1]$ 不同字母的个数为 $\textit{q}_i$。其中 $n$ 是 $s$ 的长度。

随着 $i$ 的增大：

- 前缀 $s[0,i]$ 越长，字母越多，$\textit{p}_i$ 越大（或者不变）。
- 后缀 $s[i,n-1]$ 越短，字母越少，$\textit{q}_i$ 越小（或者不变）。

> 想象有两条函数曲线，一增一减。

所以：

- 如果 $p_i < \textit{q}_{i+1}$，那么对于更小的 $i$，$p_i$ 越小，$\textit{q}_{i+1}$ 越大，$p_i < \textit{q}_{i+1}$ 也成立。
- 如果 $p_i \ge \textit{q}_{i+1}$，那么对于更大的 $i$，同理 $p_i \ge \textit{q}_{i+1}$ 也成立。

据此，可以**二分猜答案**。关于二分算法的原理，请看 [二分查找 红蓝染色法【基础算法精讲 04】](https://www.bilibili.com/video/BV1AP41137w7/)。

现在问题变成：

- 给定 $i$，快速求出 $p_i$ 和 $q_{i+1}$，判断 $p_i \ge \textit{q}_{i+1}$ 是否成立。

如何快速求出 $p_i$ 和 $q_{i+1}$？

定义 $\textit{pre}[i]$ 表示前缀 $s[0,i]$ 的不同字母集合。这可以在从左到右遍历 $s$ 的过程中求出。

定义 $\textit{suf}[i]$ 表示后缀 $s[i,n-1]$ 的不同字母集合。这可以在从右到左遍历 $s$ 的过程中求出。

统计集合 $\textit{pre}[i]$ 和 $\textit{suf}[i+1]$ 的在 $\textit{queries}[j]$ 范围内的字母个数，即为 $p_i$ 和 $q_{i+1}$。

如果二分求出的 $i$ 满足 $p_i > q_{i+1}$（例如题目的示例 1），那么答案为 $-1$。

代码实现时，用二进制表示集合，用位运算实现集合操作，具体请看 [从集合论到位运算，常见位运算技巧分类总结](https://leetcode.cn/discuss/post/3571304/cong-ji-he-lun-dao-wei-yun-suan-chang-ji-enve/)。

## 细节

下面代码采用开区间二分。使用闭区间或者半闭半开区间也是可以的，喜欢哪种写法就用哪种。

- 开区间左端点初始值：$-1$。$i=-1$ 时 $\textit{pre}[i]$ 是空集，$p_i < \textit{q}_{i+1}$ 一定成立。
- 开区间右端点初始值：$n-1$。$i=n-1$ 时 $\textit{suf}[i+1]$ 是空集，$p_i \ge \textit{q}_{i+1}$ 一定成立。

> 对于开区间写法，简单来说 `check(mid) == true` 成立时更新的是谁，最后就返回谁。相比其他二分写法，开区间写法不需要思考加一减一等细节，更简单。推荐使用开区间写二分。

[本题视频讲解](https://www.bilibili.com/video/BV1LMC1z2Eiu/?t=20m1s)，欢迎点赞关注~

## 优化前

```py [sol-Python3]
class Solution:
    def balancedSplits(self, s: str, queries: list[str]) -> list[int]:
        ord_a = ord('a')
        s = [ord(ch) - ord_a for ch in s]
        n = len(s)
        pre = [0] * n
        pre[0] = 1 << s[0]
        for i in range(1, n):
            # 把集合 pre[i-1] 与集合 {s[i]} 合并，得到集合 pre[i]
            pre[i] = pre[i - 1] | 1 << s[i]

        suf = [0] * (n + 1)
        for i in range(n - 1, -1, -1):
            suf[i] = suf[i + 1] | 1 << s[i]

        def calc(q: str) -> int:
            l = ord(q[0]) - ord_a
            r = ord(q[1]) - ord_a + 1
            mask = ((1 << r) - 1) >> l << l  # 由 [l, r) 中的字母组成的集合
            i = bisect_left(range(n - 1), True, key=lambda i: 
                (pre[i] & mask).bit_count() >= (suf[i + 1] & mask).bit_count())
            if (pre[i] & mask).bit_count() > (suf[i + 1] & mask).bit_count():
                return -1
            return i

        return list(map(calc, queries))
```

```java [sol-Java]
class Solution {
    public int[] balancedSplits(String S, String[] queries) {
        char[] s = S.toCharArray();
        int n = s.length;
        int[] pre = new int[n];
        pre[0] = 1 << (s[0] - 'a');
        for (int i = 1; i < n; i++) {
            // 把集合 pre[i-1] 与集合 {s[i]-'a'} 合并，得到集合 pre[i]
            pre[i] = pre[i - 1] | 1 << (s[i] - 'a');
        }

        int[] suf = new int[n + 1];
        for (int i = n - 1; i >= 0; i--) {
            suf[i] = suf[i + 1] | 1 << (s[i] - 'a');
        }

        int[] ans = new int[queries.length];
        for (int k = 0; k < queries.length; k++) {
            int l = queries[k].charAt(0) - 'a';
            int r = queries[k].charAt(1) - 'a' + 1;
            int mask = ((1 << r) - 1) >> l << l; // 由 [l, r) 中的字母组成的集合

            int left = -1;
            int right = n - 1;
            while (left + 1 < right) {
                int mid = (left + right) >>> 1;
                if (Integer.bitCount(pre[mid] & mask) >= Integer.bitCount(suf[mid + 1] & mask)) {
                    right = mid;
                } else {
                    left = mid;
                }
            }
            int i = right;
            if (Integer.bitCount(pre[i] & mask) > Integer.bitCount(suf[i + 1] & mask)) {
                i = -1;
            }

            ans[k] = i;
        }
        return ans;
    }
}
```

```cpp [sol-C++]
class Solution {
public:
    vector<int> balancedSplits(string s, vector<string>& queries) {
        int n = s.size();
        vector<int> pre(n);
        pre[0] = 1 << (s[0] - 'a');
        for (int i = 1; i < n; i++) {
            // 把集合 pre[i-1] 与集合 {s[i]-'a'} 合并，得到集合 pre[i]
            pre[i] = pre[i - 1] | 1 << (s[i] - 'a');
        }

        vector<int> suf(n + 1);
        for (int i = n - 1; i >= 0; i--) {
            suf[i] = suf[i + 1] | 1 << (s[i] - 'a');
        }

        vector<int> ans(queries.size());
        for (int k = 0; k < queries.size(); k++) {
            int l = queries[k][0] - 'a';
            int r = queries[k][1] - 'a' + 1;
            int mask = ((1 << r) - 1) >> l << l; // 由 [l, r) 中的字母组成的集合

            int left = -1, right = n - 1;
            while (left + 1 < right) {
                int mid = left + (right - left) / 2;
                if (popcount(1u * (pre[mid] & mask)) >= popcount(1u * (suf[mid + 1] & mask))) {
                    right = mid;
                } else {
                    left = mid;
                }
            }
            int i = right;
            if (popcount(1u * (pre[i] & mask)) > popcount(1u * (suf[i + 1] & mask))) {
                i = -1;
            }

            ans[k] = i;
        }
        return ans;
    }
};
```

```go [sol-Go]
func balancedSplits(s string, queries []string) []int {
	n := len(s)
	pre := make([]int, n)
	pre[0] = 1 << (s[0] - 'a')
	for i := 1; i < n; i++ {
		// 把集合 pre[i-1] 与集合 {s[i]-'a'} 合并，得到集合 pre[i] 
		pre[i] = pre[i-1] | 1<<(s[i]-'a')
	}

	suf := make([]int, n+1)
	for i := n - 1; i >= 0; i-- {
		suf[i] = suf[i+1] | 1<<(s[i]-'a')
	}

	ans := make([]int, len(queries))
	for k, q := range queries {
		l, r := q[0]-'a', q[1]-'a'+1
		mask := (1<<r - 1) >> l << l // 由 [l, r) 中的字母组成的集合
		i := sort.Search(n-1, func(i int) bool {
			return bits.OnesCount(uint(pre[i]&mask)) >= bits.OnesCount(uint(suf[i+1]&mask))
		})
		if bits.OnesCount(uint(pre[i]&mask)) > bits.OnesCount(uint(suf[i+1]&mask)) {
			i = -1
		}
		ans[k] = i
	}
	return ans
}
```

#### 复杂度分析

- 时间复杂度：$\mathcal{O}(n + q\log n)$，其中 $n$ 是 $\textit{nums}$ 的长度，$q$ 是 $\textit{queries}$ 的长度。
- 空间复杂度：$\mathcal{O}(n)$。返回值不计入。

## 优化

由于小写字母只有 $26$ 种，所以只有 $\dfrac{26\times 27}{2} = 351$ 种不同的询问，可以用记忆化的方式避免重复运算。

```py [sol-Python3]
class Solution:
    def balancedSplits(self, s: str, queries: list[str]) -> list[int]:
        ord_a = ord('a')
        s = [ord(ch) - ord_a for ch in s]
        n = len(s)
        pre = [0] * n
        pre[0] = 1 << s[0]
        for i in range(1, n):
            # 把集合 pre[i-1] 与集合 {s[i]} 合并，得到集合 pre[i]
            pre[i] = pre[i - 1] | 1 << s[i]

        suf = [0] * (n + 1)
        for i in range(n - 1, -1, -1):
            suf[i] = suf[i + 1] | 1 << s[i]

        @cache  # 保存返回值，下次遇到相同的询问可以直接返回
        def calc(q: str) -> int:
            l = ord(q[0]) - ord_a
            r = ord(q[1]) - ord_a + 1
            mask = ((1 << r) - 1) >> l << l  # 由 [l, r) 中的字母组成的集合
            i = bisect_left(range(n - 1), True, key=lambda i: 
                (pre[i] & mask).bit_count() >= (suf[i + 1] & mask).bit_count())
            if (pre[i] & mask).bit_count() > (suf[i + 1] & mask).bit_count():
                return -1
            return i

        return list(map(calc, queries))
```

```java [sol-Java]
class Solution {
    public int[] balancedSplits(String S, String[] queries) {
        char[] s = S.toCharArray();
        int n = s.length;
        int[] pre = new int[n];
        pre[0] = 1 << (s[0] - 'a');
        for (int i = 1; i < n; i++) {
            // 把集合 pre[i-1] 与集合 {s[i]-'a'} 合并，得到集合 pre[i]
            pre[i] = pre[i - 1] | 1 << (s[i] - 'a');
        }

        int[] suf = new int[n + 1];
        for (int i = n - 1; i >= 0; i--) {
            suf[i] = suf[i + 1] | 1 << (s[i] - 'a');
        }

        int[] ans = new int[queries.length];
        int[][] memo = new int[26][26];
        for (int k = 0; k < queries.length; k++) {
            int l = queries[k].charAt(0) - 'a';
            int r = queries[k].charAt(1) - 'a';

            if (memo[l][r] == 0) {
                int mask = ((1 << (r + 1)) - 1) >> l << l; // 由 [l, r] 中的字母组成的集合
                int left = -1;
                int right = n - 1;
                while (left + 1 < right) {
                    int mid = (left + right) >>> 1;
                    if (Integer.bitCount(pre[mid] & mask) >= Integer.bitCount(suf[mid + 1] & mask)) {
                        right = mid;
                    } else {
                        left = mid;
                    }
                }
                int i = right;
                if (Integer.bitCount(pre[i] & mask) > Integer.bitCount(suf[i + 1] & mask)) {
                    i = -1;
                }
                memo[l][r] = i + 2; // 保证我们保存的是正数
            }

            ans[k] = memo[l][r] - 2;
        }
        return ans;
    }
}
```

```cpp [sol-C++]
class Solution {
public:
    vector<int> balancedSplits(string s, vector<string>& queries) {
        int n = s.size();
        vector<int> pre(n);
        pre[0] = 1 << (s[0] - 'a');
        for (int i = 1; i < n; i++) {
            // 把集合 pre[i-1] 与集合 {s[i]-'a'} 合并，得到集合 pre[i]
            pre[i] = pre[i - 1] | 1 << (s[i] - 'a');
        }

        vector<int> suf(n + 1);
        for (int i = n - 1; i >= 0; i--) {
            suf[i] = suf[i + 1] | 1 << (s[i] - 'a');
        }

        vector<int> ans(queries.size());
        int memo[26][26]{};
        for (int k = 0; k < queries.size(); k++) {
            int l = queries[k][0] - 'a';
            int r = queries[k][1] - 'a';

            int& res = memo[l][r];
            if (res == 0) {
                int mask = ((1 << (r + 1)) - 1) >> l << l; // 由 [l, r] 中的字母组成的集合
                int left = -1, right = n - 1;
                while (left + 1 < right) {
                    int mid = left + (right - left) / 2;
                    if (popcount(1u * (pre[mid] & mask)) >= popcount(1u * (suf[mid + 1] & mask))) {
                        right = mid;
                    } else {
                        left = mid;
                    }
                }
                int i = right;
                if (popcount(1u * (pre[i] & mask)) > popcount(1u * (suf[i + 1] & mask))) {
                    i = -1;
                }
                res = i + 2; // 保证我们保存的是正数
            }

            ans[k] = res - 2;
        }
        return ans;
    }
};
```

```go [sol-Go]
func balancedSplits(s string, queries []string) []int {
	n := len(s)
	pre := make([]int, n)
	pre[0] = 1 << (s[0] - 'a')
	for i := 1; i < n; i++ {
		// 把集合 pre[i-1] 与集合 {s[i]-'a'} 合并，得到集合 pre[i] 
		pre[i] = pre[i-1] | 1<<(s[i]-'a')
	}

	suf := make([]int, n+1)
	for i := n - 1; i >= 0; i-- {
		suf[i] = suf[i+1] | 1<<(s[i]-'a')
	}

	ans := make([]int, len(queries))
	memo := [26][26]int{}
	for k, q := range queries {
		l, r := q[0]-'a', q[1]-'a'
		if memo[l][r] == 0 {
			mask := (1<<(r+1) - 1) >> l << l // 由 [l, r] 中的字母组成的集合
			i := sort.Search(n-1, func(i int) bool {
				return bits.OnesCount(uint(pre[i]&mask)) >= bits.OnesCount(uint(suf[i+1]&mask))
			})
			if bits.OnesCount(uint(pre[i]&mask)) > bits.OnesCount(uint(suf[i+1]&mask)) {
				i = -1
			}
			memo[l][r] = i + 2 // 保证我们保存的是正数
		}
		ans[k] = memo[l][r] - 2
	}
	return ans
}
```

#### 复杂度分析

- 时间复杂度：$\mathcal{O}(n + q + \min(q, |\Sigma|^2)\log n)$，其中 $n$ 是 $\textit{nums}$ 的长度，$q$ 是 $\textit{queries}$ 的长度，$|\Sigma|=26$ 是字符集合的大小。
- 空间复杂度：$\mathcal{O}(n + \min(q, |\Sigma|^2))$。返回值不计入。

**注**：在从左到右遍历 $s$ 的过程中，不同字母个数只会变大（或者不变），所以至多有 $26$ 个不同的 $\textit{pre}$。同理，至多有 $26$ 个不同的 $\textit{suf}$（不算 $\textit{suf}[n]=0$）。所以二分只需考虑 $52$ 个位置，时间复杂度可以优化为 $\mathcal{O}(n + q + \min(q, |\Sigma|^2)\log |\Sigma|)$。

## 专题训练

见下面动态规划题单的「**专题：前后缀分解**」。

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
