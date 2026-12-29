## 写法一：标准模板

请看 [LogTrick 入门教程](https://zhuanlan.zhihu.com/p/1933215367158830792)。

把子数组 AND 和子数组 GCD **绑定成一个 pair**，就可以套 LogTrick 模板啦~

[本题视频讲解](https://www.bilibili.com/video/BV1jv25zBEoE/?t=15m50s)，欢迎点赞关注~

```py [sol-Python3]
class Solution:
    def countSubarrays(self, nums: list[int]) -> int:
        data = []  # (子数组与值，子数组 GCD，最小左端点)
        ans = 0

        for i, x in enumerate(nums):
            # 计算右端点为 i 的子数组与值和 GCD
            for t in data:
                t[0] &= x
                t[1] = gcd(t[1], x)
            # x 单独一个数作为子数组
            data.append([x, x, i])

            # 原地去重（相同与值和 GCD 只保留最左边的）
            idx = 1
            for j in range(1, len(data)):
                if data[j][0] != data[j - 1][0] or data[j][1] != data[j - 1][1]:
                    data[idx] = data[j]
                    idx += 1
            del data[idx:]

            for k, (and_val, gcd_val, left) in enumerate(data):
                # 对于左端点在 [left, right]，右端点为 i 的子数组，与值都是 and_val，GCD 都是 gcd_val
                if and_val == gcd_val:
                    right = data[k + 1][2] - 1 if k < len(data) - 1 else i
                    ans += right - left + 1

        return ans
```

```java [sol-Java]
class Solution {
    public long countSubarrays(int[] nums) {
        List<int[]> data = new ArrayList<>(); // int[3]{子数组与值，子数组 GCD，最小左端点}
        long ans = 0;

        for (int i = 0; i < nums.length; i++) {
            int x = nums[i];
            // 计算右端点为 i 的子数组与值和 GCD
            for (int[] t : data) {
                t[0] &= x;
                t[1] = gcd(t[1], x);
            }
            // x 单独一个数作为子数组
            data.add(new int[]{x, x, i});

            // 原地去重（相同与值和 GCD 只保留最左边的）
            int m = 1;
            for (int j = 1; j < data.size(); j++) {
                if (data.get(j)[0] != data.get(j - 1)[0] || data.get(j)[1] != data.get(j - 1)[1]) {
                    data.set(m++, data.get(j));
                }
            }
            data.subList(m, data.size()).clear();

            for (int k = 0; k < m; k++) {
                // 对于左端点在 [left, right]，右端点为 i 的子数组，与值都是 andVal，GCD 都是 gcdVal
                int[] d = data.get(k);
                int andVal = d[0];
                int gcdVal = d[1];
                if (andVal == gcdVal) {
                    int left = d[2];
                    int right = k < m - 1 ? data.get(k + 1)[2] - 1 : i;
                    ans += right - left + 1;
                }
            }
        }

        return ans;
    }

    private int gcd(int a, int b) {
        while (a != 0) {
            int tmp = a;
            a = b % a;
            b = tmp;
        }
        return b;
    }
}
```

```cpp [sol-C++]
class Solution {
public:
    long long countSubarrays(vector<int>& nums) {
        vector<array<int, 3>> data; // {子数组与值，子数组 GCD，最小左端点}
        long long ans = 0;

        for (int i = 0; i < nums.size(); i++) {
            int x = nums[i];
            // 计算右端点为 i 的子数组与值和 GCD
            for (auto& [and_val, gcd_val, _] : data) {
                and_val &= x;
                gcd_val = gcd(gcd_val, x);
            }
            // x 单独一个数作为子数组
            data.push_back({x, x, i});

            // 原地去重（相同与值和 GCD 只保留最左边的）
            data.erase(ranges::unique(data, {}, [](auto& a) { return pair{a[0], a[1]}; }).begin(), data.end());

            int m = data.size();
            for (int k = 0; k < m; k++) {
                auto& [and_val, gcd_val, left] = data[k];
                // 对于左端点在 [left, right]，右端点为 i 的子数组，与值都是 and_val，GCD 都是 gcd_val
                if (and_val == gcd_val) {
                    int right = k + 1 < m ? data[k + 1][2] - 1 : i;
                    ans += right - left + 1;
                }
            }
        }

        return ans;
    }
};
```

```go [sol-Go]
func countSubarrays(nums []int) (ans int64) {
	type tuple struct{ and, gcd, left int } // 子数组与值，子数组 GCD，最小左端点
	data := []tuple{}

	for i, x := range nums {
		// 计算右端点为 i 的子数组与值和 GCD
		for j := range data {
			data[j].and &= x
			data[j].gcd = gcd(data[j].gcd, x)
		}
		// x 单独一个数作为子数组
		data = append(data, tuple{x, x, i})
		// 原地去重（相同与值和 GCD 只保留最左边的）
		data = slices.CompactFunc(data, func(p, q tuple) bool {
			return p.and == q.and && p.gcd == q.gcd
		})

		for k, t := range data {
			// 对于左端点在 [t.left, right]，右端点为 i 的子数组，与值都是 t.and，GCD 都是 t.gcd
			if t.and == t.gcd {
				right := i
				if k < len(data)-1 {
					right = data[k+1].left - 1
				}
				ans += int64(right - t.left + 1)
			}
		}
	}

	return
}

func gcd(a, b int) int {
	for a != 0 {
		a, b = b%a, a
	}
	return b
}
```

#### 复杂度分析

- 时间复杂度：$\mathcal{O}(n\log U)$，其中 $n$ 是 $\textit{nums}$ 的长度，$U=\max(\textit{nums})$。对于一个固定的右端点 $R$，当左端点 $L$ 不断向左移动，子数组 AND 只会变化 $\mathcal{O}(\log U)$ 次，子数组 GCD 只会变化 $\mathcal{O}(\log U)$ 次（GCD 要么不变要么至少减半），一共发生了 $\mathcal{O}(\log U) + \mathcal{O}(\log U) = \mathcal{O}(\log U)$ 次变化。此外，这也说明对于一个固定的右端点，子数组 GCD 的总循环次数为 $\mathcal{O}(\log U)$，一共循环了 $\mathcal{O}(n\log U)$ 次。
- 空间复杂度：$\mathcal{O}(\log U)$。

## 写法二：原地

复制一份 $\textit{nums}$ 数组，记作 $\textit{gcds}$。然后套用 [LogTrick 入门教程](https://zhuanlan.zhihu.com/p/1933215367158830792) 中的原地写法。

```py [sol-Python3]
class Solution:
    def countSubarrays(self, nums: list[int]) -> int:
        gcds = nums.copy()
        ans = same = 0  # same 记录右端点为 i 的合法子数组个数

        for i, x in enumerate(nums):
            same += 1  # 子数组 [i, i] 一定合法
            for j in range(i - 1, -1, -1):
                # nums[j] | x == x 等价于 nums[j] & x == nums[j]
                if nums[j] | x == x and x % gcds[j] == 0:
                    break  # AND 和 GCD 都不变
                if nums[j] == gcds[j]:
                    same -= 1  # 下面修改后，二者不相等，右端点为 i 的合法子数组个数减少一
                nums[j] &= x
                gcds[j] = gcd(gcds[j], x)
                if nums[j] == gcds[j]:
                    same += 1  # 右端点为 i 的合法子数组个数增加一
            ans += same

        return ans
```

```java [sol-Java]
class Solution {
    public long countSubarrays(int[] nums) {
        int[] gcds = nums.clone();
        int same = 0; // 右端点为 i 的合法子数组个数
        long ans = 0;

        for (int i = 0; i < nums.length; i++) {
            int x = nums[i];
            same++; // 子数组 [i, i] 一定合法
            for (int j = i - 1; j >= 0; j--) {
                if ((nums[j] & x) == nums[j] && x % gcds[j] == 0) {
                    break; // AND 和 GCD 都不变
                }
                if (nums[j] == gcds[j]) {
                    same--; // 下面修改后，二者不相等，右端点为 i 的合法子数组个数减少一
                }
                nums[j] &= x;
                gcds[j] = gcd(gcds[j], x);
                if (nums[j] == gcds[j]) {
                    same++; // 右端点为 i 的合法子数组个数增加一
                }
            }
            ans += same;
        }

        return ans;
    }

    private int gcd(int a, int b) {
        while (a != 0) {
            int tmp = a;
            a = b % a;
            b = tmp;
        }
        return b;
    }
}
```

```cpp [sol-C++]
class Solution {
public:
    long long countSubarrays(vector<int>& nums) {
        auto gcds = nums;
        int same = 0; // 右端点为 i 的合法子数组个数
        long long ans = 0;

        for (int i = 0; i < nums.size(); i++) {
            int x = nums[i];
            same++; // 子数组 [i, i] 一定合法
            for (int j = i - 1; j >= 0; j--) {
                if ((nums[j] & x) == nums[j] && x % gcds[j] == 0) {
                    break; // AND 和 GCD 都不变
                }
                if (nums[j] == gcds[j]) {
                    same--; // 下面修改后，二者不相等，右端点为 i 的合法子数组个数减少一
                }
                nums[j] &= x;
                gcds[j] = gcd(gcds[j], x);
                if (nums[j] == gcds[j]) {
                    same++; // 右端点为 i 的合法子数组个数增加一
                }
            }
            ans += same;
        }

        return ans;
    }
};
```

```go [sol-Go]
func countSubarrays(nums []int) (ans int64) {
	gcds := slices.Clone(nums)
	same := 0 // 右端点为 i 的合法子数组个数

	for i, x := range nums {
		same++ // 子数组 [i, i] 一定合法
		for j := i - 1; j >= 0; j-- {
			if nums[j]&x == nums[j] && x%gcds[j] == 0 {
				break // AND 和 GCD 都不变
			}
			if nums[j] == gcds[j] {
				same-- // 下面修改后，二者不相等，右端点为 i 的合法子数组个数减少一
			}
			nums[j] &= x
			gcds[j] = gcd(gcds[j], x)
			if nums[j] == gcds[j] {
				same++ // 右端点为 i 的合法子数组个数增加一
			}
		}
		ans += int64(same)
	}

	return
}

func gcd(a, b int) int {
	for a != 0 {
		a, b = b%a, a
	}
	return b
}
```

#### 复杂度分析

- 时间复杂度：$\mathcal{O}(n\log U)$，其中 $n$ 是 $\textit{nums}$ 的长度，$U=\max(\textit{nums})$。理由同写法一。
- 空间复杂度：$\mathcal{O}(n)$。注：如果能把两个 $32$ 位整数保存到同一个 $64$ 位整数的高低位（如 Go 语言），那么可以做到 $\mathcal{O}(1)$ 空间。

## 专题训练

见下面位运算题单的「**AND/OR LogTrick**」和「**GCD LogTrick**」。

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
