为方便读者理解，先讲排序的做法，然后讲不排序的做法。

**核心思路**：把 $\textit{nums}$ 从小到大排序，如果出现前缀和等于 $k$ 的情况，再做一些微调。

例如 $\textit{nums}=[1,2,3,4],\ k=3$，前两个数之和为 $k$。交换 $\textit{nums}[1]$ 和 $\textit{nums}[3]$，那么前两个数之和大于 $k$。由于 $\textit{nums}$ 中的元素都是正整数，所以前缀和严格递增（至多一个前缀和为 $k$），那么交换后，就没有等于 $k$ 的前缀和了。

但如果交换的两个数相等呢？例如 $\textit{nums}=[1,1,2,2],\ k=4$，前三个数之和为 $k$，交换 $\textit{nums}[2]$ 和 $\textit{nums}[3]$ 不改变数组。这种情况可以先把 $\textit{nums}[0]$ 和 $\textit{nums}[2]$ 交换，得到 $\textit{nums}=[2,1,1,2]$，前三个数之和仍然为 $k$。然后再交换 $\textit{nums}[2]$ 和 $\textit{nums}[3]$，此时前三个数之和大于 $k$。

一般地，如果前缀 $[0,i]$ 的元素和等于 $k$，那么：

- 如果 $i=n-1$，说明整个数组的元素和为 $k$。由于整个数组也是一个前缀，所以无解。
- 如果 $\textit{nums}$ 所有元素都相同，无法通过交换改变数组，无解。
- 否则有解。如果 $\textit{nums}[i] < \textit{nums}[n-1]$，那么交换 $\textit{nums}[i]$ 和 $\textit{nums}[n-1]$ 可以让前缀 $[0,i]$ 的元素和大于 $k$。由于前缀 $[0,i-1]$ 的元素和小于 $k$，且前缀和严格递增，所以交换后，不存在等于 $k$ 的前缀和。
- 如果 $\textit{nums}[i] = \textit{nums}[n-1]$，那么先交换 $\textit{nums}[i]$ 和 $\textit{nums}[0]$。此时前缀 $[0,i]$ 的元素和仍然为 $k$，但 $\textit{nums}[i] < \textit{nums}[n-1]$，变成上面的情况。

