## 方法一：统计下标（两次遍历）

示例 2 的 $s = \texttt{aab},\ t = \texttt{aba}$。只关注字母 $\texttt{a}$，在 $s$ 中的下标为 $[0,1]$，在 $t$ 中的下标为 $[0,2]$。我们要把 $s$ 中的元素去匹配 $t$ 中的元素，使得绝对差之和尽量小。

贪心地，就近匹配比交叉匹配更好。上例 $0$ 与 $0$ 匹配，$1$ 与 $2$ 匹配，绝对差之和为 $1$；$0$ 与 $2$ 匹配，$1$ 与 $0$ 匹配，绝对差之和为 $3$。

注意题目保证 $s$ 和 $t$ 每种字母的个数都相等。

[本题视频讲解](https://www.bilibili.com/video/BV1jv25zBEoE/)，欢迎点赞关注~

```py [sol-Python3]
class Solution:
    def findPermutationDifference(self, s: str, t: str) -> int:
        pos_s = defaultdict(list)
        pos_t = defaultdict(list)
        for i, (x, y) in enumerate(zip(s, t)):
            pos_s[x].append(i)
            pos_t[y].append(i)

        ans = 0
        for ch in pos_s:
            for p, q in zip(pos_s[ch], pos_t[ch]):
                ans += abs(p - q)
        return ans
```

```java [sol-Java]
class Solution {
    public long findPermutationDifference(String s, String t) {
        char[] a = s.toCharArray();
        char[] b = t.toCharArray();

        List<Integer>[] posS = new ArrayList[26];
        List<Integer>[] posT = new ArrayList[26];
        Arrays.setAll(posS, _ -> new ArrayList<>());
        Arrays.setAll(posT, _ -> new ArrayList<>());
        for (int i = 0; i < a.length; i++) {
            posS[a[i] - 'a'].add(i);
            posT[b[i] - 'a'].add(i);
        }

        long ans = 0;
        for (int i = 0; i < 26; i++) {
            for (int j = 0; j < posS[i].size(); j++) {
                ans += Math.abs(posS[i].get(j) - posT[i].get(j));
            }
        }
        return ans;
    }
}
```

```cpp [sol-C++]
class Solution {
public:
    long long findPermutationDifference(string s, string t) {
        vector<int> pos_s[26], pos_t[26];
        for (int i = 0; i < s.size(); i++) {
            pos_s[s[i] - 'a'].push_back(i);
            pos_t[t[i] - 'a'].push_back(i);
        }

        long long ans = 0;
        for (int i = 0; i < 26; i++) {
            for (int j = 0; j < pos_s[i].size(); j++) {
                ans += abs(pos_s[i][j] - pos_t[i][j]);
            }
        }
        return ans;
    }
};
```

```go [sol-Go]
func findPermutationDifference(s, t string) (ans int64) {
	posS := [26][]int{}
	posT := [26][]int{}
	for i, ch := range s {
		posS[ch-'a'] = append(posS[ch-'a'], i)
		posT[t[i]-'a'] = append(posT[t[i]-'a'], i)
	}

	for i := range 26 {
		for j, p := range posS[i] {
			ans += int64(abs(p - posT[i][j]))
		}
	}

	return
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
```

#### 复杂度分析

- 时间复杂度：$\mathcal{O}(n)$ 或 $\mathcal{O}(n + |\Sigma|)$，其中 $n$ 是 $\textit{nums}$ 的长度，$|\Sigma|=26$ 是字符集合的大小。
- 空间复杂度：$\mathcal{O}(n)$ 或 $\mathcal{O}(n + |\Sigma|)$。

## 方法二：贡献法（一次遍历）

对于一个绝对差 $|p-q|$，区间 $[p,q)$（不妨设 $p\le q$）中的每个下标 $i$，都对答案贡献了 $1$。

把区间 $[p,q)$ 画在数轴上，横看成岭侧成峰，对于下标 $i$，如果有 $d$ 条线跨过了下标 $i$，那么下标 $i$ 对答案的贡献就是 $d$。

例如 $s[0,i]$ 有 $3$ 个 $\texttt{a}$，$t[0,i]$ 有 $1$ 个 $\texttt{a}$，为了完成匹配，必须有 $3-1=2$ 条线跨过 $i$。

于是，定义 $d_i[c]$ 表示 $s[0,i]$ 中的字母 $c$ 的个数与 $t[0,i]$ 中的字母 $c$ 的个数的绝对差，那么下标 $i$ 对答案的贡献为

$$
\textit{sumD} = \sum_{c=0}^{25} d_i[c]
$$

由于每个下标 $i$ 只会让 $d_i$ 中的至多两个元素发生变化，我们可以 $\mathcal{O}(1)$ 维护 $\textit{sumD}$。

```py [sol-Python3]
class Solution:
    def findPermutationDifference(self, s: str, t: str) -> int:
        d = defaultdict(int)
        sum_d = ans = 0

        for x, y in zip(s, t):
            sum_d += -1 if d[x] < 0 else 1
            d[x] += 1

            d[y] -= 1
            sum_d += 1 if d[y] < 0 else -1

            ans += sum_d

        return ans
```

```py [sol-Python3 数组]
class Solution:
    def findPermutationDifference(self, s: str, t: str) -> int:
        ord_a = ord('a')
        d = [0] * 26
        ans = sum_d = 0

        for a, b in zip(s, t):
            x = ord(a) - ord_a
            sum_d += -1 if d[x] < 0 else 1
            d[x] += 1

            y = ord(b) - ord_a
            d[y] -= 1
            sum_d += 1 if d[y] < 0 else -1

            ans += sum_d

        return ans
```

```java [sol-Java]
class Solution {
    public long findPermutationDifference(String s, String t) {
        char[] a = s.toCharArray();
        char[] b = t.toCharArray();

        int[] d = new int[26];
        int sumD = 0;
        long ans = 0;

        for (int i = 0; i < a.length; i++) {
            int x = a[i] - 'a';
            sumD += d[x] < 0 ? -1 : 1;
            d[x]++;

            int y = b[i] - 'a';
            d[y]--;
            sumD += d[y] < 0 ? 1 : -1;

            ans += sumD;
        }

        return ans;
    }
}
```

```cpp [sol-C++]
class Solution {
public:
    long long findPermutationDifference(string s, string t) {
        int d[26]{};
        int sum_d = 0;
        long long ans = 0;

        for (int i = 0; i < s.size(); i++) {
            int x = s[i] - 'a';
            sum_d += d[x] < 0 ? -1 : 1;
            d[x]++;

            int y = t[i] - 'a';
            d[y]--;
            sum_d += d[y] < 0 ? 1 : -1;

            ans += sum_d;
        }

        return ans;
    }
};
```

```go [sol-Go]
func findPermutationDifference(s, t string) (ans int64) {
	d := [26]int{}
	sumD := 0
	for i, ch := range s {
		if d[ch-'a'] < 0 {
			sumD--
		} else {
			sumD++
		}
		d[ch-'a']++

		d[t[i]-'a']--
		if d[t[i]-'a'] < 0 {
			sumD++
		} else {
			sumD--
		}

		ans += int64(sumD)
	}
	return
}
```

#### 复杂度分析

- 时间复杂度：$\mathcal{O}(n)$ 或 $\mathcal{O}(n + |\Sigma|)$，其中 $n$ 是 $\textit{nums}$ 的长度，$|\Sigma|=26$ 是字符集合的大小。
- 空间复杂度：$\mathcal{O}(|\Sigma|)$。

## 专题训练

见下面贪心与思维题单的「**§5.5 贡献法**」。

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
