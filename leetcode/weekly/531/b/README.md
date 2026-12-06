本题是标准的网格图 BFS。

**模板题**：[1926. 迷宫中离入口最近的出口](https://leetcode.cn/problems/nearest-exit-from-entrance-in-maze/)，[我的题解](https://leetcode.cn/problems/nearest-exit-from-entrance-in-maze/solutions/869437/go-bfs-by-endlesscheng-k2cu/)。

周日下午两点 [B站@灵茶山艾府](https://space.bilibili.com/206214) 直播讲题，欢迎关注~

```py [sol-Python3]
dirs = (-1, 0), (0, 1), (1, 0), (0, -1)  # 上右下左

class Solution:
    def minStepsToTarget(self, grid: list[list[int]], target: list[int]) -> int:
        m, n = len(grid), len(grid[0])
        vis = [[False] * n for _ in range(m)]
        q = []

        for i, row in enumerate(grid):
            for j, mask in enumerate(row):
                if i == 0 and mask & 1 or \
                        j == n - 1 and mask & 2 or \
                        i == m - 1 and mask & 4 or \
                        j == 0 and mask & 8:
                    q.append((i, j))  # 可以从 (i,j) 进入网格图
                    vis[i][j] = True

        tx, ty = target
        step = 1
        while q:
            tmp = q
            q = []
            for x, y in tmp:
                if x == tx and y == ty:
                    return step
                mask = grid[x][y]
                for i, (dx, dy) in enumerate(dirs):
                    nx, ny = x + dx, y + dy
                    if mask >> i & 1 and 0 <= nx < m and 0 <= ny < n and not vis[nx][ny]:
                        vis[nx][ny] = True
                        q.append((nx, ny))
            step += 1

        return -1
```

```java [sol-Java]
class Solution {
    private static final int[][] dirs = {{-1, 0}, {0, 1}, {1, 0}, {0, -1}}; // 上右下左

    public int minStepsToTarget(int[][] grid, int[] target) {
        int m = grid.length;
        int n = grid[0].length;
        boolean[][] vis = new boolean[m][n];
        ArrayList<int[]> q = new ArrayList<>();

        for (int i = 0; i < m; i++) {
            for (int j = 0; j < n; j++) {
                int mask = grid[i][j];
                if (i == 0 && (mask & 1) > 0 ||
                        j == n - 1 && (mask & 2) > 0 ||
                        i == m - 1 && (mask & 4) > 0 ||
                        j == 0 && (mask & 8) > 0) {
                    q.add(new int[]{i, j}); // 可以从 (i,j) 进入网格图
                    vis[i][j] = true;
                }
            }
        }

        for (int step = 1; !q.isEmpty(); step++) {
            ArrayList<int[]> tmp = q;
            q = new ArrayList<>();
            for (int[] p : tmp) {
                int x = p[0];
                int y = p[1];
                if (x == target[0] && y == target[1]) {
                    return step;
                }
                int mask = grid[x][y];
                for (int i = 0; i < 4; i++) {
                    int nx = x + dirs[i][0];
                    int ny = y + dirs[i][1];
                    if ((mask >> i & 1) > 0 && 0 <= nx && nx < m && 0 <= ny && ny < n && !vis[nx][ny]) {
                        vis[nx][ny] = true;
                        q.add(new int[]{nx, ny});
                    }
                }
            }
        }

        return -1;
    }
}
```

```cpp [sol-C++]
class Solution {
    static constexpr int dirs[4][2] = {{-1, 0}, {0, 1}, {1, 0}, {0, -1}}; // 上右下左

public:
    int minStepsToTarget(vector<vector<int>>& grid, vector<int>& target) {
        int m = grid.size(), n = grid[0].size();
        vector vis(m, vector<int8_t>(n));
        vector<pair<int, int>> q;

        for (int i = 0; i < m; i++) {
            for (int j = 0; j < n; j++) {
                int mask = grid[i][j];
                if (i == 0 && (mask & 1) ||
                        j == n - 1 && (mask & 2) ||
                        i == m - 1 && (mask & 4) ||
                        j == 0 && (mask & 8)) {
                    q.emplace_back(i, j); // 可以从 (i,j) 进入网格图
                    vis[i][j] = true;
                }
            }
        }

        int tx = target[0], ty = target[1];
        for (int step = 1; !q.empty(); step++) {
            auto tmp = move(q);
            for (auto& [x, y] : tmp) {
                if (x == tx && y == ty) {
                    return step;
                }
                int mask = grid[x][y];
                for (int i = 0; i < 4; i++) {
                    int nx = x + dirs[i][0], ny = y + dirs[i][1];
                    if ((mask >> i & 1) && 0 <= nx && nx < m && 0 <= ny && ny < n && !vis[nx][ny]) {
                        vis[nx][ny] = true;
                        q.emplace_back(nx, ny);
                    }
                }
            }
        }

        return -1;
    }
};
```

```go [sol-Go]
var dirs = []struct{ x, y int }{{-1, 0}, {0, 1}, {1, 0}, {0, -1}} // 上右下左

func minStepsToTarget(grid [][]int, target []int) int {
	m, n := len(grid), len(grid[0])
	vis := make([][]bool, m)
	for i := range vis {
		vis[i] = make([]bool, n)
	}

	type pair struct{ x, y int }
	q := []pair{}
	for i, row := range grid {
		for j, mask := range row {
			if i == 0 && mask&1 > 0 ||
				j == n-1 && mask&2 > 0 ||
				i == m-1 && mask&4 > 0 ||
				j == 0 && mask&8 > 0 {
				q = append(q, pair{i, j}) // 可以从 (i,j) 进入网格图
				vis[i][j] = true
			}
		}
	}

	tar := pair{target[0], target[1]}
	for step := 1; len(q) > 0; step++ {
		tmp := q
		q = nil
		for _, p := range tmp {
			if p == tar {
				return step
			}
			mask := grid[p.x][p.y]
			for i, d := range dirs {
				x, y := p.x+d.x, p.y+d.y
				if mask>>i&1 > 0 && 0 <= x && x < m && 0 <= y && y < n && !vis[x][y] {
					vis[x][y] = true
					q = append(q, pair{x, y})
				}
			}
		}
	}

	return -1
}
```

#### 复杂度分析

- 时间复杂度：$\mathcal{O}(mn)$，其中 $m$ 和 $n$ 分别是 $\textit{grid}$ 的行数和列数。
- 空间复杂度：$\mathcal{O}(mn)$。

## 专题训练

见下面网格图题单的「**二、网格图 BFS**」。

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
