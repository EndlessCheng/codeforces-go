## 方法一：模拟

按题意模拟即可。

```py [sol-Python3]
class Solution:
    def candyDistribution(self, numAdults: int, numChildren: int) -> int:
        ans = 0
        while True:
            adults = min(numAdults, 4)
            numAdults -= adults
            numChildren -= 12 - adults  # 剩余糖果分给儿童
            if numChildren < 0:  # Bob 收到了糖果
                return ans
            ans += 5
```

```java [sol-Java]
class Solution {
    public int candyDistribution(int numAdults, int numChildren) {
        int ans = 0;
        while (true) {
            int adults = Math.min(numAdults, 4);
            numAdults -= adults;
            numChildren -= 12 - adults; // 剩余糖果分给儿童
            if (numChildren < 0) { // Bob 收到了糖果
                return ans;
            }
            ans += 5;
        }
    }
}
```

```cpp [sol-C++]
class Solution {
public:
    int candyDistribution(int numAdults, int numChildren) {
        int ans = 0;
        while (true) {
            int adults = min(numAdults, 4);
            numAdults -= adults;
            numChildren -= 12 - adults; // 剩余糖果分给儿童
            if (numChildren < 0) { // Bob 收到了糖果
                return ans;
            }
            ans += 5;
        }
    }
};
```

```go [sol-Go]
func candyDistribution(numAdults, numChildren int) (ans int) {
	for {
		adults := min(numAdults, 4)
		numAdults -= adults
		numChildren -= 12 - adults // 剩余糖果分给儿童
		if numChildren < 0 { // Bob 收到了糖果
			return
		}
		ans += 5
	}
}
```

#### 复杂度分析

- 时间复杂度：$\mathcal{O}(\textit{numChildren})$。
- 空间复杂度：$\mathcal{O}(1)$。

## 方法二：数学公式（一）

整个流程可以分为三个阶段：

1. 如果 $\left\lfloor\dfrac{\textit{numAdults}}{4}\right\rfloor > \left\lfloor\dfrac{\textit{numChildren}}{8}\right\rfloor$，那么在 $\left\lfloor\dfrac{\textit{numChildren}}{8}\right\rfloor$ 个周期后（一个周期为 $5$ 分钟），儿童队列为空，Bob 收到糖果。
2. 把 $\textit{numChildren}$ 减少 $\left\lfloor\dfrac{\textit{numAdults}}{4}\right\rfloor\cdot 8 + 12 - \textit{numAdults}\bmod 4$。如果 $\textit{numChildren} < 0$，那么 Bob 在 $\left\lfloor\dfrac{\textit{numAdults}}{4}\right\rfloor$ 个周期后收到糖果。
3. Bob 在 $\left\lfloor\dfrac{\textit{numAdults}}{4}\right\rfloor + 1 + \left\lfloor\dfrac{\textit{numChildren}}{12}\right\rfloor$ 个周期后收到糖果。

```py [sol-Python3]
class Solution:
    def candyDistribution(self, numAdults: int, numChildren: int) -> int:
        if numAdults // 4 > numChildren // 8:
            return numChildren // 8 * 5

        numChildren -= numAdults // 4 * 8 + 12 - numAdults % 4
        if numChildren < 0:
            return numAdults // 4 * 5

        return (numAdults // 4 + 1 + numChildren // 12) * 5
```

```java [sol-Java]
class Solution {
    public int candyDistribution(int numAdults, int numChildren) {
        if (numAdults / 4 > numChildren / 8) {
            return numChildren / 8 * 5;
        }

        numChildren -= numAdults / 4 * 8 + 12 - numAdults % 4;
        if (numChildren < 0) {
            return numAdults / 4 * 5;
        }

        return (numAdults / 4 + 1 + numChildren / 12) * 5;
    }
}
```

```cpp [sol-C++]
class Solution {
public:
    int candyDistribution(int numAdults, int numChildren) {
        if (numAdults / 4 > numChildren / 8) {
            return numChildren / 8 * 5;
        }

        numChildren -= numAdults / 4 * 8 + 12 - numAdults % 4;
        if (numChildren < 0) {
            return numAdults / 4 * 5;
        }

        return (numAdults / 4 + 1 + numChildren / 12) * 5;
    }
};
```

```go [sol-Go]
func candyDistribution(numAdults, numChildren int) int {
	if numAdults/4 > numChildren/8 {
		return numChildren / 8 * 5
	}

	numChildren -= numAdults/4*8 + 12 - numAdults%4
	if numChildren < 0 {
		return numAdults / 4 * 5
	}

	return (numAdults/4 + 1 + numChildren/12) * 5
}
```

#### 复杂度分析

- 时间复杂度：$\mathcal{O}(1)$。
- 空间复杂度：$\mathcal{O}(1)$。

## 方法三：数学公式（二）

设 Bob 收到糖果时，一共发了 $k$ 袋糖果（$12k$ 颗糖果）。

其中 $4k$ 颗给成人，但这不能超过 $\textit{numAdults}$，所以成人一共得到

$$
\min(4k, \textit{numAdults})
$$

颗糖果。

所以儿童最多得到

$$
12k - \min(4k, \textit{numAdults}) = \max(8k,12k-\textit{numAdults})
$$

颗糖果。

Bob 要想得到糖果，需要满足

$$
\max(8k,12k-\textit{numAdults}) > \textit{numChildren}
$$

也就是 $8k > \textit{numChildren}$ 和 $12k-\textit{numAdults} > \textit{numChildren}$ 至少有一个成立。

最小的满足要求的 $k$ 为

$$
k = \min\left(\left\lfloor\dfrac{\textit{numChildren}}{8}\right\rfloor, \left\lfloor\dfrac{\textit{numChildren} + \textit{numAdults}}{12}\right\rfloor   \right) + 1
$$

答案为

$$
5(k-1)
$$

```py [sol-Python3]
class Solution:
    def candyDistribution(self, numAdults: int, numChildren: int) -> int:
        return min(numChildren // 8, (numChildren + numAdults) // 12) * 5
```

```java [sol-Java]
class Solution {
    public int candyDistribution(int numAdults, int numChildren) {
        return Math.min(numChildren / 8, (numChildren + numAdults) / 12) * 5;
    }
}
```

```cpp [sol-C++]
class Solution {
public:
    int candyDistribution(int numAdults, int numChildren) {
        return min(numChildren / 8, (numChildren + numAdults) / 12) * 5;
    }
};
```

```go [sol-Go]
func candyDistribution(numAdults, numChildren int) int {
	return min(numChildren/8, (numChildren+numAdults)/12) * 5
}
```

#### 复杂度分析

- 时间复杂度：$\mathcal{O}(1)$。
- 空间复杂度：$\mathcal{O}(1)$。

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
