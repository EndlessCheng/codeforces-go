枚举前半部分与后半部分的分界线，原问题变成两个独立的问题：

- 从前缀 $[0,i]$ 中选出一个和为 $s$ 的子序列，其长度可以是哪些值？注意不能只关注最大长度 $L$，可能后缀不存在 $L$，但存在比 $L$ 更短的长度。
- 从后缀 $[i+1,n-1]$ 或者 $[i+2,n-1]$ 中选出一个和为 $s$ 的子序列，其长度可以是哪些值？

例如 $s=9$ 的时候，从前缀中可以选出长为 $1,3,4$ 的子序列，从后缀中可以选出长为 $2,3,5$ 的子序列，那么公共长度（交集）为 $3$，所以镜像子序列的长度为 $6$（或者 $7$，如果可以在中间插一个数）。

定义 $\textit{suf}[i][s]$ 表示从后缀 $[i,n-1]$ 中选出和为 $s$ 的子序列，可以得到的长度集合。

讨论 $x = \textit{nums}[i]$ 选或不选：

- 不选 $x$，问题变成从后缀 $[i+1,n-1]$ 中选出和为 $s$ 的子序列，可以得到的长度集合，即 $\textit{suf}[i+1][s]$。把这些长度添加到集合 $\textit{suf}[i][s]$ 中。
- 选 $x$，问题变成从后缀 $[i+1,n-1]$ 中选出和为 $s-x$ 的子序列，可以得到的长度集合，即 $\textit{suf}[i+1][s-x]$。把这些长度都加一，添加到集合 $\textit{suf}[i][s]$ 中。**注**：也可以枚举 $\textit{suf}[i+1]$ 中的 $s$，转移到 $\textit{suf}[i][s+x]$。

初始值：$\textit{suf}[n][0] = \{0\}$，$0$ 个数的和为 $0$。

定义 $\textit{pre}[i][s]$ 表示从前缀 $[0,i]$ 中选出和为 $s$ 的子序列，可以得到的长度集合。计算方式同上。

然后枚举分界线的位置 $i$，枚举元素和 $s$：

- 计算 $\textit{pre}[i][s]$ 与 $\textit{suf}[i+1][s]$ 的交集中的最大值，乘以 $2$，得到长为偶数的镜像子序列。
- 计算 $\textit{pre}[i][s]$ 与 $\textit{suf}[i+2][s]$ 的交集中的最大值，乘以 $2$ 再加一（把 $\textit{nums}[i+1]$ 作为正中间的元素），得到长为奇数的镜像子序列。

