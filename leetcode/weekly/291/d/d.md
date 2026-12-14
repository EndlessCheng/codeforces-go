## 方法一：贡献法

考虑每个 $s[i]$ 对答案的贡献。

示例 1 的 $s = \texttt{abbca}$，计算过程如下：

- $s[0] = \texttt{a}$ 在子串 $\texttt{a},\texttt{ab},\texttt{abb},\texttt{abbc}$ 中都只出现一次，在 $\texttt{abbca}$ 中出现两次。为避免重复统计，人为规定，**只考虑第一个字母的贡献**。换句话说，$\texttt{abbca}$ 中的 $\texttt{a}$ 对答案的贡献算在 $s[0]$ 头上。
- $s[1] = \texttt{b}$ 对答案的贡献，等于包含 $s[1]$ 的子串个数。左端点为 $0,1$，右端点为 $1,2,3,4$ 的子串都包含 $s[1]$，这样的子串有 $2\times 4 = 8$ 个。
- $s[2] = \texttt{b}$ 对答案的贡献，等于包含 $s[2]$ 但不包含 $s[1]$ 的子串个数。这些子串是左端点为 $2$，右端点为 $2,3,4$ 的子串，有 $1\times 3 = 3$ 个。例如子串 $\texttt{abb}$ 中的 $\texttt{b}$ 对答案的贡献是 $1$，我们已经在 $s[1]$ 把这个贡献加到答案中了，所以 $s[2]$ 不能统计左端点小于 $2$ 的子串，否则就重复统计了。
- $s[3] = \texttt{c}$ 对答案的贡献，等于包含 $s[3]$ 的子串个数。左端点为 $0,1,2,3$，右端点为 $3,4$ 的子串都包含 $s[3]$，这样的子串有 $4\times 2 = 8$ 个。
- $s[4] = \texttt{a}$ 对答案的贡献，等于包含 $s[4]$ 但不包含 $s[0]$ 的子串个数。这些子串是左端点为 $1,2,3,4$，右端点为 $4$ 的子串，有 $4\times 1 = 4$ 个。
- 答案为所有 $s[i]$ 的贡献之和，即 $5 + 8 + 3 + 8 + 4 = 28$。

一般地，设 $s[i]$ 上一次出现的下标为 $\textit{last}[s[i]]$，如果不存在则为 $-1$。子串的左端点可以从 $\textit{last}[s[i]]+1$ 到 $i$，这有 $i-\textit{last}[s[i]]$ 个；子串的右端点可以从 $i$ 到 $n-1$，这有 $n-i$ 个。根据乘法原理，$s[i]$ 对答案的贡献为

$$
(i-\textit{last}[s[i]]) \cdot (n-i)
$$

```py [sol-Python3]
class Solution:
    def appealSum(self, s: str) -> int:
        last = {}
        n = len(s)
        ans = 0
        for i, ch in enumerate(s):
            ans += (i - last.get(ch, -1)) * (n - i)
            last[ch] = i
        return ans
```

```java [sol-Java]
class Solution {
    public long appealSum(String s) {
        int[] last = new int[26];
        Arrays.fill(last, -1);
        int n = s.length();
        long ans = 0;
        for (int i = 0; i < n; i++) {
            int ch = s.charAt(i) - 'a';
            ans += (long) (i - last[ch]) * (n - i);
            last[ch] = i;
        }
        return ans;
    }
}
```

```cpp [sol-C++]
class Solution {
public:
    long long appealSum(string s) {
        int last[26]{};
        ranges::fill(last, -1);
        int n = s.size();
        long long ans = 0;
        for (int i = 0; i < n; i++) {
            int ch = s[i] - 'a';
            ans += 1LL * (i - last[ch]) * (n - i);
            last[ch] = i;
        }
        return ans;
    }
};
```

```go [sol-Go]
func appealSum(s string) (ans int64) {
	last := [26]int{}
	for i := range last {
		last[i] = -1
	}
	n := len(s)
	for i, ch := range s {
		ch -= 'a'
		ans += int64(i-last[ch]) * int64(n-i)
		last[ch] = i
	}
	return
}
```

#### 复杂度分析

- 时间复杂度：$\mathcal{O}(n)$，其中 $n$ 为 $s$ 的长度。
- 空间复杂度：$\mathcal{O}(|\Sigma|)$，其中 $|\Sigma|=26$ 是字符集合的大小。

## 方法二：增量法

假设我们算出了以 $s[i-1]$ 结尾的子串的引力值之和，能否 $\mathcal{O}(1)$ 得到以 $s[i]$ 结尾的子串的引力值之和？

想一想，如果把 $s[i]$ 添加到以 $s[i-1]$ 结尾的子串的末尾，这些以 $s[i-1]$ 结尾的子串的引力值会增加多少？

设 $f_i$ 为以 $s[i]$ 结尾的子串的引力值之和。

分类讨论：