[本题视频讲解](https://www.bilibili.com/video/BV1PxCuzbExA/)，欢迎点赞关注~

## 优化前：排序

```py [sol-Python3]
class Solution:
    def rearrangeArray(self, nums: list[int], k: int) -> list[int]:
        nums.sort()

        n = len(nums)
        s = 0
        for i, x in enumerate(nums):
            s += x
            if s < k:
                continue
            if s == k:
                # 整个数组的元素和为 k，或者 nums 所有元素都相等
                if i == n - 1 or nums[0] == nums[-1]:
                    return []
                if nums[i] == nums[-1]:
                    nums[i], nums[0] = nums[0], nums[i]
                    # s 不变，此时 nums[i] < nums[-1]，那么下一行代码执行后，s > k
                nums[i], nums[-1] = nums[-1], nums[i]
            break

        return nums
```

```java [sol-Java]
class Solution {
    public int[] rearrangeArray(int[] nums, long k) {
        Arrays.sort(nums);

        int n = nums.length;
        long s = 0;
        for (int i = 0; i < n; i++) {
            s += nums[i];
            if (s < k) {
                continue;
            }
            if (s == k) {
                // 整个数组的元素和为 k，或者 nums 所有元素都相等
                if (i == n - 1 || nums[0] == nums[n - 1]) {
                    return new int[0];
                }
                if (nums[i] == nums[n - 1]) {
                    swap(nums, i, 0);
                    // s 不变，此时 nums[i] < nums[n-1]，那么下一行代码执行后，s > k
                }
                swap(nums, i, n - 1);
            }
            break;
        }
        return nums;
    }

    private void swap(int[] nums, int i, int j) {
        int tmp = nums[i];
        nums[i] = nums[j];
        nums[j] = tmp;
    }
}
```

```cpp [sol-C++]
class Solution {
public:
    vector<int> rearrangeArray(vector<int>& nums, long long k) {
        ranges::sort(nums);

        int n = nums.size();
        long long s = 0;
        for (int i = 0; i < n; i++) {
            s += nums[i];
            if (s < k) {
                continue;
            }
            if (s == k) {
                // 整个数组的元素和为 k，或者 nums 所有元素都相等
                if (i == n - 1 || nums[0] == nums[n - 1]) {
                    return {};
                }
                if (nums[i] == nums[n - 1]) {
                    swap(nums[i], nums[0]);
                    // s 不变，此时 nums[i] < nums[n-1]，那么下一行代码执行后，s > k
                }
                swap(nums[i], nums[n - 1]);
            }
            break;
        }
        return nums;
    }
};
```

```go [sol-Go]
func rearrangeArray(nums []int, k int64) []int {
	slices.Sort(nums)

	n := len(nums)
	s := int64(0)
	for i, x := range nums {
		s += int64(x)
		if s < k {
			continue
		}
		if s == k {
			// 整个数组的元素和为 k，或者 nums 所有元素都相等
			if i == n-1 || nums[0] == nums[n-1] {
				return nil
			}
			if nums[i] == nums[n-1] {
				nums[i], nums[0] = nums[0], nums[i]
				// s 不变，此时 nums[i] < nums[n-1]，那么下一行代码执行后，s > k
			}
			nums[i], nums[n-1] = nums[n-1], nums[i]
		}
		break
	}
	return nums
}
```

#### 复杂度分析

- 时间复杂度：$\mathcal{O}(n\log n)$，其中 $n$ 是 $\textit{nums}$ 的长度。瓶颈在排序上。
- 空间复杂度：$\mathcal{O}(1)$。忽略排序的栈开销。

## 优化：至多交换四次

回顾上面的构造过程，参与交换的只有 $\textit{nums}$ 的最小值与 $\textit{nums}$ 的最大值。

于是，把 $\textit{nums}$ 的最小值换到最左边，最大值换到最右边，就不用排序了。

```py [sol-Python3]
class Solution:
    def rearrangeArray(self, nums: list[int], k: int) -> list[int]:
        n = len(nums)
        min_i = nums.index(min(nums))
        nums[min_i], nums[0] = nums[0], nums[min_i]  # 最小值换到最左边

        max_i = nums.index(max(nums))
        nums[max_i], nums[-1] = nums[-1], nums[max_i]  # 最大值换到最右边

        # 其余逻辑不变
        s = 0
        for i, x in enumerate(nums):
            s += x
            if s < k:
                continue
            if s == k:
                if i == n - 1 or nums[0] == nums[-1]:
                    return []
                if nums[i] == nums[-1]:
                    nums[i], nums[0] = nums[0], nums[i]
                nums[i], nums[-1] = nums[-1], nums[i]
            break

        return nums
```

```java [sol-Java]
class Solution {
    public int[] rearrangeArray(int[] nums, long k) {
        int n = nums.length;
        int minI = 0;
        for (int i = 1; i < n; i++) {
            if (nums[i] < nums[minI]) {
                minI = i;
            }
        }
        swap(nums, minI, 0); // 最小值换到最左边

        int maxI = 0;
        for (int i = 1; i < n; i++) {
            if (nums[i] > nums[maxI]) {
                maxI = i;
            }
        }
        swap(nums, maxI, n - 1); // 最大值换到最右边

        // 其余逻辑不变
        long s = 0;
        for (int i = 0; i < n; i++) {
            s += nums[i];
            if (s < k) {
                continue;
            }
            if (s == k) {
                if (i == n - 1 || nums[0] == nums[n - 1]) {
                    return new int[0];
                }
                if (nums[i] == nums[n - 1]) {
                    swap(nums, i, 0);
                }
                swap(nums, i, n - 1);
            }
            break;
        }
        return nums;
    }

    private void swap(int[] nums, int i, int j) {
        int tmp = nums[i];
        nums[i] = nums[j];
        nums[j] = tmp;
    }
}
```

```cpp [sol-C++]
class Solution {
public:
    vector<int> rearrangeArray(vector<int>& nums, long long k) {
        int n = nums.size();
        int min_i = ranges::min_element(nums) - nums.begin();
        swap(nums[min_i], nums[0]); // 最小值换到最左边

        int max_i = ranges::max_element(nums) - nums.begin();
        swap(nums[max_i], nums[n - 1]); // 最大值换到最右边

        // 其余逻辑不变
        long long s = 0;
        for (int i = 0; i < n; i++) {
            s += nums[i];
            if (s < k) {
                continue;
            }
            if (s == k) {
                if (i == n - 1 || nums[0] == nums[n - 1]) {
                    return {};
                }
                if (nums[i] == nums[n - 1]) {
                    swap(nums[i], nums[0]);
                }
                swap(nums[i], nums[n - 1]);
            }
            break;
        }
        return nums;
    }
};
```

```go [sol-Go]
func rearrangeArray(nums []int, k int64) []int {
	n := len(nums)
	minI := slices.Index(nums, slices.Min(nums))
	nums[minI], nums[0] = nums[0], nums[minI] // 最小值换到最左边

	maxI := slices.Index(nums, slices.Max(nums))
	nums[maxI], nums[n-1] = nums[n-1], nums[maxI] // 最大值换到最右边

	// 其余逻辑不变
	s := int64(0)
	for i, x := range nums {
		s += int64(x)
		if s < k {
			continue
		}
		if s == k {
			if i == n-1 || nums[0] == nums[n-1] {
				return nil
			}
			if nums[i] == nums[n-1] {
				nums[i], nums[0] = nums[0], nums[i]
			}
			nums[i], nums[n-1] = nums[n-1], nums[i]
		}
		break
	}
	return nums
}
```

#### 复杂度分析

- 时间复杂度：$\mathcal{O}(n)$，其中 $n$ 是 $\textit{nums}$ 的长度。
- 空间复杂度：$\mathcal{O}(1)$。

## 优化：至多交换两次

设 $\textit{nums}$ 的前缀 $[0,i]$ 的元素和为 $s$。

如果 $s = k$：

- 如果 $i=n-1$，无解。
- 如果 $\textit{nums}[i] < \textit{nums}[i+1]$，那么交换这两个数可以让 $s > k$。由于前缀 $[0,i-1]$ 的元素和小于 $k$，且前缀和严格递增，所以交换后，不存在等于 $k$ 的前缀和。
- 如果 $\textit{nums}[i] > \textit{nums}[i+1]$，那么交换这两个数可以让 $s < k$ 且前缀 $[0,i+1]$ 的元素和大于 $k$。由于前缀和严格递增，所以交换后，不存在等于 $k$ 的前缀和。
- 如果 $\textit{nums}[i] = \textit{nums}[i+1]$：
    - 如果存在 $j$ 满足 $j < i$ 且 $\textit{nums}[j]\ne \textit{nums}[i]$，那么交换 $\textit{nums}[j]$ 和 $\textit{nums}[i]$ 后，$\textit{nums}[i] \ne \textit{nums}[i+1]$，变成上面两种情况之一。
    - 如果存在 $j$ 满足 $j > i+1$ 且 $\textit{nums}[j]\ne \textit{nums}[i+1]$，那么交换 $\textit{nums}[j]$ 和 $\textit{nums}[i+1]$ 后，$\textit{nums}[i] \ne \textit{nums}[i+1]$，变成上面两种情况之一。
    - 否则，$\textit{nums}$ 所有元素都相等，无解。

```py [sol-Python3]
class Solution:
    def rearrangeArray(self, nums: list[int], k: int) -> list[int] | None:
        n = len(nums)
        s = 0
        for i, x in enumerate(nums):
            s += x
            if s < k:
                continue
            if s == k:
                if i == n - 1:
                    return []
                if x == nums[i + 1]:
                    for j, y in enumerate(nums):
                        if y != x:
                            p = i if j < i else i + 1
                            nums[j], nums[p] = nums[p], nums[j]
                            # 交换后，nums[i] != nums[i+1]
                            break
                    else:  # 所有元素都相等
                        return []
                nums[i], nums[i + 1] = nums[i + 1], nums[i]
            break
        return nums
```

```java [sol-Java]
class Solution {
    public int[] rearrangeArray(int[] nums, long k) {
        int n = nums.length;
        long s = 0;
        for (int i = 0; i < n; i++) {
            int x = nums[i];
            s += x;
            if (s < k) {
                continue;
            }
            if (s == k) {
                if (i == n - 1) {
                    return new int[0];
                }
                if (x == nums[i + 1]) {
                    boolean allSame = true;
                    for (int j = 0; j < n; j++) {
                        if (nums[j] != x) {
                            int p = j < i ? i : i + 1;
                            swap(nums, j, p); // 交换后，nums[i] != nums[i+1]
                            allSame = false;
                            break;
                        }
                    }
                    if (allSame) {
                        return new int[0];
                    }
                }
                swap(nums, i, i + 1);
            }
            break;
        }
        return nums;
    }

    private void swap(int[] nums, int i, int j) {
        int tmp = nums[i];
        nums[i] = nums[j];
        nums[j] = tmp;
    }
}
```

```cpp [sol-C++]
class Solution {
public:
    vector<int> rearrangeArray(vector<int>& nums, long long k) {
        int n = nums.size();
        long long s = 0;
        for (int i = 0; i < n; i++) {
            int x = nums[i];
            s += x;
            if (s < k) {
                continue;
            }
            if (s == k) {
                if (i == n - 1) {
                    return {};
                }
                if (x == nums[i + 1]) {
                    bool all_same = true;
                    for (int j = 0; j < n; j++) {
                        if (nums[j] != x) {
                            int p = j < i ? i : i + 1;
                            swap(nums[j], nums[p]); // 交换后，nums[i] != nums[i+1]
                            all_same = false;
                            break;
                        }
                    }
                    if (all_same) {
                        return {};
                    }
                }
                swap(nums[i], nums[i + 1]);
            }
            break;
        }
        return nums;
    }
};
```

```go [sol-Go]
func rearrangeArray(nums []int, k int64) []int {
	n := len(nums)
	s := int64(0)
	for i, x := range nums {
		s += int64(x)
		if s < k {
			continue
		}
		if s == k {
			if i == n-1 {
				return nil
			}
			if x == nums[i+1] {
				allSame := true
				for j, y := range nums {
					if y != x {
						p := i
						if j > i {
							p++
						}
						nums[j], nums[p] = nums[p], nums[j] // 交换后，nums[i] != nums[i+1]
						allSame = false
						break
					}
				}
				if allSame {
					return nil
				}
			}
			nums[i], nums[i+1] = nums[i+1], nums[i]
		}
		break
	}
	return nums
}
```

#### 复杂度分析

- 时间复杂度：$\mathcal{O}(n)$，其中 $n$ 是 $\textit{nums}$ 的长度。
- 空间复杂度：$\mathcal{O}(1)$。

## 专题训练

见下面贪心与思维题单的「**六、构造题**」。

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