代码实现时，用二进制表示集合，用位运算实现集合操作，具体请看 [从集合论到位运算，常见位运算技巧分类总结](https://leetcode.cn/discuss/post/3571304/cong-ji-he-lun-dao-wei-yun-suan-chang-ji-enve/)。

[本题视频讲解](https://www.bilibili.com/video/BV1PxCuzbExA/?t=10m11s)，欢迎点赞关注~

```py [sol-Python3]
class Solution:
    def longestMirrorSubsequence(self, nums: list[int]) -> int:
        n = len(nums)
        suf = [None] * (n + 1)
        suf[n] = {0: 1}
        for i in range(n - 1, 0, -1):
            x = nums[i]
            f = suf[i + 1].copy()
            for s, mask in suf[i + 1].items():
                # 刷表法：从 s 转移到 s+x
                f[s + x] = f.get(s + x, 0) | (mask << 1)  # mask 中的长度都加一
            suf[i] = f

        f = {0: 1}
        ans = 1
        for i, x in enumerate(nums[:-1]):
            nf = f.copy()
            for s, mask in f.items():
                nf[s + x] = nf.get(s + x, 0) | (mask << 1)
            f = nf

            for s, mask in f.items():
                # 偶数长度
                if s in suf[i + 1]:
                    max_common_length = (mask & suf[i + 1][s]).bit_length() - 1
                    ans = max(ans, max_common_length * 2)
                # 奇数长度
                if s in suf[i + 2]:
                    max_common_length = (mask & suf[i + 2][s]).bit_length() - 1
                    ans = max(ans, max_common_length * 2 + 1)

        return ans
```

```java [sol-Java]
class Solution {
    public int longestMirrorSubsequence(int[] nums) {
        int n = nums.length;
        Map<Integer, Integer>[] suf = new Map[n + 1]; // 半长度不超过 25，value 用 int 类型即可
        suf[n] = Map.of(0, 1);
        for (int i = n - 1; i > 0; i--) {
            int x = nums[i];
            suf[i] = new HashMap<>(suf[i + 1]);
            for (Map.Entry<Integer, Integer> e : suf[i + 1].entrySet()) {
                int s = e.getKey();
                int mask = e.getValue();
                // 刷表法：从 s 转移到 s+x
                suf[i].merge(s + x, mask << 1, (a, b) -> a | b); // mask 中的长度都加一
            }
        }

        Map<Integer, Integer> f = Map.of(0, 1);
        int ans = 1;
        for (int i = 0; i < n - 1; i++) {
            int x = nums[i];
            Map<Integer, Integer> nf = new HashMap<>(f);
            for (Map.Entry<Integer, Integer> e : f.entrySet()) {
                int s = e.getKey();
                int mask = e.getValue();
                nf.merge(s + x, mask << 1, (a, b) -> a | b); // nf[s + x] |= mask << 1
            }
            f = nf;

            for (Map.Entry<Integer, Integer> e : f.entrySet()) {
                int s = e.getKey();
                int mask = e.getValue();
                // 偶数长度
                Integer t = suf[i + 1].get(s);
                if (t != null) {
                    int maxCommonLength = 31 - Integer.numberOfLeadingZeros(mask & t);
                    ans = Math.max(ans, maxCommonLength * 2);
                }
                // 奇数长度
                t = suf[i + 2].get(s);
                if (t != null) {
                    int maxCommonLength = 31 - Integer.numberOfLeadingZeros(mask & t);
                    ans = Math.max(ans, maxCommonLength * 2 + 1);
                }
            }
        }
        return ans;
    }
}
```

```cpp [sol-C++]
class Solution {
public:
    int longestMirrorSubsequence(vector<int>& nums) {
        int n = nums.size();
        vector<unordered_map<int, int>> suf(n + 1); // 半长度不超过 25，value 用 int 类型即可
        suf[n] = {{0, 1}};
        for (int i = n - 1; i > 0; i--) {
            int x = nums[i];
            suf[i] = suf[i + 1];
            for (auto& [s, mask] : suf[i + 1]) {
                // 刷表法：从 s 转移到 s+x
                suf[i][s + x] |= mask << 1; // mask 中的长度都加一
            }
        }

        unordered_map<int, int> f = {{0, 1}};
        int ans = 1;
        for (int i = 0; i < n - 1; i++) {
            int x = nums[i];
            auto nf = f;
            for (auto& [s, mask] : f) {
                nf[s + x] |= mask << 1;
            }
            f = move(nf);

            for (auto& [s, mask] : f) {
                // 偶数长度
                auto it = suf[i + 1].find(s);
                if (it != suf[i + 1].end()) {
                    int max_common_length = bit_width(1u * (mask & it->second)) - 1;
                    ans = max(ans, max_common_length * 2);
                }
                // 奇数长度
                it = suf[i + 2].find(s);
                if (it != suf[i + 2].end()) {
                    int max_common_length = bit_width(1u * (mask & it->second)) - 1;
                    ans = max(ans, max_common_length * 2 + 1);
                }
            }
        }
        return ans;
    }
};
```

```go [sol-Go]
func longestMirrorSubsequence(nums []int) int {
	n := len(nums)
	suf := make([]map[int]int, n+1)
	suf[n] = map[int]int{0: 1}
	for i := n - 1; i > 0; i-- {
		x := nums[i]
		suf[i] = maps.Clone(suf[i+1])
		for s, mask := range suf[i+1] {
			// 刷表法：从 s 转移到 s+x
			suf[i][s+x] |= mask << 1 // mask 中的长度都加一
		}
	}

	f := map[int]int{0: 1}
	ans := 1
	for i, x := range nums[:n-1] {
		nf := maps.Clone(f)
		for s, mask := range f {
			nf[s+x] |= mask << 1
		}
		f = nf

		for s, mask := range f {
			// 偶数长度
			if t, ok := suf[i+1][s]; ok {
				maxCommonLength := bits.Len(uint(mask&t)) - 1
				ans = max(ans, maxCommonLength*2)
			}
			// 奇数长度
			if t, ok := suf[i+2][s]; ok {
				maxCommonLength := bits.Len(uint(mask&t)) - 1
				ans = max(ans, maxCommonLength*2+1)
			}
		}
	}
	return ans
}
```

#### 复杂度分析

- 时间复杂度：$\mathcal{O}(n^2U)$，其中 $n$ 是 $\textit{nums}$ 的长度，$U=\max(\textit{nums}) - \min(\textit{nums})$。注：严格来说，时间复杂度是 $\mathcal{O}(n^3U/W)$，其中 $W=32$ 或 $64$。
- 空间复杂度：$\mathcal{O}(nU)$。

## 思考题

把「子序列」改成「连续子数组」，怎么做？

欢迎在评论区分享你的思路/代码。

## 专题训练

见下面动态规划题单的「**§3.1 0-1 背包**」和「**专题：前后缀分解**」。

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
