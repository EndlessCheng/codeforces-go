## 方法一：前后缀分解

枚举替换的元素是 $\textit{nums}[i]$，我们需要知道什么？

- 以 $\textit{nums}[i-1]$ 结尾的最长非递减子数组的长度，记作 $\textit{pre}[i-1]$。
- 以 $\textit{nums}[i+1]$ 开头的最长非递减子数组的长度，记作 $\textit{suf}[i+1]$。
- 如果 $\textit{nums}[i-1] \le \textit{nums}[i+1]$，那么把 $\textit{nums}[i]$ 替换成区间 $[\textit{nums}[i-1],\textit{nums}[i+1]]$ 中的任意整数，就可以得到一个长为 $\textit{pre}[i-1] + 1 + \textit{suf}[i+1]$ 的非递减子数组。
- 也可以把 $\textit{nums}[i]$ 替换成 $\textit{nums}[i-1]$，拼在 $\textit{pre}[i-1]$ 的后面，得到一个长为 $\textit{pre}[i-1] + 1$ 的非递减子数组。
- 也可以把 $\textit{nums}[i]$ 替换成 $\textit{nums}[i+1]$，拼在 $\textit{suf}[i+1]$ 的前面，得到一个长为 $\textit{suf}[i+1] + 1$ 的非递减子数组。
- 所有情况取最大值。

对于 $\textit{suf}$，我们可以倒着遍历 $\textit{nums}$，如果 $\textit{nums}[i]\le \textit{nums}[i+1]$，那么 $\textit{nums}[i]$ 可以拼在 $\textit{suf}[i+1]$ 的前面，所以 $\textit{suf}[i] = \textit{suf}[i+1]+1$；否则 $\textit{suf}[i] = 1$。

对于 $\textit{pre}$，我们可以正着遍历 $\textit{nums}$，如果 $\textit{nums}[i-1]\le \textit{nums}[i]$，那么 $\textit{nums}[i]$ 可以拼在 $\textit{pre}[i-1]$ 的后面，所以 $\textit{pre}[i] = \textit{pre}[i-1]+1$；否则 $\textit{pre}[i] = 1$。

代码实现时，可以在遍历 $\textit{nums}$ 的同时计算 $\textit{pre}$，所以 $\textit{pre}$ 可以简化成一个变量。

