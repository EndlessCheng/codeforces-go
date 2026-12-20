本题 $U = \max(\textit{nums})\le 100$，可以写一个 $\mathcal{O}(nU)$ 的 DP。

示例 1 的 $\textit{nums}=[1,100,3]$，如果最后一个数改成 $2$，那么倒数第二个数可以是 $1,2,3$，问题变成倒数第二个数是 $1,2,3$ 的情况下，由多少个好子数组。这样就找到了**和原问题相似的、规模更小的子问题**。

定义 $f[i][j]$ 表示在 $\textit{nums}[i]$ 改成 $j$ 的情况下，从前缀 $\textit{nums}[0,i]$ 中可以得到的好子数组的个数。

枚举 $\textit{nums}[i-1]$ 改成了 $j-1,j,j+1$，问题变成在 $\textit{nums}[i-1]$ 改成 $j-1,j,j+1$ 的情况下，从前缀 $\textit{nums}[0,i-1]$ 中可以得到的好子数组的个数，即 $f[i-1][j-1],f[i-1][j],f[i-1][j+1]$。

三种情况互斥，根据加法原理，转移方程为

$$
f[i][j] = f[i-1][j-1] + f[i-1][j] + f[i-1][j+1]
$$

初始值：$f[0][j] = 1$，其中 $1\le j\le \textit{nums}[0]$。

答案为 $\displaystyle\sum_{j=1}^{\textit{nums}[n-1]} f[n-1][j]$。

