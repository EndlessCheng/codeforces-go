本文把 $\textit{nums}$ 简记为 $a$。

对于 $a_0$ 和 $a_{n-1}$，可以定义 $a_{-1}=\infty$ 和 $a_{n} = -\infty$，这样无需讨论边界。

把题目的两条规则合并：

- 对于满足 $a_{i-1} < a_i > a_{i+1}$ 的「峰」，一轮操作后 $a_i$ 会增加一。
- 对于满足 $a_{i-1} \ge a_i \le a_{i+1}$ 的「谷」，一轮操作后 $a_i$ 会减少一。
- 其他情况，$a_i$ 不变。

由于一轮操作每个数至多增减 $1$，所以峰谷与其相邻的数的大小关系不变，即**峰增大后还是峰，谷减小后还是谷**。所以峰谷可以直接增加 $k$ 或者减少 $k$。

比较复杂的是水平段的变化情况：

1. 水平谷（例如 $2,1,1,1,3$）。由于每个 $1$ 都是谷，所以一轮操作后每个 $1$ 都会减少一，仍然是水平谷。
2. 长为 $2$ 的水平峰（例如 $1,2,2,1$）。由于每个 $2$ 都属于「其他情况」，所以不变。
3. 长 $\ge 3$ 的水平峰（例如 $1,2,2,2,2,1$）。首尾的 $2$ 不变，中间的 $2$ 减少一，变成水平谷。于是，首尾的 $2$ 变成峰。
4. 上升段中的水平段（例如 $1,2,2,3$）。第一个 $2$ 不变，其余 $2$ 减少一，变成水平谷。于是，第一个 $2$ 变成峰。
5. 下降段中的水平段（例如 $3,2,2,1$）。最后一个 $2$ 不变，其余 $2$ 减少一，变成水平谷。于是，最后一个 $2$ 变成峰。

综上所述，从第二轮开始，每个数的变化趋势（增、减或者不变）是不变的。

所以**只需模拟两轮**：第一轮操作增减 $1$，第二轮操作增减 $k-1$。

