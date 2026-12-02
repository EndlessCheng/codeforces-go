## 方法一：正序遍历（模拟）

由于 $\textit{nums}$ 的元素互不相同，且每次操作总是把一个在 $\textit{nums}$ 中的元素变成一个不在 $\textit{nums}$ 中的元素，所以每次操作后 $\textit{nums}$ 的元素仍然互不相同。

用哈希表维护每个元素的位置，这样可以快速知道 $\textit{operations}[i][0]$ 在哪。修改后，在哈希表中记录 $\textit{operations}[i][1]$ 的位置。

```py [sol-Python3]
class Solution:
    def arrayChange(self, nums: list[int], operations: list[list[int]]) -> list[int]:
        pos = {x: i for i, x in enumerate(nums)}

        for old, new in operations:
            i = pos.pop(old)
            nums[i] = new  # 替换
            pos[new] = i

        return nums
```

```java [sol-Java]
class Solution {
    public int[] arrayChange(int[] nums, int[][] operations) {
        Map<Integer, Integer> pos = HashMap.newHashMap(nums.length); // 预分配空间
        for (int i = 0; i < nums.length; i++) {
            pos.put(nums[i], i);
        }

        for (int[] op : operations) {
            int old = op[0];
            int new_ = op[1];
            int i = pos.remove(old);
            nums[i] = new_; // 替换
            pos.put(new_, i);
        }
        return nums;
    }
}
```

```cpp [sol-C++]
class Solution {
public:
    vector<int> arrayChange(vector<int>& nums, vector<vector<int>>& operations) {
        unordered_map<int, int> pos;
        for (int i = 0; i < nums.size(); i++) {
            pos[nums[i]] = i;
        }

        for (auto& op : operations) {
            int old = op[0], new_ = op[1];
            int i = pos[old];
            pos.erase(old);
            nums[i] = new_; // 替换
            pos[new_] = i;
        }
        return nums;
    }
};
```

```go [sol-Go]
func arrayChange(nums []int, operations [][]int) []int {
	pos := make(map[int]int, len(nums))
	for i, x := range nums {
		pos[x] = i
	}

	for _, op := range operations {
		old, new := op[0], op[1]
		i := pos[old]
		delete(pos, old)
		nums[i] = new // 替换
		pos[new] = i
	}
	return nums
}
```

#### 复杂度分析

- 时间复杂度：$\mathcal{O}(n+m)$，其中 $n$ 是 $\textit{nums}$ 的长度，$m$ 是 $\textit{operations}$ 的长度。
- 空间复杂度：$\mathcal{O}(n)$。注意我们删除了旧数据，任意时刻哈希表的大小都不超过 $n$。

## 方法二：倒序遍历

如果 $\textit{nums}$ 有重复元素呢？有没有更通用的做法？

例如，先把 $1$ 变成 $2$，再把 $2$ 变成 $3$。倒着看，就是 $2$ 变成 $3$；对于 $1$，可以通过 $2$ 要变成的数，直接知道**最终**会变成 $3$。

一般地，用哈希表 $\textit{mp}$ 记录每个数最终要变成什么数。设 $x=\textit{operations}[i][0],\ y=\textit{operations}[i][1]$。倒着遍历 $\textit{operations}$，把 $x$ 映射为 $\textit{mp}[y]$（如果 $\textit{mp}[y]$ 不存在则直接映射为 $y$），从而得到 $x$ 最终要变成的数。

如果 $\textit{operations}$ 有多个相同的 $x$ 呢？我们记录的是第一个 $x$。这正是我们需要的，毕竟都把 $x$ 替换掉了，后面就没有 $x$ 了，所以记录第一个 $x$ 才是对的。

[视频讲解](https://www.bilibili.com/video/BV1w34y1L7yu/) 第三题。

```py [sol-Python3]
class Solution:
    def arrayChange(self, nums: list[int], operations: list[list[int]]) -> list[int]:
        mp = {}
        for x, y in reversed(operations):
            mp[x] = mp.get(y, y)  # x 直接变为 y 要变成的数
        return [mp.get(x, x) for x in nums]
```

```java [sol-Java]
class Solution {
    public int[] arrayChange(int[] nums, int[][] operations) {
        Map<Integer, Integer> mp = new HashMap<>();
        for (int i = operations.length - 1; i >= 0; i--) {
            int x = operations[i][0];
            int y = operations[i][1];
            mp.put(x, mp.getOrDefault(y, y)); // x 直接变为 y 要变成的数
        }

        for (int i = 0; i < nums.length; i++) {
            nums[i] = mp.getOrDefault(nums[i], nums[i]);
        }
        return nums;
    }
}
```

```cpp [sol-C++]
class Solution {
public:
    vector<int> arrayChange(vector<int>& nums, vector<vector<int>>& operations) {
        unordered_map<int, int> mp;
        for (auto& op : operations | views::reverse) {
            int x = op[0], y = op[1];
            mp[x] = mp.contains(y) ? mp[y] : y; // x 直接变为 y 要变成的数
        }

        for (int& x : nums) {
            if (mp.contains(x)) {
                x = mp[x];
            }
        }
        return nums;
    }
};
```

```go [sol-Go]
func arrayChange(nums []int, operations [][]int) []int {
	mp := map[int]int{}
	for i := len(operations) - 1; i >= 0; i-- {
		op := operations[i]
		x, y := op[0], op[1]
		if mpY, ok := mp[y]; ok {
			y = mpY
		}
		mp[x] = y // x 直接变为 y 要变成的数
	}

	for i, x := range nums {
		if m, ok := mp[x]; ok {
			nums[i] = m
		}
	}
	return nums
}
```

#### 复杂度分析

- 时间复杂度：$\mathcal{O}(n+m)$，其中 $n$ 是 $\textit{nums}$ 的长度，$m$ 是 $\textit{operations}$ 的长度。
- 空间复杂度：$\mathcal{O}(m)$。返回值不计入。

## 专题训练

见下面思维题单 §5.4 逆向思维中的「**时光倒流**」。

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

