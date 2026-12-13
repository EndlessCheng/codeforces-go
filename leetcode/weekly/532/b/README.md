如果把 $\textit{nums}[i]$ 替换成 $\textit{nums}[i]$ 的数位和，则本题类似 [1512. 好数对的数目](https://leetcode.cn/problems/number-of-good-pairs/)，只是多了一个 $j-i\ge d$ 的要求。

枚举 $j$，设 $\textit{nums}[j]$ 的数位和为 $s$，问题变成：

- 有多少个下标 $i$ 满足 $0\le i\le j-d$ 且 $\textit{nums}[i]$ 的数位和是 $s$。

> **注**：由于 $d\ge 1$，所以 $i<j$ 自动满足。

用一个哈希表（或者数组）$\textit{cnt}$ 统计下标在 $[0,j-d]$ 中的 $\textit{nums}[i]$ 的数位和的个数。

具体地，遍历到 $\textit{nums}[j]$ 时，把 $\textit{nums}[j-d]$ 的数位和添加到 $\textit{cnt}$ 中。然后查询 $\textit{nums}[j]$ 的数位和在 $\textit{cnt}$ 中的出现次数，加到答案中。

[本题视频讲解](https://www.bilibili.com/video/BV1LMC1z2Eiu/)，欢迎点赞关注~

```py [sol-Python3]
class Solution:
    def countPairs(self, nums: list[int], d: int) -> int:
        cnt = defaultdict(int)
        ans = 0
        for j, x in enumerate(nums):
            s = 0
            while x:
                s += x % 10
                x //= 10
            if j >= d:
                cnt[nums[j - d]] += 1
                # 此时 cnt 包含 [0, j-d] 中的所有数位和
                ans += cnt.get(s, 0)
            nums[j] = s  # 保存数位和，避免重复计算
        return ans
```

```java [sol-Java]
class Solution {
    public long countPairs(int[] nums, int d) {
        // Map<Integer, Integer> cnt = new HashMap<>(); // 改成数组更快
        int[] cnt = new int[82];
        long ans = 0;
        for (int j = 0; j < nums.length; j++) {
            int s = 0;
            for (int x = nums[j]; x > 0; x /= 10) {
                s += x % 10;
            }
            if (j >= d) {
                cnt[nums[j - d]]++;
                // 此时 cnt 包含 [0, j-d] 中的所有数位和
                ans += cnt[s];
            }
            nums[j] = s; // 保存数位和，避免重复计算
        }
        return ans;
    }
}
```

```cpp [sol-C++]
class Solution {
public:
    long long countPairs(vector<int>& nums, int d) {
        // unordered_map<int, int> cnt; // 改成数组更快
        int cnt[82]{}; // 数位和最多 9 个 9
        long long ans = 0;
        for (int j = 0; j < nums.size(); j++) {
            int s = 0;
            for (int x = nums[j]; x; x /= 10) {
                s += x % 10;
            }
            if (j >= d) {
                cnt[nums[j - d]]++;
                // 此时 cnt 包含 [0, j-d] 中的所有数位和
                ans += cnt[s];
            }
            nums[j] = s; // 保存数位和，避免重复计算
        }
        return ans;
    }
};
```

```go [sol-Go]
func countPairs(nums []int, d int) (ans int64) {
	// cnt := map[int]int{} // 改成数组更快
	cnt := [82]int{} // 数位和最多 9 个 9
	for j, x := range nums {
		s := 0
		for ; x > 0; x /= 10 {
			s += x % 10
		}
		if j >= d {
			cnt[nums[j-d]]++
			// 此时 cnt 包含 [0, j-d] 中的所有数位和
			ans += int64(cnt[s])
		}
		nums[j] = s // 保存数位和，避免重复计算
	}
	return
}
```

#### 复杂度分析

- 时间复杂度：$\mathcal{O}(n\log U)$，其中 $n$ 是 $\textit{nums}$ 的长度，$U=\max(\textit{nums})$。
- 空间复杂度：$\mathcal{O}(\min(n-d, D\log U))$，其中 $D=9$。

## 专题训练

见下面数据结构题单的「**§0.1 枚举右，维护左**」。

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