- 如果 $s[0,i-1]$ 不含 $s[i]$，那么以 $s[i-1]$ 结尾的子串的引力值都会增加 $1$。由于以 $s[i-1]$ 结尾的子串有 $i$ 个，所以这些子串的引力值之和会增加 $i$。再加上 $s[i,i]$ 也是一个子串，其引力值为 $1$，所以有 $f_i = f_{i-1} + i + 1$。
- 如果 $s[0,i-1]$ 包含 $s[i]$，设其上次出现的下标为 $j$，那么：
    - 在子串 $s[0,i-1],s[1,i-1],\ldots,s[j,i-1]$ 的末尾添加 $s[i]$，这些子串的引力值不变，因为 $s[i]$ 已经在 $s[j]$ 处出现过了。
    - 由于子串 $s[j+1,i-1],s[j+2,i-1],\ldots,s[i-1,i-1]$ 都不包含字母 $s[i]$，所以添加 $s[i]$ 后，这些子串的引力值都会增加 $1$。
    - 因此，有 $i-j-1$ 个子串的引力值会增加 $1$，这些子串的引力值之和会增加 $i-j-1$。再加上 $s[i,i]$ 也是一个子串，其引力值为 $1$，所以有 $f_i = f_{i-1} + i - j$。

一般地，设 $s[i]$ 上一次出现的下标为 $\textit{last}[s[i]]$，如果不存在则为 $-1$。我们有

$$
f_i = f_{i-1} + i - \textit{last}[s[i]]
$$

答案为

$$
\sum_{i=0}^{n-1} f_i
$$

```py [sol-Python3]
class Solution:
    def appealSum(self, s: str) -> int:
        last = {}
        ans = f = 0
        for i, ch in enumerate(s):
            f += i - last.get(ch, -1)
            ans += f
            last[ch] = i
        return ans
```

```java [sol-Java]
class Solution {
    public long appealSum(String s) {
        int[] last = new int[26];
        Arrays.fill(last, -1);
        int n = s.length();
        long ans = 0;
        int f = 0;
        for (int i = 0; i < n; i++) {
            int ch = s.charAt(i) - 'a';
            f += i - last[ch];
            ans += f;
            last[ch] = i;
        }
        return ans;
    }
}
```

```cpp [sol-C++]
class Solution {
public:
    long long appealSum(string s) {
        int last[26]{};
        ranges::fill(last, -1);
        long long ans = 0;
        int f = 0;
        for (int i = 0; i < s.size(); i++) {
            int ch = s[i] - 'a';
            f += i - last[ch];
            ans += f;
            last[ch] = i;
        }
        return ans;
    }
};
```

```go [sol-Go]
func appealSum(s string) (ans int64) {
	last := [26]int{}
	for i := range last {
		last[i] = -1
	}
	f := 0
	for i, ch := range s {
		ch -= 'a'
		f += i - last[ch]
		ans += int64(f)
		last[ch] = i
	}
	return
}
```

#### 复杂度分析

- 时间复杂度：$\mathcal{O}(n)$，其中 $n$ 为 $s$ 的长度。
- 空间复杂度：$\mathcal{O}(|\Sigma|)$，其中 $|\Sigma|=26$ 是字符集合的大小。

## 专题训练

见下面动态规划题单的「**§7.3 子数组 DP**」的**思维扩展**。

## 分类题单

[如何科学刷题？](https://leetcode.cn/circle/discuss/RvFUtj/)

1. [滑动窗口与双指针（定长/不定长/单序列/双序列/三指针/分组循环）](https://leetcode.cn/circle/discuss/0viNMK/)
2. [二分算法（二分答案/最小化最大值/最大化最小值/第K小）](https://leetcode.cn/circle/discuss/SqopEo/)
3. [单调栈（基础/矩形面积/贡献法/最小字典序）](https://leetcode.cn/circle/discuss/9oZFK9/)
4. [网格图（DFS/BFS/综合应用）](https://leetcode.cn/circle/discuss/YiXPXW/)
5. [位运算（基础/性质/拆位/试填/恒等式/思维）](https://leetcode.cn/circle/discuss/dHn9Vk/)
6. [图论算法（DFS/BFS/拓扑排序/基环树/最短路/最小生成树/网络流）](https://leetcode.cn/circle/discuss/01LUak/)
7. [动态规划（入门/背包/划分/状态机/区间/状压/数位/数据结构优化/树形/博弈/概率期望）](https://leetcode.cn/circle/discuss/tXLS3i/)
8. [常用数据结构（前缀和/差分/栈/队列/堆/字典树/并查集/树状数组/线段树）](https://leetcode.cn/circle/discuss/mOr1u6/)
9. [数学算法（数论/组合/概率期望/博弈/计算几何/随机算法）](https://leetcode.cn/circle/discuss/IYT3ss/)
10. [贪心与思维（基本贪心策略/反悔/区间/字典序/数学/思维/脑筋急转弯/构造）](https://leetcode.cn/circle/discuss/g6KTKL/)
11. [链表、二叉树与回溯（前后指针/快慢指针/DFS/BFS/直径/LCA/一般树）](https://leetcode.cn/circle/discuss/K0n2gO/)
12. [字符串（KMP/Z函数/Manacher/字符串哈希/AC自动机/后缀数组/子序列自动机）](https://leetcode.cn/circle/discuss/SJFwQI/)

[我的题解精选（已分类）](https://github.com/EndlessCheng/codeforces-go/blob/master/leetcode/SOLUTIONS.md)

欢迎关注 [B站@灵茶山艾府](https://space.bilibili.com/206214)
