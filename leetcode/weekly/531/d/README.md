把一个排列视作有向图中的一个节点，那么有向图有 $n!$ 个节点。设反转排列 $X$ 的前 $\textit{pre}[i]$ 个数后，得到排列 $Y$，添加一条 $X\to Y$ 的有向边，边权为 $\textit{cost}[i]$。

问题变成：

- 计算从起点 $\textit{nums}$ 到终点 $\textit{target} = [0,1,2,\ldots,n-1]$ 的最短路长度。

本题边权非负，可以用 [Dijkstra 算法](https://leetcode.cn/problems/network-delay-time/solution/liang-chong-dijkstra-xie-fa-fu-ti-dan-py-ooe8/) 解决。

周日下午两点 [B站@灵茶山艾府](https://space.bilibili.com/206214) 直播讲题，欢迎关注~

```py [sol-Python3]
class Solution:
    def sortArray(self, nums: list[int], pre: list[int], cost: list[int]) -> int:
        start = tuple(nums)
        target = tuple(range(len(nums)))
        dis = {start: 0}
        h = [(0, start)]

        while h:
            d, x = heappop(h)
            if d > dis[x]:
                continue
            if x == target:
                return d
            for k, w in zip(pre, cost):
                y = x[:k][::-1] + x[k:]  # 反转 x 的前 k 个数
                new_d = d + w
                if new_d < dis.get(y, inf):
                    dis[y] = new_d
                    heappush(h, (new_d, y))

        return -1
```

```java [sol-Java]
class Solution {
    public int sortArray(int[] nums, int[] pre, int[] cost) {
        int n = nums.length;
        List<Integer> start = new ArrayList<>(n);
        for (int x : nums) {
            start.add(x);
        }

        List<Integer> target = new ArrayList<>(n);
        for (int i = 0; i < n; i++) {
            target.add(i);
        }

        Map<List<Integer>, Integer> dis = new HashMap<>();
        record Pair(int d, List<Integer> x) {
        }
        PriorityQueue<Pair> pq = new PriorityQueue<>((a, b) -> a.d - b.d);
        dis.put(start, 0);
        pq.offer(new Pair(0, start));

        while (!pq.isEmpty()) {
            Pair top = pq.poll();
            int d = top.d;
            List<Integer> x = top.x;
            if (x.equals(target)) {
                return d;
            }
            if (d > dis.get(x)) {
                continue;
            }

            for (int i = 0; i < pre.length; i++) {
                List<Integer> y = new ArrayList<>(x);
                Collections.reverse(y.subList(0, pre[i]));
                int newD = d + cost[i];
                if (newD < dis.getOrDefault(y, Integer.MAX_VALUE)) {
                    dis.put(y, newD);
                    pq.offer(new Pair(newD, y));
                }
            }
        }

        return -1;
    }
}
```

```cpp [sol-C++]
class Solution {
public:
    int sortArray(vector<int>& nums, vector<int>& pre, vector<int>& cost) {
        using Perm = vector<int>;
        Perm target(nums.size());
        ranges::iota(target, 0);

        map<Perm, int> dis = {{nums, 0}}; // 或者手写哈希 + umap
        priority_queue<pair<int, Perm>, vector<pair<int, Perm>>, greater<>> pq;
        pq.emplace(0, nums);

        while (!pq.empty()) {
            auto [d, x] = pq.top();
            pq.pop();
            if (x == target) {
                return d;
            }
            if (d > dis[x]) {
                continue;
            }

            for (int i = 0; i < pre.size(); i++) {
                Perm y = x;
                reverse(y.begin(), y.begin() + pre[i]);
                int new_d = d + cost[i];
                if (!dis.contains(y) || new_d < dis[y]) {
                    dis[y] = new_d;
                    pq.emplace(new_d, y);
                }
            }
        }

        return -1;
    }
};
```

```go [sol-Go]
func sortArray(nums []int, pre []int, cost []int) int {
	n := len(nums)
	_start := make([]byte, n)
	_target := make([]byte, n)
	for i, x := range nums {
		_start[i] = byte(x)
		_target[i] = byte(i)
	}
	start := string(_start)
	target := string(_target)

	dis := map[string]int{start: 0}
	h := &hp{{0, start}}

	for h.Len() > 0 {
		cur := heap.Pop(h).(pair)
		d, x := cur.d, cur.x
		if x == target {
			return d
		}
		if d > dis[x] {
			continue
		}

		for i, k := range pre {
			t := []byte(x)
			slices.Reverse(t[:k])
			y := string(t)
			newD := d + cost[i]
			if oldD, ok := dis[y]; !ok || newD < oldD {
				dis[y] = newD
				heap.Push(h, pair{newD, y})
			}
		}
	}

	return -1
}

type pair struct {
	d int
	x string
}
type hp []pair

func (h hp) Len() int           { return len(h) }
func (h hp) Less(i, j int) bool { return h[i].d < h[j].d }
func (h hp) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *hp) Push(v any)        { *h = append(*h, v.(pair)) }
func (h *hp) Pop() any          { a := *h; v := a[len(a)-1]; *h = a[:len(a)-1]; return v }
```

#### 复杂度分析

- 时间复杂度：$\mathcal{O}(n!nm\log (n!m))$，其中 $n$ 是 $\textit{nums}$ 的长度，$m$ 是 $\textit{pre}$ 的长度，$V = n!$ 是有向图的节点个数，$E = n!m$ 是有向图的边数。基于懒删除堆的 Dijkstra 算法的时间复杂度通常为 $\mathcal{O}(V + E\log E)$，本题每个节点都是一个长为 $n$ 的数组（元组），要多乘一个 $n$。
- 空间复杂度：$\mathcal{O}(n!nm)$。Dijkstra 算法的空间复杂度通常为 $\mathcal{O}(V + E)$，本题每个节点都是一个长为 $n$ 的数组，要多乘一个 $n$。

## 专题训练

见下面图论题单的「**§3.1 单源最短路：Dijkstra 算法**」。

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
