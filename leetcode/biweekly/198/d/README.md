分治解决：

- 递归处理 $\textit{nums}$ 的左半。
- 递归处理 $\textit{nums}$ 的右半。
- 计算横跨左半右半的子数组的极值比之和。

设左半的下标范围为 $[L,M]$，右半的下标范围为 $[M+1,R]$。

暴力的想法是，枚举子数组的左端点 $i=M,M-1,\ldots,L$，枚举子数组的右端点 $j=M+1,M+2,\ldots,R$，计算子数组的最大值和最小值。

对于一个固定的左端点 $i$，如果我们能**把右端点分类统计**，就能加速计算。

设子数组 $[i,M]$ 的最大值为 $\textit{lmax}$，最小值为 $\textit{lmin}$。

设 $p$ 是最大的满足子数组 $[M+1,j]$ 的最大值 $\le \textit{lmax}$ 的下标 $j$。

设 $q$ 是最大的满足子数组 $[M+1,j]$ 的最小值 $\ge \textit{lmin}$ 的下标 $j$。

这样可以把**子数组右端点**分为如下三段：

![lc4147-c.png](https://pic.leetcode.cn/1798080480-NZTjps-lc4147-c.png)

1. $M+1\le j\le \min(p,q)$。子数组 $[i,j]$ 的最大值为 $\textit{lmax}$，最小值为 $\textit{lmin}$，对答案的贡献为 $\dfrac{\textit{lmax}}{\textit{lmin}}(\min(p,q) - M)$。
2. $\min(p,q) < j \le \max(p,q)$。
   - 如果 $p < q$，子数组 $[i,j]$ 的最大值为子数组 $[M+1,j]$ 的最大值（记作 $\textit{rmax}[j]$），最小值为 $\textit{lmin}$，对答案的贡献为 $\dfrac{1}{\textit{lmin}} \displaystyle\sum_{j=p+1}^q \textit{rmax}[j]$，这可以用 [前缀和](https://leetcode.cn/problems/range-sum-query-immutable/solution/qian-zhui-he-ji-qi-kuo-zhan-fu-ti-dan-py-vaar/) 优化。
   - 如果 $q < p$，子数组 $[i,j]$ 的最大值为 $\textit{lmax}$，最小值为子数组 $[M+1,j]$ 的最小值（记作 $\textit{rmin}[j]$），对答案的贡献为 $\textit{lmax} \displaystyle\sum_{j=q+1}^p \dfrac{1}{\textit{rmin}[j]}$，这可以用前缀和优化。
3. $\max(p,q) < j \le R$。子数组 $[i,j]$ 的最大值为 $\textit{rmax}[j]$，最小值为 $\textit{rmin}[j]$，对答案的贡献为 $\displaystyle\sum_{j=\max(p,q)+1}^R \dfrac{\textit{rmax}[j]}{\textit{rmin}[j]}$，这可以用前缀和优化。

于是，预处理三个前缀和数组，枚举 $i$ 的同时用双指针更新 $p$ 和 $q$，即可快速计算答案。

递归边界：当 $L=R$ 时子数组只有一个数，子数组最大值等于最小值，对答案的贡献为 $1$。

[本题视频讲解](https://www.bilibili.com/video/BV1CvUWzjEDw/?t=48m50s)，欢迎点赞关注~

## 优化前

```py [sol-Python3]
class Solution:
    def extremumRatioSum(self, nums: list[int]) -> float:
        def solve(l: int, r: int) -> float:
            if l == r:
                return 1.0

            mid = (l + r) // 2
            res = solve(l, mid) + solve(mid + 1, r)

            # 预处理右半的前缀最大值、前缀最小值、三个前缀和
            size = r - mid
            r_max = [0] * (size + 1)
            r_min = [0] * (size + 1)
            sum_max = [0] * (size + 1)
            sum_min = [0] * (size + 1)
            sum_max_min = [0] * (size + 1)
            mx, mn = 0, inf
            for i in range(1, size + 1):
                x = nums[mid + i]
                mx = max(mx, x)
                mn = min(mn, x)
                r_max[i] = mx
                r_min[i] = mn
                sum_max[i] = sum_max[i - 1] + mx
                sum_min[i] = sum_min[i - 1] + 1 / mn
                sum_max_min[i] = sum_max_min[i - 1] + mx / mn

            p, q = 0, 0
            mx, mn = 0, inf
            for i in range(mid, l - 1, -1):
                mx = max(mx, nums[i])
                while p < size and r_max[p + 1] <= mx:
                    p += 1

                mn = min(mn, nums[i])
                while q < size and r_min[q + 1] >= mn:
                    q += 1

                # 最大值和最小值都来自左半
                res += min(p, q) * mx / mn
                if p < q:
                    # 最大值来自右半，最小值来自左半
                    res += (sum_max[q] - sum_max[p]) / mn
                elif q < p:
                    # 最大值来自左半，最小值来自右半
                    res += mx * (sum_min[p] - sum_min[q])
                # 最大值和最小值都来自右半
                res += sum_max_min[size] - sum_max_min[max(p, q)]

            return res

        return solve(0, len(nums) - 1)
```

```java [sol-Java]
class Solution {
    public double extremumRatioSum(int[] nums) {
        return solve(nums, 0, nums.length - 1);
    }

    private double solve(int[] nums, int l, int r) {
        if (l == r) {
            return 1;
        }

        int mid = (l + r) >>> 1;
        double res = solve(nums, l, mid) + solve(nums, mid + 1, r);

        // 预处理右半的前缀最大值、前缀最小值、三个前缀和
        int size = r - mid;
        int[] rMax = new int[size + 1];
        int[] rMin = new int[size + 1];
        int[] sumMax = new int[size + 1];
        double[] sumMin = new double[size + 1];
        double[] sumMaxMin = new double[size + 1];
        int mx = 0;
        int mn = Integer.MAX_VALUE;
        for (int i = 1; i <= size; i++) {
            int x = nums[mid + i];
            mx = Math.max(mx, x);
            mn = Math.min(mn, x);
            rMax[i] = mx;
            rMin[i] = mn;
            sumMax[i] = sumMax[i - 1] + mx;
            sumMin[i] = sumMin[i - 1] + 1.0 / mn;
            sumMaxMin[i] = sumMaxMin[i - 1] + (double) mx / mn;
        }

        int p = 0;
        int q = 0;
        mx = 0;
        mn = Integer.MAX_VALUE;
        for (int i = mid; i >= l; i--) {
            mx = Math.max(mx, nums[i]);
            while (p < size && rMax[p + 1] <= mx) {
                p++;
            }

            mn = Math.min(mn, nums[i]);
            while (q < size && rMin[q + 1] >= mn) {
                q++;
            }

            // 最大值和最小值都来自左半
            res += (double) (Math.min(p, q) * mx) / mn;
            if (p < q) {
                // 最大值来自右半，最小值来自左半
                res += (double) (sumMax[q] - sumMax[p]) / mn;
            } else if (q < p) {
                // 最大值来自左半，最小值来自右半
                res += mx * (sumMin[p] - sumMin[q]);
            }
            // 最大值和最小值都来自右半
            res += sumMaxMin[size] - sumMaxMin[Math.max(p, q)];
        }
        return res;
    }
}
```

```cpp [sol-C++]
class Solution {
public:
    double extremumRatioSum(vector<int>& nums) {
        double ans = 0;

        auto solve = [&](this auto&& solve, int l, int r) -> void {
            if (l == r) {
                ans++;
                return;
            }

            int mid = (l + r) / 2;
            solve(l, mid);
            solve(mid + 1, r);

            // 预处理右半的前缀最大值、前缀最小值、三个前缀和
            int size = r - mid;
            // 注意：在递归中创建 vector 很慢，更快的写法请看下面的优化代码
            vector<int> r_max(size + 1), r_min(size + 1), sum_max(size + 1);
            vector<double> sum_min(size + 1), sum_max_min(size + 1);
            int mx = 0, mn = INT_MAX;
            for (int i = 1; i <= size; i++) {
                int x = nums[mid + i];
                mx = max(mx, x);
                mn = min(mn, x);
                r_max[i] = mx;
                r_min[i] = mn;
                sum_max[i] = sum_max[i - 1] + mx;
                sum_min[i] = sum_min[i - 1] + 1.0 / mn;
                sum_max_min[i] = sum_max_min[i - 1] + 1.0 * mx / mn;
            }

            int p = 0, q = 0;
            mx = 0, mn = INT_MAX;
            for (int i = mid; i >= l; i--) {
                mx = max(mx, nums[i]);
                while (p < size && r_max[p + 1] <= mx) {
                    p++;
                }

                mn = min(mn, nums[i]);
                while (q < size && r_min[q + 1] >= mn) {
                    q++;
                }

                // 最大值和最小值都来自左半
                ans += 1.0 * (min(p, q) * mx) / mn;
                if (p < q) {
                    // 最大值来自右半，最小值来自左半
                    ans += 1.0 * (sum_max[q] - sum_max[p]) / mn;
                } else if (q < p) {
                    // 最大值来自左半，最小值来自右半
                    ans += mx * (sum_min[p] - sum_min[q]);
                }
                // 最大值和最小值都来自右半
                ans += sum_max_min[size] - sum_max_min[max(p, q)];
            }
        };

        solve(0, nums.size() - 1);
        return ans;
    }
};
```

```go [sol-Go]
func extremumRatioSum(nums []int) (ans float64) {
	var solve func(int, int)
	solve = func(l, r int) {
		if l == r {
			ans++
			return
		}

		mid := (l + r) / 2
		solve(l, mid)
		solve(mid+1, r)

		// 预处理右半的前缀最大值、前缀最小值、三个前缀和
		size := r - mid
		rMax := make([]int, size+1)
		rMin := make([]int, size+1)
		sumMax := make([]int, size+1)
		sumMin := make([]float64, size+1)
		sumMaxMin := make([]float64, size+1)
		mx, mn := 0, math.MaxInt
		for i := 1; i <= size; i++ {
			x := nums[mid+i]
			mx = max(mx, x)
			mn = min(mn, x)
			rMax[i] = mx
			rMin[i] = mn
			sumMax[i] = sumMax[i-1] + mx
			sumMin[i] = sumMin[i-1] + 1/float64(mn)
			sumMaxMin[i] = sumMaxMin[i-1] + float64(mx)/float64(mn)
		}

		p, q := 0, 0
		mx, mn = 0, math.MaxInt
		for i := mid; i >= l; i-- {
			mx = max(mx, nums[i])
			for p < size && rMax[p+1] <= mx {
				p++
			}

			mn = min(mn, nums[i])
			for q < size && rMin[q+1] >= mn {
				q++
			}

			// 最大值和最小值都来自左半
			ans += float64(min(p, q)*mx) / float64(mn)
			if p < q {
				// 最大值来自右半，最小值来自左半
				ans += float64(sumMax[q]-sumMax[p]) / float64(mn)
			} else if q < p {
				// 最大值来自左半，最小值来自右半
				ans += float64(mx) * (sumMin[p] - sumMin[q])
			}
			// 最大值和最小值都来自右半
			ans += sumMaxMin[size] - sumMaxMin[max(p, q)]
		}
	}

	solve(0, len(nums)-1)
	return
}
```

## 优化

在递归函数外面创建数组，这样可以避免在递归中反复创建数组。

此外，如果子数组 $[L,R]$ 所有数都相等，那么每个子数组的极值比都是 $1$，直接返回子数组的个数 $\dfrac{(R-L+1)(R-L+2)}{2}$。

```py [sol-Python3]
class Solution:
    def extremumRatioSum(self, nums: list[int]) -> float:
        m = (len(nums) + 3) // 2
        r_max = [0] * m
        r_min = [0] * m
        sum_max = [0] * m
        sum_min = [0] * m
        sum_max_min = [0] * m

        def solve(l: int, r: int) -> float:
            x0 = nums[l]
            if all(nums[i] == x0 for i in range(l + 1, r + 1)):
                sz = r - l + 1
                return sz * (sz + 1) // 2

            mid = (l + r) // 2
            res = solve(l, mid) + solve(mid + 1, r)

            # 预处理右半的前缀最大值、前缀最小值、三个前缀和
            size = r - mid
            mx, mn = 0, inf
            for i in range(1, size + 1):
                x = nums[mid + i]
                mx = max(mx, x)
                mn = min(mn, x)
                r_max[i] = mx
                r_min[i] = mn
                sum_max[i] = sum_max[i - 1] + mx
                sum_min[i] = sum_min[i - 1] + 1 / mn
                sum_max_min[i] = sum_max_min[i - 1] + mx / mn

            p, q = 0, 0
            mx, mn = 0, inf
            for i in range(mid, l - 1, -1):
                mx = max(mx, nums[i])
                while p < size and r_max[p + 1] <= mx:
                    p += 1

                mn = min(mn, nums[i])
                while q < size and r_min[q + 1] >= mn:
                    q += 1

                # 最大值和最小值都来自左半
                res += min(p, q) * mx / mn
                if p < q:
                    # 最大值来自右半，最小值来自左半
                    res += (sum_max[q] - sum_max[p]) / mn
                elif q < p:
                    # 最大值来自左半，最小值来自右半
                    res += mx * (sum_min[p] - sum_min[q])
                # 最大值和最小值都来自右半
                res += sum_max_min[size] - sum_max_min[max(p, q)]

            return res

        return solve(0, len(nums) - 1)
```

```java [sol-Java]
class Solution {
    private int[] rMax, rMin, sumMax;
    private double[] sumMin, sumMaxMin;

    public double extremumRatioSum(int[] nums) {
        int m = (nums.length + 3) / 2;
        rMax = new int[m];
        rMin = new int[m];
        sumMax = new int[m];
        sumMin = new double[m];
        sumMaxMin = new double[m];
        return solve(nums, 0, nums.length - 1);
    }

    private double solve(int[] nums, int l, int r) {
        int x0 = nums[l];
        boolean allSame = true;
        for (int i = l + 1; i <= r; i++) {
            if (nums[i] != x0) {
                allSame = false;
                break;
            }
        }
        if (allSame) {
            long sz = r - l + 1;
            return sz * (sz + 1) / 2;
        }

        int mid = (l + r) >>> 1;
        double res = solve(nums, l, mid) + solve(nums, mid + 1, r);

        // 预处理右半的前缀最大值、前缀最小值、三个前缀和
        int size = r - mid;
        int mx = 0;
        int mn = Integer.MAX_VALUE;
        for (int i = 1; i <= size; i++) {
            int x = nums[mid + i];
            mx = Math.max(mx, x);
            mn = Math.min(mn, x);
            rMax[i] = mx;
            rMin[i] = mn;
            sumMax[i] = sumMax[i - 1] + mx;
            sumMin[i] = sumMin[i - 1] + 1.0 / mn;
            sumMaxMin[i] = sumMaxMin[i - 1] + (double) mx / mn;
        }

        int p = 0;
        int q = 0;
        mx = 0;
        mn = Integer.MAX_VALUE;
        for (int i = mid; i >= l; i--) {
            mx = Math.max(mx, nums[i]);
            while (p < size && rMax[p + 1] <= mx) {
                p++;
            }

            mn = Math.min(mn, nums[i]);
            while (q < size && rMin[q + 1] >= mn) {
                q++;
            }

            // 最大值和最小值都来自左半
            res += (double) (Math.min(p, q) * mx) / mn;
            if (p < q) {
                // 最大值来自右半，最小值来自左半
                res += (double) (sumMax[q] - sumMax[p]) / mn;
            } else if (q < p) {
                // 最大值来自左半，最小值来自右半
                res += mx * (sumMin[p] - sumMin[q]);
            }
            // 最大值和最小值都来自右半
            res += sumMaxMin[size] - sumMaxMin[Math.max(p, q)];
        }
        return res;
    }
}
```

```cpp [sol-C++]
class Solution {
public:
    double extremumRatioSum(vector<int>& nums) {
        int m = (nums.size() + 3) / 2;
        vector<int> r_max(m), r_min(m), sum_max(m);
        vector<double> sum_min(m), sum_max_min(m);
        double ans = 0;

        auto solve = [&](this auto&& solve, int l, int r) -> void {
            int x0 = nums[l];
            bool all_same = true;
            for (int i = l + 1; i <= r; i++) {
                if (nums[i] != x0) {
                    all_same = false;
                    break;
                }
            }
            if (all_same) {
                long long sz = r - l + 1;
                ans += sz * (sz + 1) / 2;
                return;
            }

            int mid = (l + r) / 2;
            solve(l, mid);
            solve(mid + 1, r);

            // 预处理右半的前缀最大值、前缀最小值、三个前缀和
            int size = r - mid;
            int mx = 0, mn = INT_MAX;
            for (int i = 1; i <= size; i++) {
                int x = nums[mid + i];
                mx = max(mx, x);
                mn = min(mn, x);
                r_max[i] = mx;
                r_min[i] = mn;
                sum_max[i] = sum_max[i - 1] + mx;
                sum_min[i] = sum_min[i - 1] + 1.0 / mn;
                sum_max_min[i] = sum_max_min[i - 1] + 1.0 * mx / mn;
            }

            int p = 0, q = 0;
            mx = 0, mn = INT_MAX;
            for (int i = mid; i >= l; i--) {
                mx = max(mx, nums[i]);
                while (p < size && r_max[p + 1] <= mx) {
                    p++;
                }

                mn = min(mn, nums[i]);
                while (q < size && r_min[q + 1] >= mn) {
                    q++;
                }

                // 最大值和最小值都来自左半
                ans += 1.0 * (min(p, q) * mx) / mn;
                if (p < q) {
                    // 最大值来自右半，最小值来自左半
                    ans += 1.0 * (sum_max[q] - sum_max[p]) / mn;
                } else if (q < p) {
                    // 最大值来自左半，最小值来自右半
                    ans += mx * (sum_min[p] - sum_min[q]);
                }
                // 最大值和最小值都来自右半
                ans += sum_max_min[size] - sum_max_min[max(p, q)];
            }
        };

        solve(0, nums.size() - 1);
        return ans;
    }
};
```

```go [sol-Go]
func extremumRatioSum(nums []int) (ans float64) {
	m := (len(nums) + 3) / 2
	rMax := make([]int, m)
	rMin := make([]int, m)
	sumMax := make([]int, m)
	sumMin := make([]float64, m)
	sumMaxMin := make([]float64, m)

	var solve func(int, int)
	solve = func(l, r int) {
		x0 := nums[l]
		allSame := true
		for i := l + 1; i <= r; i++ {
			if nums[i] != x0 {
				allSame = false
				break
			}
		}
		if allSame {
			sz := r - l + 1
			ans += float64(sz * (sz + 1) / 2)
			return
		}

		mid := (l + r) / 2
		solve(l, mid)
		solve(mid+1, r)

		// 预处理右半的前缀最大值、前缀最小值、三个前缀和
		size := r - mid
		mx, mn := 0, math.MaxInt
		for i := 1; i <= size; i++ {
			x := nums[mid+i]
			mx = max(mx, x)
			mn = min(mn, x)
			rMax[i] = mx
			rMin[i] = mn
			sumMax[i] = sumMax[i-1] + mx
			sumMin[i] = sumMin[i-1] + 1/float64(mn)
			sumMaxMin[i] = sumMaxMin[i-1] + float64(mx)/float64(mn)
		}

		p, q := 0, 0
		mx, mn = 0, math.MaxInt
		for i := mid; i >= l; i-- {
			mx = max(mx, nums[i])
			for p < size && rMax[p+1] <= mx {
				p++
			}

			mn = min(mn, nums[i])
			for q < size && rMin[q+1] >= mn {
				q++
			}

			// 最大值和最小值都来自左半
			ans += float64(min(p, q)*mx) / float64(mn)
			if p < q {
				// 最大值来自右半，最小值来自左半
				ans += float64(sumMax[q]-sumMax[p]) / float64(mn)
			} else if q < p {
				// 最大值来自左半，最小值来自右半
				ans += float64(mx) * (sumMin[p] - sumMin[q])
			}
			// 最大值和最小值都来自右半
			ans += sumMaxMin[size] - sumMaxMin[max(p, q)]
		}
	}

	solve(0, len(nums)-1)
	return
}
```

#### 复杂度分析

- 时间复杂度：$\mathcal{O}(n\log n)$，其中 $n$ 是 $\textit{nums}$ 的长度。代码类似归并排序（都是分治套线性循环），所以时间复杂度同归并排序。
- 空间复杂度：$\mathcal{O}(n)$。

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