[本题视频讲解](https://www.bilibili.com/video/BV19bkQBkEhG/?t=2m48s)，欢迎点赞关注~

```py [sol-Python3]
class Solution:
    def longestSubarray(self, nums: List[int]) -> int:
        n = len(nums)
        if n == 1:
            return 1

        suf = [0] * n
        suf[-1] = 1
        ans = 2
        for i in range(n - 2, 0, -1):
            if nums[i] <= nums[i + 1]:
                suf[i] = suf[i + 1] + 1
                ans = max(ans, suf[i] + 1)  # 把 nums[i-1] 拼在 suf[i] 前面
            else:
                suf[i] = 1

        pre = 1
        for i in range(1, n - 1):
            if nums[i - 1] <= nums[i + 1]:
                ans = max(ans, pre + 1 + suf[i + 1])  # 替换 nums[i]
            if nums[i - 1] <= nums[i]:
                pre += 1
                ans = max(ans, pre + 1)  # 把 nums[i+1] 拼在 pre 后面
            else:
                pre = 1
        return ans
```

```java [sol-Java]
class Solution {
    public int longestSubarray(int[] nums) {
        int n = nums.length;
        if (n == 1) {
            return 1;
        }

        int[] suf = new int[n];
        suf[n - 1] = 1;
        int ans = 2;
        for (int i = n - 2; i > 0; i--) {
            if (nums[i] <= nums[i + 1]) {
                suf[i] = suf[i + 1] + 1;
                ans = Math.max(ans, suf[i] + 1); // 把 nums[i-1] 拼在 suf[i] 前面
            } else {
                suf[i] = 1;
            }
        }

        int pre = 1;
        for (int i = 1; i < n - 1; i++) {
            if (nums[i - 1] <= nums[i + 1]) {
                ans = Math.max(ans, pre + 1 + suf[i + 1]); // 替换 nums[i]
            }
            if (nums[i - 1] <= nums[i]) {
                pre++;
                ans = Math.max(ans, pre + 1); // 把 nums[i+1] 拼在 pre 后面
            } else {
                pre = 1;
            }
        }
        return ans;
    }
}
```

```cpp [sol-C++]
class Solution {
public:
    int longestSubarray(vector<int>& nums) {
        int n = nums.size();
        if (n == 1) {
            return 1;
        }

        vector<int> suf(n);
        suf[n - 1] = 1;
        int ans = 2;
        for (int i = n - 2; i > 0; i--) {
            if (nums[i] <= nums[i + 1]) {
                suf[i] = suf[i + 1] + 1;
                ans = max(ans, suf[i] + 1); // 把 nums[i-1] 拼在 suf[i] 前面
            } else {
                suf[i] = 1;
            }
        }

        int pre = 1;
        for (int i = 1; i < n - 1; i++) {
            if (nums[i - 1] <= nums[i + 1]) {
                ans = max(ans, pre + 1 + suf[i + 1]); // 替换 nums[i]
            }
            if (nums[i - 1] <= nums[i]) {
                pre++;
                ans = max(ans, pre + 1); // 把 nums[i+1] 拼在 pre 后面
            } else {
                pre = 1;
            }
        }
        return ans;
    }
};
```

```go [sol-Go]
func longestSubarray(nums []int) int {
	n := len(nums)
	if n == 1 {
		return 1
	}

	suf := make([]int, n)
	suf[n-1] = 1
	ans := 2
	for i := n - 2; i > 0; i-- {
		if nums[i] <= nums[i+1] {
			suf[i] = suf[i+1] + 1
			ans = max(ans, suf[i]+1) // 把 nums[i-1] 拼在 suf[i] 前面
		} else {
			suf[i] = 1
		}
	}

	pre := 1
	for i := 1; i < n-1; i++ {
		if nums[i-1] <= nums[i+1] {
			ans = max(ans, pre+1+suf[i+1]) // 替换 nums[i]
		}
		if nums[i-1] <= nums[i] {
			pre++
			ans = max(ans, pre+1) // 把 nums[i+1] 拼在 pre 后面
		} else {
			pre = 1
		}
	}
	return ans
}
```

#### 复杂度分析

- 时间复杂度：$\mathcal{O}(n)$，其中 $n$ 是 $\textit{nums}$ 的长度。
- 空间复杂度：$\mathcal{O}(n)$。

## 方法二：分组循环

**适用场景**：按照题目要求，数组会被分割成若干组，每一组的判断/处理逻辑是相同的。

**核心思想**：

- 外层循环负责遍历组之前的准备工作（记录开始位置），和遍历组之后的统计工作（更新答案最大值）。
- 内层循环负责遍历组，找出这一组最远在哪结束。

这个写法的好处是，各个逻辑块分工明确，也不需要特判最后一组（易错点）。以我的经验，这个写法是所有写法中最不容易出 bug 的，推荐大家记住。

[例题讲解](https://leetcode.cn/problems/longest-even-odd-subarray-with-threshold/solutions/2528771/jiao-ni-yi-ci-xing-ba-dai-ma-xie-dui-on-zuspx/)

对于本题，把 $\textit{nums}$ 划分为若干段非递减子数组。修改非递减子数组的中间元素是无意义的，所以修改操作只会发生在非递减子数组的端点旁边。用分组循环找到非递减子数组的端点。

对于两段相邻的长度均大于 $1$ 的非递减子数组 $[a,b-1]$ 和 $[b,c]$：

- 如果 $\textit{nums}[b-2] \le \textit{nums}[b]$，那么把 $\textit{nums}[b-1]$ 改为 $\textit{nums}[b]$，即可让这两段合为一个非递减段。
- 如果 $\textit{nums}[b-1] \le \textit{nums}[b+1]$，那么把 $\textit{nums}[b]$ 改为 $\textit{nums}[b+1]$，即可让这两段合为一个非递减段。
- 否则这两段无法合并。一个非递减段 $[b,c]$ 通过修改 $\textit{nums}[b-1]$ 或者 $\textit{nums}[c+1]$，可以让长度再加一（但不能超过 $n$）。

```py [sol-Python3]
class Solution:
    def longestSubarray(self, nums: list[int]) -> int:
        n = len(nums)
        ans = pre_start = i = 0
        while i < n:
            start = i
            i += 1
            while i < n and nums[i - 1] <= nums[i]:
                i += 1

            # 当前非递减段为 [start, i-1]
            # 上一非递减段为 [pre_start, start-1]
            # 如果上一段的倒数第二个数 <= 当前这段的第一个数，
            # 或者上一段的倒数第一个数 <= 当前这段的第二个数，那么这两段可以拼起来
            if i - start > 1 and start - pre_start > 1 and (
                nums[start - 2] <= nums[start] or nums[start - 1] <= nums[start + 1]):
                ans = max(ans, i - pre_start)
            else:
                # 否则，当前这段通过修改 nums[start-1] 或者 nums[i]，可以让长度再加一（但不能超过 n）
                ans = max(ans, min(i - start + 1, n))

            pre_start = start
        return ans
```

```java [sol-Java]
class Solution {
    public int longestSubarray(int[] nums) {
        int n = nums.length;
        int preStart = 0;
        int ans = 0;
        for (int i = 0; i < n;) {
            int start = i;
            i++;
            while (i < n && nums[i - 1] <= nums[i]) {
                i++;
            }

            // 当前非递减段为 [start, i-1]
            // 上一非递减段为 [preStart, start-1]
            // 如果上一段的倒数第二个数 <= 当前这段的第一个数，
            // 或者上一段的倒数第一个数 <= 当前这段的第二个数，那么这两段可以拼起来
            if (i - start > 1 && start - preStart > 1 &&
                (nums[start - 2] <= nums[start] || nums[start - 1] <= nums[start + 1])) {
                ans = Math.max(ans, i - preStart);
            } else {
                // 否则，当前这段通过修改 nums[start-1] 或者 nums[i]，可以让长度再加一（但不能超过 n）
                ans = Math.max(ans, Math.min(i - start + 1, n));
            }

            preStart = start;
        }
        return ans;
    }
}
```

```cpp [sol-C++]
class Solution {
public:
    int longestSubarray(vector<int>& nums) {
        int n = nums.size();
        int pre_start = 0;
        int ans = 0;
        for (int i = 0; i < n;) {
            int start = i;
            i++;
            while (i < n && nums[i - 1] <= nums[i]) {
                i++;
            }

            // 当前非递减段为 [start, i-1]
            // 上一非递减段为 [preStart, start-1]
            // 如果上一段的倒数第二个数 <= 当前这段的第一个数，
            // 或者上一段的倒数第一个数 <= 当前这段的第二个数，那么这两段可以拼起来
            if (i - start > 1 && start - pre_start > 1 &&
                (nums[start - 2] <= nums[start] || nums[start - 1] <= nums[start + 1])) {
                ans = max(ans, i - pre_start);
            } else {
                // 否则，当前这段通过修改 nums[start-1] 或者 nums[i]，可以让长度再加一（但不能超过 n）
                ans = max(ans, min(i - start + 1, n));
            }

            pre_start = start;
        }
        return ans;
    }
};
```

```go [sol-Go]
func longestSubarray(nums []int) (ans int) {
	n := len(nums)
	preStart := 0
	for i := 0; i < n; {
		start := i
		i++
		for i < n && nums[i-1] <= nums[i] {
			i++
		}

		// 当前非递减段为 [start, i-1]
		// 上一非递减段为 [preStart, start-1]
		// 如果上一段的倒数第二个数 <= 当前这段的第一个数，
		// 或者上一段的倒数第一个数 <= 当前这段的第二个数，那么这两段可以拼起来
		if i-start > 1 && start-preStart > 1 &&
			(nums[start-2] <= nums[start] || nums[start-1] <= nums[start+1]) {
			ans = max(ans, i-preStart)
		} else {
			// 否则，当前这段通过修改 nums[start-1] 或者 nums[i]，可以让长度再加一（但不能超过 n）
			ans = max(ans, min(i-start+1, n))
		}

		preStart = start
	}
	return
}
```

#### 复杂度分析

- 时间复杂度：$\mathcal{O}(n)$，其中 $n$ 是 $\textit{nums}$ 的长度。二重循环的下标 $i$ 至多增加 $n$ 次，所以二重循环的循环次数是 $\mathcal{O}(n)$。
- 空间复杂度：$\mathcal{O}(1)$。

## 方法三：状态机 DP

做法类似 [1186. 删除一次得到子数组最大和](https://leetcode.cn/problems/maximum-subarray-sum-with-one-deletion/)，[我的题解](https://leetcode.cn/problems/maximum-subarray-sum-with-one-deletion/solutions/2321829/jiao-ni-yi-bu-bu-si-kao-dong-tai-gui-hua-hzz6/)。

仿照 1186 题，定义 $f[i][j]$ 表示非递减子数组右端点的下标是 $i$，在不能/可以替换元素的情况下，子数组的最长长度。为保证比大小时元素未被替换，这里规定 $\textit{nums}[i]$ 不能替换。

- 如果 $j=0$（不能替换）：
  - 如果 $\textit{nums}[i-1]\le \textit{nums}[i]$，我们可以拼在 $i-1$ 后面，问题变成非递减子数组右端点的下标是 $i-1$，在不能替换元素的情况下，子数组的最长长度，即 $f[i-1][0]$，得到 $f[i][0] = f[i-1][0] + 1$。
  - 否则只能 $\textit{nums}[i]$ 单独一个数，$f[i][0] = 1$。
  - **注**：$f[i][0]$ 等同于方法一的 $\textit{pre}[i]$。
- 如果 $j=1$（可以替换）：
  - 情况一：同上，如果 $\textit{nums}[i-1]\le \textit{nums}[i]$，那么 $f[i][1] = f[i-1][1] + 1$。
  - 情况二：如果 $\textit{nums}[i-2]\le \textit{nums}[i]$，那么可以替换 $\textit{nums}[i-1]$，问题变成非递减子数组右端点的下标是 $i-2$，在不能替换元素的情况下，子数组的最长长度，即 $f[i-2][0]$，得到 $f[i][1] = f[i-2][0] + 2$。否则不能拼接，只能替换 $\textit{nums}[i-1]$，得到 $f[i][1] = 2$。
  - 两种情况取最大值。

初始值：$f[0][j] = 1$。

最后计算 $f[i][1]$ 的最大值。

但这没有考虑子数组右端点的下标是 $i$，且替换 $\textit{nums}[i]$ 的情况。

我们替换 $\textit{nums}[i]$，拼在 $f[i-1][0]$ 的后面，得到 $f[i-1][0]+1$。所以还需要计算 $f[i-1][0]+1$ 的最大值。

最终答案为 $f[i][1]$ 的最大值，$f[i-1][0]+1$ 的最大值，二者取最大值。

### 优化前

```py [sol-Python3]
class Solution:
    def longestSubarray(self, nums: List[int]) -> int:
        n = len(nums)
        f = [[0, 0] for _ in range(n)]
        f[0] = [1, 1]

        ans = 1  # 以 nums[0] 结尾的子数组长度
        for i in range(1, n):
            if nums[i - 1] <= nums[i]:
                f[i][0] = f[i - 1][0] + 1
                f[i][1] = f[i - 1][1] + 1
            else:
                f[i][0] = 1
                # 不需要写 f[i][1] = 1，因为下面算出来的值至少是 2

            if i >= 2 and nums[i - 2] <= nums[i]:
                f[i][1] = max(f[i][1], f[i - 2][0] + 2)
            else:
                f[i][1] = max(f[i][1], 2)

            ans = max(ans, f[i - 1][0] + 1, f[i][1])
        return ans
```

```java [sol-Java]
class Solution {
    public int longestSubarray(int[] nums) {
        int n = nums.length;
        int[][] f = new int[n][2];
        f[0][0] = f[0][1] = 1;

        int ans = 1; // 以 nums[0] 结尾的子数组长度
        for (int i = 1; i < n; i++) {
            if (nums[i - 1] <= nums[i]) {
                f[i][0] = f[i - 1][0] + 1;
                f[i][1] = f[i - 1][1] + 1;
            } else {
                f[i][0] = 1;
                // 不需要写 f[i][1] = 1，因为下面算出来的值至少是 2
            }

            if (i >= 2 && nums[i - 2] <= nums[i]) {
                f[i][1] = Math.max(f[i][1], f[i - 2][0] + 2);
            } else {
                f[i][1] = Math.max(f[i][1], 2);
            }

            ans = Math.max(ans, Math.max(f[i - 1][0] + 1, f[i][1]));
        }
        return ans;
    }
}
```

```cpp [sol-C++]
class Solution {
public:
    int longestSubarray(vector<int>& nums) {
        int n = nums.size();
        vector<array<int, 2>> f(n);
        f[0] = {1, 1};

        int ans = 1; // 以 nums[0] 结尾的子数组长度
        for (int i = 1; i < n; i++) {
            if (nums[i - 1] <= nums[i]) {
                f[i][0] = f[i - 1][0] + 1;
                f[i][1] = f[i - 1][1] + 1;
            } else {
                f[i][0] = 1;
                // 不需要写 f[i][1] = 1，因为下面算出来的值至少是 2
            }

            if (i >= 2 && nums[i - 2] <= nums[i]) {
                f[i][1] = max(f[i][1], f[i - 2][0] + 2);
            } else {
                f[i][1] = max(f[i][1], 2);
            }

            // ans = max({ans, f[i - 1][0] + 1, f[i][1]}); 这种写法比下面的慢
            ans = max(ans, max(f[i - 1][0] + 1, f[i][1]));
        }
        return ans;
    }
};
```

```go [sol-Go]
func longestSubarray(nums []int) int {
	n := len(nums)
	f := make([][2]int, n)
	f[0] = [2]int{1, 1}

	ans := 1 // 以 nums[0] 结尾的子数组长度
	for i := 1; i < n; i++ {
		if nums[i-1] <= nums[i] {
			f[i][0] = f[i-1][0] + 1
			f[i][1] = f[i-1][1] + 1
		} else {
			f[i][0] = 1
			// 不需要写 f[i][1] = 1，因为下面算出来的值至少是 2
		}

		if i >= 2 && nums[i-2] <= nums[i] {
			f[i][1] = max(f[i][1], f[i-2][0]+2)
		} else {
			f[i][1] = max(f[i][1], 2)
		}

		ans = max(ans, f[i-1][0]+1, f[i][1])
	}
	return ans
}
```

### 空间优化

```py [sol-Python3]
# 更快的写法见【Python3 写法二】
class Solution:
    def longestSubarray(self, nums: List[int]) -> int:
        pre0, f0, f1 = 0, 1, 1

        ans = 1  # 以 nums[0] 结尾的子数组长度
        for i in range(1, len(nums)):
            tmp = f0
            if nums[i - 1] <= nums[i]:
                f0 += 1
                f1 += 1
            else:
                f0 = 1
                f1 = 0  # 清除旧数据

            if i >= 2 and nums[i - 2] <= nums[i]:
                f1 = max(f1, pre0 + 2)
            else:
                f1 = max(f1, 2)

            ans = max(ans, tmp + 1, f1)
            pre0 = tmp
        return ans
```

```py [sol-Python3 写法二]
class Solution:
    def longestSubarray(self, nums: List[int]) -> int:
        pre0, f0, f1 = 0, 1, 1

        ans = 1  # 以 nums[0] 结尾的子数组长度
        for i in range(1, len(nums)):
            tmp = f0
            if nums[i - 1] <= nums[i]:
                f0 += 1
                f1 += 1
            else:
                f0 = 1
                f1 = 0  # 清除旧数据

            if i >= 2 and nums[i - 2] <= nums[i]:
                if pre0 + 2 > f1: f1 = pre0 + 2
            else:
                if 2 > f1: f1 = 2

            if f1 > ans: ans = f1
            if tmp + 1 > ans: ans = tmp + 1
            pre0 = tmp
        return ans
```

```java [sol-Java]
class Solution {
    public int longestSubarray(int[] nums) {
        int pre0 = 0, f0 = 1, f1 = 1;

        int ans = 1; // 以 nums[0] 结尾的子数组长度
        for (int i = 1; i < nums.length; i++) {
            int tmp = f0;
            if (nums[i - 1] <= nums[i]) {
                f0++;
                f1++;
            } else {
                f0 = 1;
                f1 = 0; // 清除旧数据
            }

            if (i >= 2 && nums[i - 2] <= nums[i]) {
                f1 = Math.max(f1, pre0 + 2);
            } else {
                f1 = Math.max(f1, 2);
            }

            ans = Math.max(ans, Math.max(tmp + 1, f1));
            pre0 = tmp;
        }
        return ans;
    }
}
```

```cpp [sol-C++]
class Solution {
public:
    int longestSubarray(vector<int>& nums) {
        int pre0 = 0, f0 = 1, f1 = 1;

        int ans = 1; // 以 nums[0] 结尾的子数组长度
        for (int i = 1; i < nums.size(); i++) {
            int tmp = f0;
            if (nums[i - 1] <= nums[i]) {
                f0++;
                f1++;
            } else {
                f0 = 1;
                f1 = 0; // 清除旧数据
            }

            if (i >= 2 && nums[i - 2] <= nums[i]) {
                f1 = max(f1, pre0 + 2);
            } else {
                f1 = max(f1, 2);
            }

            ans = max(ans, max(tmp + 1, f1));
            pre0 = tmp;
        }
        return ans;
    }
};
```

```go [sol-Go]
func longestSubarray(nums []int) int {
	pre0, f0, f1 := 0, 1, 1

	ans := 1 // 以 nums[0] 结尾的子数组长度
	for i := 1; i < len(nums); i++ {
		tmp := f0
		if nums[i-1] <= nums[i] {
			f0++
			f1++
		} else {
			f0 = 1
			f1 = 0 // 清除旧数据
		}

		if i >= 2 && nums[i-2] <= nums[i] {
			f1 = max(f1, pre0+2)
		} else {
			f1 = max(f1, 2)
		}

		ans = max(ans, tmp+1, f1)
		pre0 = tmp
	}
	return ans
}
```

#### 复杂度分析

- 时间复杂度：$\mathcal{O}(n)$，其中 $n$ 是 $\textit{nums}$ 的长度。
- 空间复杂度：$\mathcal{O}(1)$。

## 思考题

1. 把「非递减」改成「严格递增」怎么做？
2. 把「子数组」改成「子序列」怎么做？解决非递减和严格递增两种情况。

欢迎在评论区分享你的思路/代码。

## 相似题目

- [3872. 替换最多一个元素后的最长等差子数组](https://leetcode.cn/problems/longest-arithmetic-sequence-after-changing-at-most-one-element/)
- [3830. 移除至多一个元素后的最长交替子数组](https://leetcode.cn/problems/longest-alternating-subarray-after-removing-at-most-one-element/)

## 专题训练

1. 动态规划题单的「**专题：前后缀分解**」和「**六、状态机 DP**」。
2. 双指针题单的「**六、分组循环**」。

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