[本题视频讲解](https://www.bilibili.com/video/BV1CvUWzjEDw/?t=3m26s)，欢迎点赞关注~

## 优化前

```py [sol-Python3]
class Solution:
    def countGoodArrays(self, nums: list[int]) -> int:
        MOD = 1_000_000_007
        n = len(nums)
        mx = max(nums)

        f = [[0] * (mx + 2) for _ in range(n)]
        for j in range(1, nums[0] + 1):
            f[0][j] = 1

        for i in range(1, n):
            for j in range(1, nums[i] + 1):
                f[i][j] = (f[i - 1][j - 1] + f[i - 1][j] + f[i - 1][j + 1]) % MOD

        return sum(f[-1][1: nums[-1] + 1]) % MOD
```

```java [sol-Java]
class Solution {
    public int countGoodArrays(int[] nums) {
        final int MOD = 1_000_000_007;
        int n = nums.length;
        int mx = 0;
        for (int x : nums) {
            mx = Math.max(mx, x);
        }

        int[][] f = new int[n][mx + 2];
        for (int j = 1; j <= nums[0]; j++) {
            f[0][j] = 1;
        }

        for (int i = 1; i < n; i++) {
            for (int j = 1; j <= nums[i]; j++) {
                f[i][j] = (int) (((long) f[i - 1][j - 1] + f[i - 1][j] + f[i - 1][j + 1]) % MOD);
            }
        }

        long ans = 0;
        for (int j = 1; j <= nums[n - 1]; j++) {
            ans += f[n - 1][j];
        }
        return (int) (ans % MOD);
    }
}
```

```cpp [sol-C++]
class Solution {
public:
    int countGoodArrays(vector<int>& nums) {
        constexpr int MOD = 1'000'000'007;
        int n = nums.size();
        int mx = ranges::max(nums);

        vector f(n, vector<int>(mx + 2));
        for (int j = 1; j <= nums[0]; j++) {
            f[0][j] = 1;
        }

        for (int i = 1; i < n; i++) {
            for (int j = 1; j <= nums[i]; j++) {
                f[i][j] = (1LL * f[i - 1][j - 1] + f[i - 1][j] + f[i - 1][j + 1]) % MOD;
            }
        }

        long long ans = 0;
        for (int j = 1; j <= nums[n - 1]; j++) {
            ans += f[n - 1][j];
        }
        return ans % MOD;
    }
};
```

```go [sol-Go]
func countGoodArrays(nums []int) (ans int) {
	const mod = 1_000_000_007
	n := len(nums)
	mx := slices.Max(nums)

	f := make([][]int, n)
	for i := range f {
		f[i] = make([]int, mx+2)
	}
	for j := 1; j <= nums[0]; j++ {
		f[0][j] = 1
	}

	for i := 1; i < n; i++ {
		x := nums[i]
		for j := 1; j <= x; j++ {
			f[i][j] = (f[i-1][j-1] + f[i-1][j] + f[i-1][j+1]) % mod
		}
	}

	for _, v := range f[n-1][1 : nums[n-1]+1] {
		ans += v
	}
	return ans % mod
}
```

#### 复杂度分析

- 时间复杂度：$\mathcal{O}(nU)$，其中 $n$ 是 $\textit{nums}$ 的长度，$U=\max(\textit{nums})$。
- 空间复杂度：$\mathcal{O}(nU)$。

## 空间优化

```py [sol-Python3]
class Solution:
    def countGoodArrays(self, nums: list[int]) -> int:
        MOD = 1_000_000_007
        mx = max(nums)
        f = [0] * (mx + 2)
        for i in range(1, nums[0] + 1):
            f[i] = 1

        for x in nums[1:]:
            pre = 0  # f[i-1][j]
            for j in range(1, x + 1):
                tmp = f[j]
                f[j] = (pre + f[j] + f[j + 1]) % MOD
                pre = tmp
            f[x + 1:] = [0] * (mx - x + 1)

        return sum(f[1: nums[-1] + 1]) % MOD
```

```java [sol-Java]
class Solution {
    public int countGoodArrays(int[] nums) {
        final int MOD = 1_000_000_007;
        int n = nums.length;
        int mx = 0;
        for (int x : nums) {
            mx = Math.max(mx, x);
        }

        int[] f = new int[mx + 2];
        for (int i = 1; i <= nums[0]; i++) {
            f[i] = 1;
        }

        for (int i = 1; i < n; i++) {
            int x = nums[i];
            int pre = 0; // f[i-1][j]
            for (int j = 1; j <= x; j++) {
                int tmp = f[j];
                f[j] = (int) (((long) pre + f[j] + f[j + 1]) % MOD);
                pre = tmp;
            }
            if (x < nums[i - 1]) {
                Arrays.fill(f, x + 1, nums[i - 1] + 1, 0);
            }
        }

        long ans = 0;
        for (int j = 1; j <= nums[n - 1]; j++) {
            ans += f[j];
        }
        return (int) (ans % MOD);
    }
}
```

```cpp [sol-C++]
class Solution {
public:
    int countGoodArrays(vector<int>& nums) {
        constexpr int MOD = 1'000'000'007;
        int mx = ranges::max(nums);
        vector<int> f(mx + 2);
        for (int i = 1; i <= nums[0]; i++) {
            f[i] = 1;
        }

        for (int i = 1; i < nums.size(); i++) {
            int x = nums[i];
            int pre = 0; // f[i-1][j]
            for (int j = 1; j <= x; j++) {
                int tmp = f[j];
                f[j] = (1LL * pre + f[j] + f[j + 1]) % MOD;
                pre = tmp;
            }
            if (x < nums[i - 1]) {
                fill(f.begin() + x + 1, f.begin() + nums[i - 1] + 1, 0);
            }
        }

        return reduce(f.begin() + 1, f.begin() + nums.back() + 1, 0LL) % MOD;
    }
};
```

```go [sol-Go]
func countGoodArrays(nums []int) (ans int) {
	const mod = 1_000_000_007
	mx := slices.Max(nums)
	f := make([]int, mx+2)
	for i := 1; i <= nums[0]; i++ {
		f[i] = 1
	}

	for _, x := range nums[1:] {
		pre := 0 // f[i-1][j]
		for j := 1; j <= x; j++ {
			tmp := f[j]
			f[j] = (pre + f[j] + f[j+1]) % mod
			pre = tmp
		}
		clear(f[x+1:]) // 上界可以优化为 nums[i-1]
	}

	for _, v := range f[1 : nums[len(nums)-1]+1] {
		ans += v
	}
	return ans % mod
}
```

#### 复杂度分析

- 时间复杂度：$\mathcal{O}(nU)$，其中 $n$ 是 $\textit{nums}$ 的长度，$U=\max(\textit{nums})$。
- 空间复杂度：$\mathcal{O}(U)$。

## 专题训练

见下面动态规划题单的「**§7.6 多维 DP**」。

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