[本题视频讲解](https://www.bilibili.com/video/BV1nDCMzpEfA/)，欢迎点赞关注~

## 写法一：两次遍历

```py [sol-Python3]
class Solution:
    def simulate(self, nums: list[int], k: int) -> list[int]:
        n = len(nums)
        updated = nums.copy()
        for i, x in enumerate(nums):
            if i > 0 and x > nums[i - 1]:
                updated[i] += k
            if i < n - 1 and x <= nums[i + 1]:
                updated[i] -= k
        return updated

    def simulateArray(self, nums: list[int], k: int) -> list[int]:
        nums = self.simulate(nums, 1)
        nums = self.simulate(nums, k - 1)
        return nums
```

```java [sol-Java]
class Solution {
    public int[] simulateArray(int[] nums, int k) {
        nums = simulate(nums, 1);
        nums = simulate(nums, k - 1);
        return nums;
    }

    private int[] simulate(int[] nums, int k) {
        int n = nums.length;
        int[] updated = nums.clone();
        for (int i = 0; i < n; i++) {
            int x = nums[i];
            if (i > 0 && x > nums[i - 1]) {
                updated[i] += k;
            }
            if (i < n - 1 && x <= nums[i + 1]) {
                updated[i] -= k;
            }
        }
        return updated;
    }
}
```

```cpp [sol-C++]
class Solution {
    vector<int> simulate(vector<int>& nums, int k) {
        int n = nums.size();
        auto updated = nums;
        for (int i = 0; i < n; i++) {
            int x = nums[i];
            if (i > 0 && x > nums[i - 1]) {
                updated[i] += k;
            }
            if (i < n - 1 && x <= nums[i + 1]) {
                updated[i] -= k;
            }
        }
        return updated;
    }

public:
    vector<int> simulateArray(vector<int>& nums, int k) {
        nums = simulate(nums, 1);
        nums = simulate(nums, k - 1);
        return nums;
    }
};
```

```go [sol-Go]
func simulate(nums []int, k int) []int {
	n := len(nums)
	updated := slices.Clone(nums)
	for i, x := range nums {
		if i > 0 && x > nums[i-1] {
			updated[i] += k
		}
		if i < n-1 && x <= nums[i+1] {
			updated[i] -= k
		}
	}
	return updated
}

func simulateArray(nums []int, k int) []int {
	nums = simulate(nums, 1)
	nums = simulate(nums, k-1)
	return nums
}
```

## 写法二：一次遍历

在同一个循环中模拟两轮。

```py [sol-Python3]
class Solution:
    def simulateArray(self, nums: list[int], k: int) -> list[int]:
        n = len(nums)

        def simulate(i: int) -> int:
            res = nums[i]
            if i > 0 and res > nums[i - 1]:
                res += 1
            if i < n - 1 and nums[i] <= nums[i + 1]:
                res -= 1
            return res

        ans = [0] * n
        pre = inf  # 一轮操作后的 nums[i-1]

        for i in range(n):
            # 一轮操作后的 nums[i]
            x = simulate(i)

            # 计算剩余 k-1 轮操作，每轮的变化量 d
            d = 1 if x > pre else 0
            if i < n - 1 and x <= simulate(i + 1):
                d -= 1

            ans[i] = x + d * (k - 1)
            pre = x

        return ans
```

```java [sol-Java]
class Solution {
    public int[] simulateArray(int[] nums, int k) {
        int n = nums.length;
        int[] ans = new int[n];
        int pre = Integer.MAX_VALUE; // 一轮操作后的 nums[i-1]

        for (int i = 0; i < n; i++) {
            // 一轮操作后的 nums[i]
            int x = simulate(nums, i);

            // 计算剩余 k-1 轮操作，每轮的变化量 d
            int d = x > pre ? 1 : 0;
            if (i < n - 1 && x <= simulate(nums, i + 1)) {
                d--;
            }

            ans[i] = x + d * (k - 1);
            pre = x;
        }

        return ans;
    }

    private int simulate(int[] nums, int i) {
        int res = nums[i];
        if (i > 0 && res > nums[i - 1]) {
            res++;
        }
        if (i < nums.length - 1 && nums[i] <= nums[i + 1]) {
            res--;
        }
        return res;
    }
}
```

```cpp [sol-C++]
class Solution {
public:
    vector<int> simulateArray(vector<int>& nums, int k) {
        int n = nums.size();

        auto simulate = [&](int i) -> int {
            int res = nums[i];
            if (i > 0 && res > nums[i - 1]) {
                res++;
            }
            if (i < n - 1 && nums[i] <= nums[i + 1]) {
                res--;
            }
            return res;
        };

        vector<int> ans(n);
        int pre = INT_MAX; // 一轮操作后的 nums[i-1]

        for (int i = 0; i < n; i++) {
            // 一轮操作后的 nums[i]
            int x = simulate(i);

            // 计算剩余 k-1 轮操作，每轮的变化量 d
            int d = x > pre;
            if (i < n - 1 && x <= simulate(i + 1)) {
                d--;
            }

            ans[i] = x + d * (k - 1);
            pre = x;
        }

        return ans;
    }
};
```

```go [sol-Go]
func simulateArray(nums []int, k int) []int {
	n := len(nums)
	simulate := func(i int) int {
		res := nums[i]
		if i > 0 && res > nums[i-1] {
			res++
		}
		if i < n-1 && nums[i] <= nums[i+1] {
			res--
		}
		return res
	}

	ans := make([]int, n)
	pre := math.MaxInt // 一轮操作后的 nums[i-1]

	for i := range n {
		// 一轮操作后的 nums[i]
		x := simulate(i)

		// 计算剩余 k-1 轮操作，每轮的变化量 d
		d := 0
		if x > pre {
			d = 1
		}
		if i < n-1 && x <= simulate(i+1) {
			d--
		}

		ans[i] = x + d*(k-1)
		pre = x
	}

	return ans
}
```

## 写法三：原地修改

把 $\textit{nums}[i-1]$ 的值保存到变量 $\textit{pre}_0$ 中，就可以原地修改了。

```py [sol-Python3]
class Solution:
    def simulateArray(self, nums: list[int], k: int) -> list[int]:
        n = len(nums)

        def simulate(i: int, pre0: int) -> int:
            res = nums[i]
            if res > pre0:
                res += 1
            if i < n - 1 and nums[i] <= nums[i + 1]:
                res -= 1
            return res

        pre0 = inf  # nums[i-1]
        pre = inf  # 一轮操作后的 nums[i-1]

        for i, x0 in enumerate(nums):
            # 一轮操作后的 nums[i]
            x = simulate(i, pre0)

            # 计算剩余 k-1 轮操作，每轮的变化量 d
            d = 1 if x > pre else 0
            if i < n - 1 and x <= simulate(i + 1, x0):
                d -= 1

            nums[i] = x + d * (k - 1)
            pre0 = x0
            pre = x

        return nums
```

```java [sol-Java]
class Solution {
    public int[] simulateArray(int[] nums, int k) {
        int n = nums.length;
        int pre0 = Integer.MAX_VALUE; // nums[i-1]
        int pre = Integer.MAX_VALUE; // 一轮操作后的 nums[i-1]

        for (int i = 0; i < n; i++) {
            int x0 = nums[i];

            // 一轮操作后的 nums[i]
            int x = simulate(nums, i, pre0);

            // 计算剩余 k-1 轮操作，每轮的变化量 d
            int d = x > pre ? 1 : 0;
            if (i < n - 1 && x <= simulate(nums, i + 1, x0)) {
                d--;
            }

            nums[i] = x + d * (k - 1);
            pre0 = x0;
            pre = x;
        }

        return nums;
    }

    private int simulate(int[] nums, int i, int pre0) {
        int res = nums[i];
        if (res > pre0) {
            res++;
        }
        if (i < nums.length - 1 && nums[i] <= nums[i + 1]) {
            res--;
        }
        return res;
    }
}
```

```cpp [sol-C++]
class Solution {
public:
    vector<int> simulateArray(vector<int>& nums, int k) {
        int n = nums.size();

        auto simulate = [&](int i, int pre0) -> int {
            int res = nums[i];
            if (res > pre0) {
                res++;
            }
            if (i < n - 1 && nums[i] <= nums[i + 1]) {
                res--;
            }
            return res;
        };

        int pre0 = INT_MAX; // nums[i-1]
        int pre = INT_MAX; // 一轮操作后的 nums[i-1]

        for (int i = 0; i < n; i++) {
            int x0 = nums[i];

            // 一轮操作后的 nums[i]
            int x = simulate(i, pre0);

            // 计算剩余 k-1 轮操作，每轮的变化量 d
            int d = x > pre;
            if (i < n - 1 && x <= simulate(i + 1, x0)) {
                d--;
            }

            nums[i] = x + d * (k - 1);
            pre0 = x0;
            pre = x;
        }

        return nums;
    }
};
```

```go [sol-Go]
func simulateArray(nums []int, k int) []int {
	n := len(nums)
	simulate := func(i, pre0 int) int {
		res := nums[i]
		if res > pre0 {
			res++
		}
		if i < n-1 && nums[i] <= nums[i+1] {
			res--
		}
		return res
	}

	pre0 := math.MaxInt // nums[i-1]
	pre := math.MaxInt  // 一轮操作后的 nums[i-1]

	for i, x0 := range nums {
		// 一轮操作后的 nums[i]
		x := simulate(i, pre0)

		// 计算剩余 k-1 轮操作，每轮的变化量 d
		d := 0
		if x > pre {
			d = 1
		}
		if i < n-1 && x <= simulate(i+1, x0) {
			d--
		}

		nums[i] = x + d*(k-1)
		pre0 = x0
		pre = x
	}

	return nums
}
```

#### 复杂度分析

- 时间复杂度：$\mathcal{O}(n)$，其中 $n$ 是 $\textit{nums}$ 的长度。
- 空间复杂度：$\mathcal{O}(1)$。

## 专题训练

见下面贪心与思维题单的「**§5.2 脑筋急转弯**」。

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
