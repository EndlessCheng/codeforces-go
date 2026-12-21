## 前置题目

1. **单调栈贡献法**：[907. 子数组的最小值之和](https://leetcode.cn/problems/sum-of-subarray-minimums/)，[我的题解](https://leetcode.cn/problems/sum-of-subarray-minimums/solutions/1930857/gong-xian-fa-dan-diao-zhan-san-chong-shi-gxa5/)。
2. **线段树二分**：[3479. 水果成篮 III](https://leetcode.cn/problems/fruits-into-baskets-iii/)，视频讲解 [从线段树二分的角度，带你发明线段树](https://www.bilibili.com/video/BV15gRaYZE5o/)。

## 横看成岭侧成峰

一个最小值为 $\textit{mn}$，最大值为 $\textit{mx}$ 的子数组 $A$，对答案的贡献为 $k = \left\lfloor\dfrac{\textit{mx}}{\textit{mn}}\right\rfloor$。这可以拆分为 $k$ 类：

- $A$ 属于最小值为 $\textit{mn}$，最大值至少为 $\textit{mn}$ 的子数组。
- $A$ 属于最小值为 $\textit{mn}$，最大值至少为 $2\cdot \textit{mn}$ 的子数组。
- $A$ 属于最小值为 $\textit{mn}$，最大值至少为 $3\cdot \textit{mn}$ 的子数组。
- ……
- $A$ 属于最小值为 $\textit{mn}$，最大值至少为 $k\cdot \textit{mn}$ 的子数组。
- 每类都贡献了 $1$，一共贡献 $k$。

问题等价于：

- 计算每一类的子数组的个数。

类似 907 题，我们可以枚举 $x = \textit{nums}[i]$ 作为子数组的最小值，枚举 $x,2x,3x,\ldots$ 作为子数组最大值的下界，求出对应的子数组个数，加到答案中。

由于 $\textit{nums}$ 所有元素互不相同，由调和级数可知，我们只会枚举 $\mathcal{O}(U\log n)$ 次，其中 $U=\max(\textit{nums})$。

## 公式

设 $U=\max(\textit{nums})$，根据上面的讨论，答案为

$$
\sum_{k=1}^U 满足\ \textit{mx}\ge k\cdot \textit{mn}\ 的子数组的个数
$$

正难则反，用所有子数组的个数，减去不满足要求的子数组的个数。设 $m = \dfrac{n(n+1)}{2}$，上式变为

$$
\begin{aligned}
    & \sum_{k=1}^U (m - 满足\ \textit{mx} < k\cdot \textit{mn}\ 的子数组的个数)      \\
={} & mU - \sum_{k=2}^U 满足\ \textit{mx} < k\cdot \textit{mn}\ 的子数组的个数        \\
\end{aligned}
$$

注意 $k=1$ 时 $\textit{mx}\ge \textit{mn}$ 恒成立，所以上式从 $k=2$ 开始。

## 方法一：二分

遍历 $\textit{nums}$，设 $x = \textit{nums}[i]$ 是子数组的最小值，枚举 $k$，把 $kx$ 作为子数组最大值的下界。

定义：

- $\textit{left}[i]$ 是 $x$ 左侧小于 $x$ 的最近元素的下标。如果不存在则为 $-1$。这可以用**单调栈**求出。
- $\textit{right}[i]$ 是 $x$ 右侧小于 $x$ 的最近元素的下标。如果不存在则为 $n$。这可以用单调栈求出。
- $p[i]$ 是在 $[\textit{left}[i]+1, i]$ 中的 $\ge kx$ 的最近元素的下标。如果不存在则为 $\textit{left}[i]$。这可以用**线段树二分**求出（或者单调栈二分）。
- $q[i]$ 是在 $[i,\textit{right}[i]-1]$ 中的 $\ge kx$ 的最近元素的下标。如果不存在则为 $\textit{right}[i]$。这可以用线段树二分求出。

那么包含 $x$ 的最大值小于 $kx$ 的子数组：

- 左端点的范围为 $[p[i] + 1, i]$。
- 右端点的范围为 $[i, q[i] - 1]$。

根据乘法原理，这样的子数组的个数为

$$
(i - p[i])\cdot(q[i] - i)
$$

**优化**：当 $kx > U$ 时，可以跳出内层循环（因为对于剩下的 $k$，$\textit{mx} < kx$ 恒成立）。这种包含 $x$ 的子数组的个数为

$$
(i - \textit{left}[i])\cdot(\textit{right}[i] - i)\cdot(U - \lfloor U/x \rfloor)
$$

[本题视频讲解](https://www.bilibili.com/video/BV1CvUWzjEDw/?t=13m16s)，欢迎点赞关注~

### 写法一：线段树二分

```py [sol-Python3]
class SegmentTree:
    def __init__(self, nums: list[int]):
        n = len(nums)
        self.t = [0] * (2 << (n - 1).bit_length())
        self._build(nums, 1, 0, n - 1)

    def _build(self, nums: list[int], node: int, l: int, r: int) -> None:
        if l == r:
            self.t[node] = nums[l]
            return
        m = (l + r) // 2
        self._build(nums, node * 2, l, m)
        self._build(nums, node * 2 + 1, m + 1, r)
        self.t[node] = max(self.t[node * 2], self.t[node * 2 + 1])

    # 查询 [ql, qr] 内第一个大于等于 target 的元素下标，不存在时返回 qr+1
    def find_first(self, node: int, l: int, r: int, ql: int, qr: int, target: int) -> int:
        if l > qr or r < ql or self.t[node] < target:
            return qr + 1
        if l == r:
            return l
        m = (l + r) // 2
        i = self.find_first(node * 2, l, m, ql, qr, target)
        if i > qr:
            i = self.find_first(node * 2 + 1, m + 1, r, ql, qr, target)
        return i

    # 查询 [ql, qr] 内最后一个大于等于 target 的元素下标，不存在时返回 ql-1
    def find_last(self, node: int, l: int, r: int, ql: int, qr: int, target: int) -> int:
        if l > qr or r < ql or self.t[node] < target:
            return ql - 1
        if l == r:
            return l
        m = (l + r) // 2
        i = self.find_last(node * 2 + 1, m + 1, r, ql, qr, target)
        if i < ql:
            i = self.find_last(node * 2, l, m, ql, qr, target)
        return i


class Solution:
    def extremumRatioSum(self, nums: list[int]) -> int:
        n = len(nums)
        # 对每个 i，求出左右两侧最近的小于 nums[i] 的数的下标
        # 左侧若不存在则为 -1，右侧若不存在则为 n
        left = [0] * n
        right = [n] * n
        st = [-1]  # 哨兵
        for i, x in enumerate(nums):
            while len(st) > 1 and nums[st[-1]] >= x:
                right[st.pop()] = i
            left[i] = st[-1]
            st.append(i)

        t = SegmentTree(nums)  # 维护区间最大值
        mx = max(nums)
        ans = n * (n + 1) // 2 * mx
        for i, (x, l, r) in enumerate(zip(nums, left, right)):
            for y in range(x * 2, mx + 1, x):
                # 找到左右两侧最近的 >= y 的位置
                p = t.find_last(1, 0, n - 1, l + 1, i, y)
                q = t.find_first(1, 0, n - 1, i, r - 1, y)
                # 左端点在 [p+1, i]，右端点在 [i, q-1] 的子数组都不合法
                ans -= (i - p) * (q - i)
            # 对于 k > mx/x 的情况，这些子数组都不合法
            ans -= (i - l) * (r - i) * (mx - mx // x)
        return ans
```

```java [sol-Java]
class SegmentTree {
    private final int[] t;

    SegmentTree(int[] nums) {
        int n = nums.length;
        t = new int[2 << (32 - Integer.numberOfLeadingZeros(n - 1))];
        build(nums, 1, 0, n - 1);
    }

    private void build(int[] nums, int node, int l, int r) {
        if (l == r) {
            t[node] = nums[l];
            return;
        }
        int m = (l + r) >> 1;
        build(nums, node * 2, l, m);
        build(nums, node * 2 + 1, m + 1, r);
        t[node] = Math.max(t[node * 2], t[node * 2 + 1]);
    }

    // 查询 [ql, qr] 内第一个大于等于 target 的元素下标，不存在时返回 qr+1
    public int findFirst(int node, int l, int r, int ql, int qr, int target) {
        if (l > qr || r < ql || t[node] < target) {
            return qr + 1;
        }
        if (l == r) {
            return l;
        }
        int m = (l + r) >> 1;
        int i = findFirst(node * 2, l, m, ql, qr, target);
        if (i > qr) {
            i = findFirst(node * 2 + 1, m + 1, r, ql, qr, target);
        }
        return i;
    }

    // 查询 [ql, qr] 内最后一个大于等于 target 的元素下标，不存在时返回 ql-1
    public int findLast(int node, int l, int r, int ql, int qr, int target) {
        if (l > qr || r < ql || t[node] < target) {
            return ql - 1;
        }
        if (l == r) {
            return l;
        }
        int m = (l + r) >> 1;
        int i = findLast(node * 2 + 1, m + 1, r, ql, qr, target);
        if (i < ql) {
            i = findLast(node * 2, l, m, ql, qr, target);
        }
        return i;
    }
}

class Solution {
    public long extremumRatioSum(int[] nums) {
        int n = nums.length;
        // 对每个 i，求出左右两侧最近的小于 nums[i] 的数的下标
        // 左侧若不存在则为 -1，右侧若不存在则为 n
        int[] left = new int[n];
        int[] right = new int[n];
        Arrays.fill(right, n);
        ArrayDeque<Integer> st = new ArrayDeque<>();
        st.push(-1); // 哨兵
        int mx = 0;
        for (int i = 0; i < n; i++) {
            int x = nums[i];
            mx = Math.max(mx, x);
            while (st.size() > 1 && nums[st.peek()] >= x) {
                right[st.pop()] = i;
            }
            left[i] = st.peek();
            st.push(i);
        }

        SegmentTree t = new SegmentTree(nums); // 维护区间最大值
        long ans = (long) n * (n + 1) / 2 * mx;
        for (int i = 0; i < n; i++) {
            int x = nums[i];
            int l = left[i];
            int r = right[i];
            for (int y = x * 2; y <= mx; y += x) {
                // 找到左右两侧最近的 >= y 的位置
                int p = t.findLast(1, 0, n - 1, l + 1, i, y);
                int q = t.findFirst(1, 0, n - 1, i, r - 1, y);
                // 左端点在 [p+1, i]，右端点在 [i, q-1] 的子数组都不合法
                ans -= (long) (i - p) * (q - i);
            }
            // 对于 k > mx/x 的情况，这些子数组都不合法
            ans -= (long) (i - l) * (r - i) * (mx - mx / x);
        }
        return ans;
    }
}
```

```cpp [sol-C++]
class SegmentTree {
    vector<int> t;

    void build(const vector<int>& nums, int node, int l, int r) {
        if (l == r) {
            t[node] = nums[l];
            return;
        }
        int m = (l + r) >> 1;
        build(nums, node * 2, l, m);
        build(nums, node * 2 + 1, m + 1, r);
        t[node] = max(t[node * 2], t[node * 2 + 1]);
    }

public:
    SegmentTree(const vector<int>& nums) {
        size_t n = nums.size();
        t.resize(2 << bit_width(n - 1));
        build(nums, 1, 0, n - 1);
    }

    // 查询 [ql, qr] 内第一个大于等于 target 的元素下标，不存在时返回 qr+1
    int find_first(int node, int l, int r, int ql, int qr, int target) {
        if (l > qr || r < ql || t[node] < target) {
            return qr + 1;
        }
        if (l == r) {
            return l;
        }
        int m = (l + r) >> 1;
        int i = find_first(node * 2, l, m, ql, qr, target);
        if (i > qr) {
            i = find_first(node * 2 + 1, m + 1, r, ql, qr, target);
        }
        return i;
    }

    // 查询 [ql, qr] 内最后一个大于等于 target 的元素下标，不存在时返回 ql-1
    int find_last(int node, int l, int r, int ql, int qr, int target) {
        if (l > qr || r < ql || t[node] < target) {
            return ql - 1;
        }
        if (l == r) {
            return l;
        }
        int m = (l + r) >> 1;
        int i = find_last(node * 2 + 1, m + 1, r, ql, qr, target);
        if (i < ql) {
            i = find_last(node * 2, l, m, ql, qr, target);
        }
        return i;
    }
};

class Solution {
public:
    long long extremumRatioSum(vector<int>& nums) {
        int n = nums.size();
        // 对每个 i，求出左右两侧最近的小于 nums[i] 的数的下标
        // 左侧若不存在则为 -1，右侧若不存在则为 n
        vector<int> left(n), right(n, n);
        stack<int> st;
        st.push(-1); // 哨兵
        for (int i = 0; i < n; i++) {
            while (st.size() > 1 && nums[st.top()] >= nums[i]) {
                right[st.top()] = i;
                st.pop();
            }
            left[i] = st.top();
            st.push(i);
        }

        SegmentTree t(nums); // 维护区间最大值
        int mx = ranges::max(nums);
        long long ans = 1LL * n * (n + 1) / 2 * mx;
        for (int i = 0; i < n; i++) {
            int x = nums[i], l = left[i], r = right[i];
            for (int y = x * 2; y <= mx; y += x) {
                // 找到左右两侧最近的 >= y 的位置
                int p = t.find_last(1, 0, n - 1, l + 1, i, y);
                int q = t.find_first(1, 0, n - 1, i, r - 1, y);
                // 左端点在 [p+1, i]，右端点在 [i, q-1] 的子数组都不合法
                ans -= 1LL * (i - p) * (q - i);
            }
            // 对于 k > mx/x 的情况，这些子数组都不合法
            ans -= 1LL * (i - l) * (r - i) * (mx - mx / x);
        }
        return ans;
    }
};
```

```go [sol-Go]
type seg []int

func newSegmentTree(nums []int) seg {
	n := len(nums)
	t := make(seg, 2<<bits.Len(uint(n-1)))
	t.build(nums, 1, 0, n-1)
	return t
}

func (t seg) build(nums []int, node, l, r int) {
	if l == r {
		t[node] = nums[l]
		return
	}
	m := (l + r) >> 1
	t.build(nums, node*2, l, m)
	t.build(nums, node*2+1, m+1, r)
	t[node] = max(t[node*2], t[node*2+1])
}

// 查询 [ql, qr] 内第一个大于等于 target 的元素下标，不存在时返回 qr+1
func (t seg) findFirst(node, l, r, ql, qr, target int) int {
	if l > qr || r < ql || t[node] < target {
		return qr + 1
	}
	if l == r {
		return l
	}
	m := (l + r) >> 1
	i := t.findFirst(node*2, l, m, ql, qr, target)
	if i > qr {
		i = t.findFirst(node*2+1, m+1, r, ql, qr, target)
	}
	return i
}

// 查询 [ql, qr] 内最后一个大于等于 target 的元素下标，不存在时返回 ql-1
func (t seg) findLast(node, l, r, ql, qr, target int) int {
	if l > qr || r < ql || t[node] < target {
		return ql - 1
	}
	if l == r {
		return l
	}
	m := (l + r) >> 1
	i := t.findLast(node*2+1, m+1, r, ql, qr, target)
	if i < ql {
		i = t.findLast(node*2, l, m, ql, qr, target)
	}
	return i
}

func extremumRatioSum(nums []int) int64 {
	n := len(nums)
	// 对每个 i，求出左右两侧最近的小于 nums[i] 的数的下标
	// 左侧若不存在则为 -1，右侧若不存在则为 n
	left := make([]int, n)
	right := make([]int, n)
	st := []int{-1} // 哨兵
	for i, x := range nums {
		for len(st) > 1 && nums[st[len(st)-1]] >= x {
			right[st[len(st)-1]] = i
			st = st[:len(st)-1]
		}
		left[i] = st[len(st)-1]
		st = append(st, i)
	}
	for _, i := range st[1:] {
		right[i] = n
	}

	t := newSegmentTree(nums) // 维护区间最大值
	mx := slices.Max(nums)
	ans := n * (n + 1) / 2 * mx
	for i, x := range nums {
		l, r := left[i], right[i]
		for y := x * 2; y <= mx; y += x {
			// 找到左右两侧最近的 >= y 的位置
			p := t.findLast(1, 0, n-1, l+1, i, y)
			q := t.findFirst(1, 0, n-1, i, r-1, y)
			// 左端点在 [p+1, i]，右端点在 [i, q-1] 的子数组都不合法
			ans -= (i - p) * (q - i)
		}
		// 对于 k > mx/x 的情况，这些子数组都不合法
		ans -= (i - l) * (r - i) * (mx - mx/x)
	}
	return int64(ans)
}
```

### 写法二：单调栈二分（常数更小）

```py [sol-Python3]
class Solution:
    def extremumRatioSum(self, nums: list[int]) -> int:
        n = len(nums)
        left = [0] * n
        right = [n] * n
        st = [-1]  # 哨兵
        st_l = []
        popped = []
        pop_cnt = [0] * n
        for i, x in enumerate(nums):
            while len(st) > 1 and nums[st[-1]] >= x:
                top = st.pop()
                right[top] = i
            left[i] = st[-1]
            st.append(i)

            # 从左到右构建一个单调递减栈，记录 pop 出的元素，便于后面撤销
            while st_l and nums[st_l[-1]] <= x:
                popped.append(st_l.pop())
                pop_cnt[i] += 1
            st_l.append(i)

        mx = max(nums)
        ans = n * (n + 1) // 2 * mx
        st_r = []  # 从右到左的单调递减栈
        for i in range(n - 1, -1, -1):
            x, l, r = nums[i], left[i], right[i]

            # 撤销在 i 的 push 操作
            st_l.pop()
            for _ in range(pop_cnt[i]):
                # 撤销在 i 的 pop 操作
                st_l.append(popped.pop())
            # 现在 st_l 是 nums[:i] 从左到右的单调递减栈

            lo_l = bisect_left(st_l, l + 1)
            lo_r = bisect_right(st_r, -r, key=lambda j: -j)

            for y in range(x * 2, mx + 1, x):
                # 找到左右两侧最近的 >= y 的位置
                j = bisect_right(st_l, -y, lo_l, key=lambda j: -nums[j]) - 1
                p = st_l[j] if j >= lo_l else l

                j = bisect_right(st_r, -y, lo_r, key=lambda j: -nums[j]) - 1
                q = st_r[j] if j >= lo_r else r

                # 左端点在 [p+1, i]，右端点在 [i, q-1] 的子数组都不合法
                ans -= (i - p) * (q - i)

            # 对于 k > mx/x 的情况，这些子数组都不合法
            ans -= (i - l) * (r - i) * (mx - mx // x)

            while st_r and nums[st_r[-1]] <= x:
                st_r.pop()
            st_r.append(i)

        return ans
```

```java [sol-Java]
class Solution {
    public long extremumRatioSum(int[] nums) {
        int n = nums.length;
        int[] left = new int[n];
        int[] right = new int[n];
        Arrays.fill(right, n);
        int[] st = new int[n + 1];
        st[0] = -1;
        int top = 0;
        int mx = 0;

        int[] stL = new int[n];
        int sizeL = 0;
        int[] popped = new int[n];
        int sizeP = 0;
        int[] popCnt = new int[n];

        for (int i = 0; i < n; i++) {
            int x = nums[i];
            mx = Math.max(mx, x);
            while (top > 0 && nums[st[top]] >= x) {
                right[st[top--]] = i;
            }
            left[i] = st[top];
            st[++top] = i;

            // 从左到右构建一个单调递减栈，记录 pop 出的元素，便于后面撤销
            while (sizeL > 0 && nums[stL[sizeL - 1]] <= x) {
                popped[sizeP++] = stL[--sizeL];
                popCnt[i]++;
            }
            stL[sizeL++] = i;
        }

        long ans = (long) n * (n + 1) / 2 * mx;
        int[] stR = new int[n];
        int sizeR = 0;

        for (int i = n - 1; i >= 0; i--) {
            int x = nums[i];
            int l = left[i];
            int r = right[i];

            // 撤销在 i 的 push 操作
            sizeL--;
            for (int j = 0; j < popCnt[i]; j++) {
                // 撤销在 i 的 pop 操作
                stL[sizeL++] = popped[--sizeP];
            }
            // 现在 stL 是 nums[0,i-1] 从左到右的单调递减栈

            int L = -1;
            int R = sizeL;
            while (L + 1 < R) {
                int mid = (L + R) >>> 1;
                if (stL[mid] <= l) {
                    L = mid;
                } else {
                    R = mid;
                }
            }
            int startL = L;

            L = -1;
            R = sizeR;
            while (L + 1 < R) {
                int mid = (L + R) >>> 1;
                if (stR[mid] >= r) {
                    L = mid;
                } else {
                    R = mid;
                }
            }
            int startR = L;

            for (int y = x * 2; y <= mx; y += x) {
                // 找到左右两侧最近的 >= y 的位置
                L = startL;
                R = sizeL;
                while (L + 1 < R) {
                    int mid = (L + R) >>> 1;
                    if (nums[stL[mid]] >= y) {
                        L = mid;
                    } else {
                        R = mid;
                    }
                }
                int p = L > startL ? stL[L] : l;

                L = startR;
                R = sizeR;
                while (L + 1 < R) {
                    int mid = (L + R) >>> 1;
                    if (nums[stR[mid]] >= y) {
                        L = mid;
                    } else {
                        R = mid;
                    }
                }
                int q = L > startR ? stR[L] : r;

                // 左端点在 [p+1, i]，右端点在 [i, q-1] 的子数组都不合法
                ans -= (long) (i - p) * (q - i);
            }

            // 对于 k > mx/x 的情况，这些子数组都不合法
            ans -= (long) (i - l) * (r - i) * (mx - mx / x);

            while (sizeR > 0 && nums[stR[sizeR - 1]] <= x) {
                sizeR--;
            }
            stR[sizeR++] = i;
        }

        return ans;
    }
}
```

```cpp [sol-C++]
class Solution {
public:
    long long extremumRatioSum(vector<int>& nums) {
        int n = nums.size();
        vector<int> left(n), right(n, n), st_l, pop_cnt(n);
        stack<int> st, popped;
        st.push(-1); // 哨兵
        for (int i = 0; i < n; i++) {
            int x = nums[i];
            while (st.size() > 1 && nums[st.top()] >= x) {
                right[st.top()] = i;
                st.pop();
            }
            left[i] = st.top();
            st.push(i);

            // 从左到右构建一个单调递减栈，记录 pop 出的元素，便于后面撤销
            while (!st_l.empty() && nums[st_l.back()] <= x) {
                popped.push(st_l.back());
                st_l.pop_back();
                pop_cnt[i]++;
            }
            st_l.push_back(i);
        }

        int mx = ranges::max(nums);
        long long ans = 1LL * n * (n + 1) / 2 * mx;
        vector<int> st_r; // 从右到左的单调递减栈
        for (int i = n - 1; i >= 0; i--) {
            int x = nums[i], l = left[i], r = right[i];

            // 撤销在 i 的 push 操作
            st_l.pop_back();
            for (int j = 0; j < pop_cnt[i]; j++) {
                // 撤销在 i 的 pop 操作
                st_l.push_back(popped.top());
                popped.pop();
            }
            // 现在 st_l 是 nums[0,i-1] 从左到右的单调递减栈

            auto it_l = ranges::lower_bound(st_l, l + 1);
            auto it_r = ranges::upper_bound(st_r, -r, {}, [](int j) { return -j; });

            for (int y = x * 2; y <= mx; y += x) {
                // 找到左右两侧最近的 >= y 的位置
                auto it = ranges::upper_bound(it_l, st_l.end(), -y, {}, [&](int j) { return -nums[j]; });
                int p = it > it_l ? *--it : l;

                it = ranges::upper_bound(it_r, st_r.end(), -y, {}, [&](int j) { return -nums[j]; });
                int q = it > it_r ? *--it : r;

                // 左端点在 [p+1, i]，右端点在 [i, q-1] 的子数组都不合法
                ans -= 1LL * (i - p) * (q - i);
            }

            // 对于 k > mx/x 的情况，这些子数组都不合法
            ans -= 1LL * (i - l) * (r - i) * (mx - mx / x);

            while (!st_r.empty() && nums[st_r.back()] <= x) {
                st_r.pop_back();
            }
            st_r.push_back(i);
        }

        return ans;
    }
};
```

```go [sol-Go]
func extremumRatioSum(nums []int) int64 {
	n := len(nums)
	left := make([]int, n)
	right := make([]int, n)
	st := []int{-1} // 哨兵
	stL := []int{}
	popped := []int{}
	popCnt := make([]int, n)
	for i, x := range nums {
		for len(st) > 1 && nums[st[len(st)-1]] >= x {
			top := st[len(st)-1]
			right[top] = i
			st = st[:len(st)-1]
		}
		left[i] = st[len(st)-1]
		st = append(st, i)

		// 从左到右构建一个单调递减栈，记录 pop 出的元素，便于后面撤销
		for len(stL) > 0 && nums[stL[len(stL)-1]] <= x {
			popped = append(popped, stL[len(stL)-1])
			popCnt[i]++
			stL = stL[:len(stL)-1]
		}
		stL = append(stL, i)
	}
	for _, i := range st[1:] {
		right[i] = n
	}

	mx := slices.Max(nums)
	ans := n * (n + 1) / 2 * mx
	stR := []int{} // 从右到左的单调递减栈
	for i := n - 1; i >= 0; i-- {
		x, l, r := nums[i], left[i], right[i]

		// 撤销在 i 的 push 操作
		stL = stL[:len(stL)-1]
		for range popCnt[i] {
			// 撤销在 i 的 pop 操作
			stL = append(stL, popped[len(popped)-1])
			popped = popped[:len(popped)-1]
		}
		// 现在 stL 是 nums[:i] 从左到右的单调递减栈

		subL := stL[sort.SearchInts(stL, l+1):]
		subR := stR[sort.Search(len(stR), func(j int) bool { return stR[j] < r }):]

		for y := x * 2; y <= mx; y += x {
			// 找到左右两侧最近的 >= y 的位置
			j := sort.Search(len(subL), func(j int) bool { return nums[subL[j]] < y }) - 1
			p := l
			if j >= 0 {
				p = subL[j]
			}

			j = sort.Search(len(subR), func(j int) bool { return nums[subR[j]] < y }) - 1
			q := r
			if j >= 0 {
				q = subR[j]
			}

			// 左端点在 [p+1, i]，右端点在 [i, q-1] 的子数组都不合法
			ans -= (i - p) * (q - i)
		}
		// 对于 k > mx/x 的情况，这些子数组都不合法
		ans -= (i - l) * (r - i) * (mx - mx/x)

		for len(stR) > 0 && nums[stR[len(stR)-1]] <= x {
			stR = stR[:len(stR)-1]
		}
		stR = append(stR, i)
	}
	return int64(ans)
}
```

#### 复杂度分析

- 时间复杂度：$\mathcal{O}(U\log ^2 n)$，其中 $n$ 是 $\textit{nums}$ 的长度，$U=\max(\textit{nums})$。预处理 $\mathcal{O}(n)$。由调和级数可知，我们只会枚举 $\mathcal{O}(U\log n)$ 次，每次二分需要 $\mathcal{O}(\log n)$ 的时间。由于所有元素互不相同，所以 $n\le U$，所以时间复杂度为 $\mathcal{O}(n + U\log ^2 n) = \mathcal{O}(U\log ^2 n)$。
- 空间复杂度：$\mathcal{O}(n)$。

## 方法二：从小到大处理 + 启发式合并

回顾上面的代码，假设把所有 $x$ 对应的 $y$ 全部合并到一个列表中，严格按照 $y$ 从小到大的顺序计算子数组个数，能否更快地求出 $p$ 和 $q$？

定义 $\textit{ranges}[i] = (\ell,r)$ 表示包含 $i$ 的下标范围 $(\ell,r)$ 内的每个元素值都小于当前阈值 $y$。

例如 $\textit{nums}=[6,3,1,5,2,4]$，现在 $y=4$，那么

- $\textit{ranges}[1] = (0,3)$。
- $\textit{ranges}[2] = (0,3)$。
- $\textit{ranges}[4] = (3,5)$。

对于 $x = \textit{nums}[2] = 1,\ y=4$ 的子数组个数（计算公式同方法一），我们可以通过 $\textit{ranges}[2]$ 立刻知道 $p=0,\ q=3$。

处理完所有和 $y=4$ 相关的子数组个数后，下一个阈值为 $y'=5$，在处理 $5$ 之前，更新 $\textit{ranges}$：

- $\textit{ranges}[1] = (0,5)$。
- $\textit{ranges}[2] = (0,5)$。
- $\textit{ranges}[3] = (0,5)$。
- $\textit{ranges}[4] = (0,5)$。

如何快速实现上述更新？

更新之前 $\textit{ranges}[1] = \textit{ranges}[2] = (0,3)$。如果 $\textit{ranges}[1]$ 和 $\textit{ranges}[2]$ 都是同一个 pair 的引用（指针），那么只需把指向的 pair 更新为 $(0,5)$，即可完成对 $\textit{ranges}[1]$ 和 $\textit{ranges}[2]$ 的更新。所以 $\textit{ranges}[i]$ 要保存 pair 的引用（指针）。把这一引用（指针）叫做「代表 pair」。

一般地，如果把 $\textit{ranges}$ 的 $[L_1,R_1]$ 与 $\textit{ranges}$ 的 $[L_2,R_2]$ 合并，并假设 $[L_1,R_1]$ 更短（如果不是则交换两个区间），那么：

1. 先更新 $[L_2,R_2]$ 的代表 pair 为这两个区间的代表 pair 的并集（记作 $P$），这样所有 $[L_2,R_2]$ 中的 $\textit{ranges}[i]$ 都更新为 $P$。
2. 然后把 $[L_1,R_1]$ 中的每个 $\textit{ranges}[i]$ 赋值为 $P$。

为方便合并，定义初始值 $\textit{ranges}[i] = (i-1,i+1)$。

```py [sol-Python3]
class Solution:
    def extremumRatioSum(self, nums: list[int]) -> int:
        n = len(nums)
        mx = max(nums)
        pos = [-1] * (mx + 1)
        todo = [[] for _ in range(mx + 1)]
        left = [0] * n
        right = [n] * n
        st = [-1]
        for i, x in enumerate(nums):
            pos[x] = i
            if x * 2 <= mx:
                todo[x * 2].append(i)
            while len(st) > 1 and nums[st[-1]] >= x:
                right[st.pop()] = i
            left[i] = st[-1]
            st.append(i)

        # ranges[i] 表示该下标范围（开区间）内的每个元素值都小于当前阈值 y
        ranges = [[i - 1, i + 1] for i in range(n)]

        # 启发式合并
        def merge(i: int, j: int) -> None:
            p, q = ranges[i], ranges[j]
            if p[1] - p[0] > q[1] - q[0]:
                p, q = q, p
            l, r = p
            q[0] = min(q[0], l)
            q[1] = max(q[1], r)
            for k in range(l + 1, r):
                ranges[k] = q

        ans = n * (n + 1) // 2  # k=1 的子数组一定合法

        # 计算 mn = nums[i], mx >= y 的子数组个数
        # 按照 y 从小到大的顺序处理
        for y, idx in enumerate(todo):
            for i in idx:
                l, r = ranges[i]
                tot = (i - left[i]) * (right[i] - i)  # 最小值为 nums[i] 的子数组个数
                cnt = tot - (i - max(left[i], l)) * (min(right[i], r) - i)  # 减去最大值 < y 的子数组个数
                if cnt == 0:
                    continue  # 对于 x=nums[i]，更大的 y=k*x，最大值 < y 的子数组的个数仍然是 tot，所以 cnt 仍然为 0
                ans += cnt
                nxt = y + nums[i]
                if nxt <= mx:
                    todo[nxt].append(i)

            todo[y] = None  # 保证空间复杂度

            i = pos[y]
            if i < 0:
                continue
            # 更新 ranges
            if i > 0 and nums[i - 1] < y:
                merge(i - 1, i)
            if i < n - 1 and nums[i + 1] < y:
                merge(i, i + 1)

        return ans
```

```java [sol-Java]
class Solution {
    public long extremumRatioSum(int[] nums) {
        int n = nums.length;
        int mx = 0;
        for (int x : nums) {
            mx = Math.max(mx, x);
        }

        int[] pos = new int[mx + 1];
        List<Integer>[] todo = new ArrayList[mx + 1];
        Arrays.setAll(todo, _ -> new ArrayList<>());
        int[] left = new int[n];
        int[] right = new int[n];
        Arrays.fill(right, n);
        int[] st = new int[n + 1];
        st[0] = -1;
        int top = 0;

        for (int i = 0; i < n; i++) {
            int x = nums[i];
            pos[x] = i + 1;
            if (x * 2 <= mx) {
                todo[x * 2].add(i);
            }
            while (top > 0 && nums[st[top]] >= x) {
                right[st[top--]] = i;
            }
            left[i] = st[top];
            st[++top] = i;
        }

        // ranges[i] 表示该下标范围（开区间）内的每个元素值都小于当前阈值 y
        int[][] ranges = new int[n][2];
        for (int i = 0; i < n; i++) {
            ranges[i][0] = i - 1;
            ranges[i][1] = i + 1;
        }

        long ans = (long) n * (n + 1) / 2; // k=1 的子数组一定合法

        // 计算 mn = nums[i], mx >= y 的子数组个数
        // 按照 y 从小到大的顺序处理
        for (int y = 0; y <= mx; y++) {
            for (int i : todo[y]) {
                int[] p = ranges[i];
                long tot = (long) (i - left[i]) * (right[i] - i); // 最小值为 nums[i] 的子数组个数
                long cnt = tot - (long) (i - Math.max(left[i], p[0])) * (Math.min(right[i], p[1]) - i); // 减去最大值 < y 的子数组个数
                if (cnt == 0) {
                    continue; // 对于 x=nums[i]，更大的 y=k*x，最大值 < y 的子数组的个数仍然是 tot，所以 cnt 仍然为 0
                }
                ans += cnt;
                int nxt = y + nums[i];
                if (nxt <= mx) {
                    todo[nxt].add(i);
                }
            }
            todo[y] = null; // 保证空间复杂度

            int i = pos[y] - 1;
            if (i < 0) {
                continue;
            }
            // 更新 ranges
            if (i > 0 && nums[i - 1] < y) {
                merge(ranges, i - 1, i);
            }
            if (i < n - 1 && nums[i + 1] < y) {
                merge(ranges, i, i + 1);
            }
        }
        return ans;
    }

    // 启发式合并
    private void merge(int[][] ranges, int i, int j) {
        int[] p = ranges[i];
        int[] q = ranges[j];
        if (p[1] - p[0] > q[1] - q[0]) {
            int[] tmp = p;
            p = q;
            q = tmp;
        }
        q[0] = Math.min(q[0], p[0]);
        q[1] = Math.max(q[1], p[1]);
        for (int k = p[0] + 1; k < p[1]; k++) {
            ranges[k] = q;
        }
    }
}
```

```cpp [sol-C++]
class Solution {
public:
    long long extremumRatioSum(vector<int>& nums) {
        int n = nums.size();
        int mx = ranges::max(nums);
        vector<int> pos(mx + 1, -1);
        vector<vector<int>> todo(mx + 1);
        vector<int> left(n), right(n, n);
        vector<int> st{-1}; // vector 性能比 stack 好点
        for (int i = 0; i < n; i++) {
            int x = nums[i];
            pos[x] = i;
            if (x * 2 <= mx) {
                todo[x * 2].push_back(i);
            }
            while (st.size() > 1 && nums[st.back()] >= x) {
                right[st.back()] = i;
                st.pop_back();
            }
            left[i] = st.back();
            st.push_back(i);
        }

        // ranges[i] 表示该下标范围内的每个元素值都小于当前阈值 y
        struct Pair { int l, r; }; // 开区间
        vector<Pair> _pairs(n);
        vector<Pair*> ranges(n);
        for (int i = 0; i < n; i++) {
            _pairs[i] = {i - 1, i + 1};
            ranges[i] = &_pairs[i];
        }

        // 启发式合并
        auto merge = [&](int i, int j) -> void {
            Pair* p = ranges[i];
            Pair* q = ranges[j];
            if (p->r - p->l > q->r - q->l) {
                swap(p, q);
            }
            q->l = min(q->l, p->l);
            q->r = max(q->r, p->r);
            for (int k = p->l + 1; k < p->r; k++) {
                ranges[k] = q;
            }
        };

        long long ans = 1LL * n * (n + 1) / 2; // k=1 的子数组一定合法

        // 计算 mn = nums[i], mx >= y 的子数组个数
        // 按照 y 从小到大的顺序处理
        for (int y = 1; y <= mx; y++) {
            for (int i : todo[y]) {
                Pair* p = ranges[i];
                long long tot = 1LL * (i - left[i]) * (right[i] - i); // 最小值为 nums[i] 的子数组个数
                long long cnt = tot - 1LL * (i - max(left[i], p->l)) * (min(right[i], p->r) - i); // 减去最大值 < y 的子数组个数
                if (cnt == 0) {
                    continue; // 对于 x=nums[i]，更大的 y=k*x，最大值 < y 的子数组的个数仍然是 tot，所以 cnt 仍然为 0
                }
                ans += cnt;
                int nxt = y + nums[i];
                if (nxt <= mx) {
                    todo[nxt].push_back(i);
                }
            }
            vector<int>().swap(todo[y]); // 释放 todo[y] 的空间，保证空间复杂度

            int i = pos[y];
            if (i < 0) {
                continue;
            }
            // 更新 ranges
            if (i > 0 && nums[i - 1] < y) {
                merge(i - 1, i);
            }
            if (i < n - 1 && nums[i + 1] < y) {
                merge(i, i + 1);
            }
        }
        return ans;
    }
};
```

```go [sol-Go]
func extremumRatioSum(nums []int) int64 {
	n := len(nums)
	mx := slices.Max(nums)
	pos := make([]int, mx+1)
	todo := make([][]int, mx+1)
	left := make([]int, n)
	right := make([]int, n)
	st := []int{-1}
	for i, x := range nums {
		pos[x] = i + 1
		if x*2 <= mx {
			todo[x*2] = append(todo[x*2], i)
		}
		for len(st) > 1 && nums[st[len(st)-1]] >= x {
			right[st[len(st)-1]] = i
			st = st[:len(st)-1]
		}
		left[i] = st[len(st)-1]
		st = append(st, i)
	}
	for _, i := range st[1:] {
		right[i] = n
	}

	type pair struct{ l, r int } // 开区间
	ranges := make([]*pair, n) // ranges[i] 表示该下标范围内的每个元素值都小于当前阈值 y
	for i := range ranges {
		ranges[i] = &pair{i - 1, i + 1}
	}

	// 启发式合并
	merge := func(i, j int) {
		p, q := ranges[i], ranges[j]
		if p.r-p.l > q.r-q.l {
			p, q = q, p
		}
		q.l = min(q.l, p.l)
		q.r = max(q.r, p.r)
		for k := p.l + 1; k < p.r; k++ {
			ranges[k] = q
		}
	}

	ans := n * (n + 1) / 2 // k=1 的子数组一定合法

	// 计算 mn = nums[i], mx >= y 的子数组个数
	// 按照 y 从小到大的顺序处理
	for y, idx := range todo {
		for _, i := range idx {
			p := ranges[i]
			tot := (i - left[i]) * (right[i] - i) // 最小值为 nums[i] 的子数组个数
			cnt := tot - (i-max(left[i], p.l))*(min(right[i], p.r)-i) // 减去最大值 < y 的子数组个数
			if cnt == 0 {
				continue // 对于 x=nums[i]，更大的 y=k*x，最大值 < y 的子数组的个数仍然是 tot，所以 cnt 仍然为 0
			}
			ans += cnt
			nxt := y + nums[i]
			if nxt <= mx {
				todo[nxt] = append(todo[nxt], i)
			}
		}
		todo[y] = nil // 保证空间复杂度

		i := pos[y] - 1
		if i < 0 {
			continue
		}
		// 更新 ranges
		if i > 0 && nums[i-1] < y {
			merge(i-1, i)
		}
		if i < n-1 && nums[i+1] < y {
			merge(i, i+1)
		}
	}
	return int64(ans)
}
```

#### 复杂度分析

- 时间复杂度：$\mathcal{O}(U\log n)$，其中 $n$ 是 $\textit{nums}$ 的长度，$U=\max(\textit{nums})$。在启发式合并中，每个小区间的元素合并后，所在区间的长度至少翻倍，由于区间长度至多 $\mathcal{O}(n)$，所以至多翻倍 $\mathcal{O}(\log n)$ 次，所以所有合并的循环次数之和为 $\mathcal{O}(n\log n)$。同方法一，处理 $\textit{todo}$ 的二重循环的循环次数为 $\mathcal{O}(U\log n)$。由于所有元素互不相同，所以 $n\le U$，所以时间复杂度为 $\mathcal{O}(n\log n + U\log n) = \mathcal{O}(U\log n)$。
- 空间复杂度：$\mathcal{O}(U)$。

## 专题训练

1. 单调栈题单的「**三、贡献法**」。
2. 数据结构题单的「**§8.3 线段树（无区间更新）**」。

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
