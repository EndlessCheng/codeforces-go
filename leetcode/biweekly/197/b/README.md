按题意模拟即可。

周日下午两点 [B站@灵茶山艾府](https://space.bilibili.com/206214) 直播讲题，欢迎关注~

```py [sol-Python3]
class Solution:
    def decryptMessage(self, s: str) -> str:
        ord_a = ord('a')
        arr = s.split()
        for i, token in enumerate(arr):
            j = token.index('#')
            shift = int(token[j + 1:])
            t = list(token[:j])
            for k, ch in enumerate(t):
                t[k] = ascii_lowercase[(ord(ch) - ord_a - shift) % 26]
            arr[i] = ''.join(t)
        return ' '.join(arr)
```

```java [sol-Java]
class Solution {
    public String decryptMessage(String s) {
        String[] arr = s.split(" ", -1);
        for (int i = 0; i < arr.length; i++) {
            String token = arr[i];
            int j = token.indexOf('#');
            int shift = Integer.parseInt(token.substring(j + 1));
            shift = 26 - shift % 26; // 改成向后移动，方便计算
            char[] t = token.substring(0, j).toCharArray();
            for (int k = 0; k < t.length; k++) {
                t[k] = (char) ('a' + (t[k] - 'a' + shift) % 26);
            }
            arr[i] = new String(t);
        }
        return String.join(" ", arr);
    }
}
```

```cpp [sol-C++]
class Solution {
public:
    string decryptMessage(string s) {
        string ans;
        for (const auto& part : s | views::split(' ')) {
            string token(part.begin(), part.end());
            int j = token.find('#');
            int shift = stoi(token.substr(j + 1));
            shift = 26 - shift % 26; // 改成向后移动，方便计算
            token.resize(j);
            for (char& ch : token) {
                ch = 'a' + (ch - 'a' + shift) % 26;
            }

            if (!ans.empty()) {
                ans += ' ';
            }
            ans += token;
        }
        return ans;
    }
};
```

```go [sol-Go]
func decryptMessage(s string) string {
	arr := strings.Split(s, " ")
	for i, token := range arr {
		j := strings.IndexByte(token, '#')
		x, _ := strconv.Atoi(token[j+1:])
		shift := byte(26 - x%26) // 改成向后移动，方便计算
		t := []byte(token[:j])
		for k, ch := range t {
			t[k] = 'a' + (ch-'a'+shift)%26
		}
		arr[i] = string(t)
	}
	return strings.Join(arr, " ")
}
```

#### 复杂度分析

- 时间复杂度：$\mathcal{O}(n)$，其中 $n$ 是 $s$ 的长度。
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
