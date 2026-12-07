package copypasta

import (
	"index/suffixarray"
	"math/rand"
	"reflect"
	"slices"
	"sort"
	"strings"
	"time"
	"unsafe"
)

/*
库函数应用题
https://codeforces.com/problemset/problem/600/A 1600
https://atcoder.jp/contests/abc381/tasks/abc381_c split

字符串问题的特殊性：
不同子串之间会共享一些局部信息，巧妙地利用这些局部信息可以设计出更加高效的算法。

LCP 性质及其证明
https://leetcode.cn/problems/longest-common-prefix-of-k-strings-after-removal/solutions/3613732/pai-xu-lcp-xing-zhi-jian-ji-xie-fa-pytho-6p8e/

Fine-Wilf 定理
https://en.wikipedia.org/wiki/Fine_and_Wilf%27s_theorem
字符串无穷幂比较的简单应用
https://www.luogu.com.cn/article/vky4blgo
https://leetcode.cn/problems/repeated-string-match-ii/solutions/4054618/bao-li-pythonjavacgo-by-endlesscheng-efnn/ 方法二

todo NOI 一轮复习 II：字符串 https://www.luogu.com.cn/blog/ix-35/noi-yi-lun-fu-xi-ii-zi-fu-chuan
金策 字符串算法选讲 https://www.bilibili.com/video/BV11K4y1p7a5 https://www.bilibili.com/video/BV19541177KU
    PDF 见 https://github.com/EndlessCheng/cp-pdf

TIPS: 若处理原串比较困难，不妨考虑下反转后的串 https://codeforces.com/contest/873/problem/F

本质不同回文串
https://codeforces.com/problemset/problem/1823/D https://codeforces.com/blog/entry/115465

斐波那契字符串：s(1) = "a", s(2) = "b", s(n) = s(n-1) + s(n-2), n>=3

https://en.wikipedia.org/wiki/Bitap_algorithm shift-or / shift-and / Baeza-Yates–Gonnet algorithm

给你两个字符串 s 和 t，问 s 有多少个子串和 t 是相似的
相似：如果至多交换一次字符串 S 中的两个相邻字母，使得 S = T，那么 S 和 T 就是相似的。

// Optimal trade-offs for pattern matching with k mismatches
// https://arxiv.org/abs/1704.01311

*/

func _() {
	// 注：如果 s 是常量的话，由于其在编译期分配到只读段，对应的地址是无法写入的
	unsafeToBytes := func(s string) []byte { return *(*[]byte)(unsafe.Pointer(&s)) }
	unsafeToString := func(b []byte) string { return *(*string)(unsafe.Pointer(&b)) }

	// 返回 t 在 s 中的所有位置（允许重叠）
	indexAll := func(s, t []byte) []int {
		pos := suffixarray.New(s).Lookup(t, -1)
		slices.Sort(pos)
		return pos
	}

	// 字符串哈希 rolling hash, Rabin–Karp algorithm
	//
	// mod 和 base 一定不能是固定的，哪怕用了双模数也不行！
	// 见 Anti-hash Test Generator https://heltion.github.io/anti-hash/ https://codeforces.com/blog/entry/129538
	// - 记得点一下 reverse 按钮
	// - 回文串题目勾选 ensure that two strings are the reverse of each other
	// - https://github.com/LeetCode-Feedback/LeetCode-Feedback/issues/24862
	// 可以用随机 base 避免被 hack
	//
	// https://en.wikipedia.org/wiki/Hash_function
	// https://en.wikipedia.org/wiki/Rolling_hash
	// https://en.wikipedia.org/wiki/Rabin%E2%80%93Karp_algorithm
	// https://oi-wiki.org/string/hash/
	// 如何卡自然溢出（随机 base 也可以卡）https://prutekoi.github.io/post/qia-zi-ran-yi-chu-ha-xi/
	// https://blog.csdn.net/weixin_45750972/article/details/107457997
	// On the mathematics behind rolling hashes and anti-hash tests https://codeforces.com/blog/entry/60442
	// Hacking a weak hash https://codeforces.com/blog/entry/113484
	// Rolling hash and 8 interesting problems https://codeforces.com/blog/entry/60445
	// 选一个合适的质数 https://planetmath.org/goodhashtableprimes
	// 999727999, 1070777777, 1000000007
	// 生日问题 https://en.wikipedia.org/wiki/Birthday_problem
	// 线性同余方法（LCG）https://en.wikipedia.org/wiki/Linear_congruential_generator
	// https://rng-58.blogspot.com/2017/02/hashing-and-probability-of-collision.html
	// 【推荐】滚动哈希和卡哈希的数学原理 https://notes.sshwy.name/Math/Rolling-Hash-and-Hack
	// 浅谈字符串 hash 的应用 https://www.luogu.com.cn/blog/Flying2018/qian-tan-zi-fu-chuan-hash
	// 从 Hash Killer I、II、III 论字符串哈希 https://www.cnblogs.com/HansBug/p/4288118.html
	// anti-hash: 最好不要自然溢出 https://codeforces.com/blog/entry/4898
	// hash killer https://loj.ac/p/6758
	// Kapun's algorithm https://codeforces.com/blog/entry/99973
	// 比较：给每个元素分配一个随机哈希系数 + 滑动窗口 https://codeforces.com/problemset/problem/1418/G
	//
	// Python/Java/C++ 实现见 https://leetcode.cn/problems/construct-string-with-minimum-cost/solution/hou-zhui-shu-zu-by-endlesscheng-32h9/
	//
	// 模板题 https://www.luogu.com.cn/problem/P3370
	// 测试哈希碰撞 https://codeforces.com/problemset/problem/514/C
	//            https://codeforces.com/problemset/problem/1200/E
	//            https://leetcode.cn/problems/count-prefix-and-suffix-pairs-ii/
	// 拼接字符串 https://codeforces.com/problemset/problem/1800/D
	// LC3213 最小代价构造字符串 https://leetcode.cn/problems/construct-string-with-minimum-cost/
	// LC187 找出所有重复出现的长为 10 的子串 https://leetcode.cn/problems/repeated-dna-sequences/
	// LC1044 最长重复子串（二分哈希）https://leetcode.cn/problems/longest-duplicate-substring/
	// LC1554 只有一个不同字符的字符串 https://leetcode.cn/problems/strings-differ-by-one-character/
	// https://codeforces.com/problemset?tags=hashing,strings
	// https://cp-algorithms.com/string/string-hashing.html#toc-tgt-7
	// https://codeforces.com/problemset/problem/196/D 2800
	// 倒序哈希 https://leetcode.cn/problems/find-substring-with-given-hash-value/solution/dao-xu-hua-dong-chuang-kou-o1-kong-jian-xpgkp/
	// todo https://ac.nowcoder.com/acm/contest/64384/D
	// 与线段树结合，可以做到单点修改 s[i]
	// - 合并：hash(s+t) = hash(s) * base^|t| + hash(t)
	// 与线段树结合，可以做到区间更新
	// - [l,r] 区间加一：根据 hash(s) = s[0] * base^(n-1) + s[1] * base^(n-2) + ... + s[n-2] * base + s[n-1]
	//                 从右往左看，区间增加了 base^(n-1-r) + ... + base^(n-1-l)
	//                 见 segment_tree.go 中的「区间加等比数列」
	// - 区间替换成某个数：https://codeforces.com/problemset/problem/580/E 2500
	// todo 带修回文串 https://atcoder.jp/contests/abc331/tasks/abc331_f
	//      带修回文串 https://ac.nowcoder.com/acm/contest/90074/E
	// todo https://www.luogu.com.cn/problem/P2757
	stringHashSingleMod := func(s string) {
		// 如果 OJ 的 Go 版本低于 1.20，加上这句话
		rand.Seed(time.Now().UnixNano())

		// 下面实现的是单模哈希
		// 双模哈希见后面

		// mod 和 base 随机其中一个就行，无需两个都随机
		const mod = 1_070_777_777
		base := 9e8 - rand.Intn(1e8)

		// 多项式字符串哈希（方便计算子串哈希值）
		// 哈希函数 hash(s) = s[0] * base^(n-1) + s[1] * base^(n-2) + ... + s[n-2] * base + s[n-1]   其中 n 为 s 的长度
		powBase := make([]int, len(s)+1) // powBase[i] = base^i，用它当作哈希系数是为了方便求任意子串哈希，求拼接字符串的哈希等
		preHash := make([]int, len(s)+1) // preHash[i] = hash(s[:i]) 前缀哈希
		powBase[0] = 1
		for i, b := range s {
			powBase[i+1] = powBase[i] * base % mod
			preHash[i+1] = (preHash[i]*base + int(b)) % mod // 秦九韶算法计算多项式哈希
		}

		// 计算子串 s[l:r] 的哈希值，注意这是左闭右开区间 [l,r)    0<=l<=r<=len(s)
		// 空串的哈希值为 0
		// 计算方法类似前缀和
		subHash := func(l, r int) int {
			return ((preHash[r]-preHash[l]*powBase[r-l])%mod + mod) % mod
		}

		// 计算（准备与 s 匹配的）其他字符串的哈希值
		calcHash := func(t string) (h int) {
			for _, b := range t {
				h = (h*base + int(b)) % mod
			}
			return
		}

		// 比较 s[l1:r1] 和 s[l2:r2] 的字典序大小，注意这是左闭右开区间 [l,r)
		compare := func(l1, r1, l2, r2 int) int {
			len1, len2 := r1-l1, r2-l2
			sz := min(len1, len2)
			// 二分长度求 LCP
			lcp := sort.Search(sz, func(m int) bool {
				m++
				return subHash(l1, l1+m) != subHash(l2, l2+m)
			})
			if lcp == sz {
				// 一个是另一个的前缀，或者完全相等
				return len1 - len2
			}
			// 比较 LCP 的下一个字母
			return int(s[l1+lcp]) - int(s[l2+lcp])
		}

		// 计算 s[l1:r1] + s[l2:r2] 的哈希值，注意这是左闭右开区间 [l,r)
		concatHash := func(l1, r1, l2, r2 int) int {
			h1 := preHash[r1] - preHash[l1]*powBase[r1-l1]
			h2 := preHash[r2] - preHash[l2]*powBase[r2-l2]
			return ((h1%mod*powBase[r2-l2]+h2)%mod + mod) % mod
		}

		_ = []any{subHash, calcHash, compare, concatHash}
	}

	// 双模哈希 1133ms https://leetcode.cn/problems/construct-string-with-minimum-cost/submissions/545112087/
	// 单模哈希  468ms https://leetcode.cn/problems/construct-string-with-minimum-cost/submissions/545112323/
	// 时间多一到两倍是正常的（注意内存占用变大了，缓存也会影响性能）
	stringHashDoubleMod := func(s string) {
		const mod1 = 1_070_777_777
		const mod2 = 1_000_000_007
		base1 := 9e8 - rand.Intn(1e8)
		base2 := 9e8 - rand.Intn(1e8)

		type hPair struct{ h1, h2 int }
		powBase := make([]hPair, len(s)+1)
		preHash := make([]hPair, len(s)+1)
		powBase[0] = hPair{1, 1}
		for i, b := range s {
			powBase[i+1] = hPair{powBase[i].h1 * base1 % mod1, powBase[i].h2 * base2 % mod2}
			preHash[i+1] = hPair{(preHash[i].h1*base1 + int(b)) % mod1, (preHash[i].h2*base2 + int(b)) % mod2}
		}

		// 计算子串 s[l:r] 的哈希值
		// 空串的哈希值为 0
		subHash := func(l, r int) hPair {
			h1 := ((preHash[r].h1-preHash[l].h1*powBase[r-l].h1)%mod1 + mod1) % mod1
			h2 := ((preHash[r].h2-preHash[l].h2*powBase[r-l].h2)%mod2 + mod2) % mod2
			return hPair{h1, h2}
		}

		// 计算（准备与 s 匹配的）其他字符串的哈希值
		calcHash := func(t string) (p hPair) {
			for _, b := range t {
				p.h1 = (p.h1*base1 + int(b)) % mod1
				p.h2 = (p.h2*base2 + int(b)) % mod2
			}
			return
		}

		// 计算 s[l1:r1] + s[l2:r2] 的哈希值
		concatHash := func(l1, r1, l2, r2 int) hPair {
			h1 := (((preHash[r1].h1-preHash[l1].h1*powBase[r1-l1].h1)%mod1*powBase[r2-l2].h1+preHash[r2].h1-preHash[l2].h1*powBase[r2-l2].h1)%mod1 + mod1) % mod1
			h2 := (((preHash[r1].h2-preHash[l1].h2*powBase[r1-l1].h2)%mod2*powBase[r2-l2].h2+preHash[r2].h2-preHash[l2].h2*powBase[r2-l2].h2)%mod2 + mod2) % mod2
			return hPair{h1, h2}
		}

		_ = []any{subHash, calcHash, concatHash}
	}

	// todo 二维字符串哈希
	// https://www.luogu.com.cn/problem/solution/UVA11019
	// UVa 11019 https://onlinejudge.org/index.php?option=com_onlinejudge&Itemid=8&category=22&page=show_problem&problem=1960

	//

	// KMP (Knuth–Morris–Pratt algorithm)
	// pi[i] 为 s[:i+1] 的真前缀和真后缀的最长的匹配长度    pi[0] = 0
	// 特别地，pi[n-1] 为 s 的真前缀和真后缀的最长的匹配长度
	//
	// KMP 是个不完全的 DFA，而 AC 自动机是一个完全的 DFA
	// 如果 KMP 也像 AC 自动机那样构建的话，虽然可以消除掉下面代码中的内层循环，但空间需要 * |Σ|
	//
	// 我在知乎上对 KMP 的讲解 https://www.zhihu.com/question/21923021/answer/37475572
	// https://en.wikipedia.org/wiki/Knuth%E2%80%93Morris%E2%80%93Pratt_algorithm
	// https://oi-wiki.org/string/kmp/ todo 统计每个前缀的出现次数
	// https://cp-algorithms.com/string/prefix-function.html
	// https://algs4.cs.princeton.edu/code/edu/princeton/cs/algs4/KMP.java.html
	//
	// todo 题单 https://www.luogu.com.cn/training/53971
	// 模板题 https://loj.ac/p/103 https://www.luogu.com.cn/problem/P3375
	//       LC28 https://leetcode.cn/problems/find-the-index-of-the-first-occurrence-in-a-string/
	//       LC1392 https://leetcode.cn/problems/longest-happy-prefix/
	//       LC3036 https://leetcode.cn/problems/number-of-subarrays-that-match-a-pattern-ii/ 
	//       LC3037 https://leetcode.cn/problems/find-pattern-in-infinite-stream-ii/
	// LC686 https://leetcode.cn/problems/repeated-string-match/
	// - a 复制 k 或 k+1 份，k=(len(b)-1)/len(a)+1
	// LC214 https://leetcode.cn/problems/shortest-palindrome/ 最长回文前缀
	// LC1316 https://leetcode.cn/problems/distinct-echo-substrings/
	// https://codeforces.com/problemset/problem/1137/B 1600 构造
	// https://codeforces.com/problemset/problem/126/B 1700
	// https://codeforces.com/problemset/problem/471/D 1800
	// https://codeforces.com/problemset/problem/1269/B ~1800 做到 O(nlogn)
	// https://codeforces.com/problemset/problem/346/B 2000 与 LCS 结合
	// https://codeforces.com/problemset/problem/494/B 2000 与计数 DP 结合
	// https://codeforces.com/problemset/problem/1200/E 2000
	// https://codeforces.com/problemset/problem/615/C 2000 最大匹配个数
	// https://codeforces.com/problemset/problem/1163/D 2100 与 DP 结合
	// https://codeforces.com/problemset/problem/526/D 2200
	// https://codeforces.com/problemset/problem/954/I 2200
	// https://codeforces.com/problemset/problem/1003/F 2200
	// https://codeforces.com/problemset/problem/25/E 2200 构造 t+"#"+s
	// - 不加 # 的话会面临 "cabc"+"abca" 这样的例子，算出的 border 是 "cabca"
	// - LC2800 https://leetcode.cn/problems/shortest-string-that-contains-three-strings/
	// https://codeforces.com/problemset/problem/808/G 2300 与 DP 结合 
	// https://codeforces.com/problemset/problem/1017/E 2400 在循环同构字符串 s 中查找 t，等价于在 s+(s[:n-1]) 中查找 t 
	// - 特别地，如果要判断两个字符串是否循环同构，可以用最小表示法，做到 O(1) 额外空间
	// - LC2851 https://leetcode.cn/problems/string-transformation/
	// https://codeforces.com/problemset/problem/607/C 2500
	// LC1397 https://leetcode.cn/problems/find-all-good-strings/ 与数位 DP 结合
	// http://acm.hdu.edu.cn/showproblem.php?pid=2087
	// - https://oj.socoding.cn/p/1446
	// - https://github.com/tdzl2003/leetcode_live/blob/master/socoding/1446.md

	// https://www.lanqiao.cn/problems/5132/learning/?contest_id=144
	// todo https://www.luogu.com.cn/problem/P4391
	//  https://www.luogu.com.cn/problem/UVA10298
	//  https://www.luogu.com.cn/problem/P3435
	//  https://www.luogu.com.cn/problem/UVA11022
	//  https://www.luogu.com.cn/problem/P4824
	//  https://www.luogu.com.cn/problem/P7114
	//  https://www.luogu.com.cn/problem/P3426
	//  https://www.luogu.com.cn/problem/P3193
	//  https://www.luogu.com.cn/problem/P4503
	//  https://www.luogu.com.cn/problem/P3538
	//  https://www.luogu.com.cn/problem/P4036

	// 计算前缀函数
	// pi[i] 为 s[:i+1] 的真前缀和真后缀的最长匹配长度    pi[0] = 0
	// 定义 s[:i+1] 的最大真 border 为 s[:pi[i]]    完整定义见 https://www.luogu.com.cn/problem/P5829
	// 注：「真」表示不等于整个字符串
	kmpCalcPi := func(s string) []int {
		pi := make([]int, len(s))
		match := 0
		for i := 1; i < len(pi); i++ {
			v := s[i]
			for match > 0 && s[match] != v {
				match = pi[match-1]
			}
			if s[match] == v {
				match++
			}
			pi[i] = match
		}
		return pi
	}

	// 在文本串 text 中查找模式串 pattern，返回所有成功匹配的位置（pattern[0] 在 text 中的下标）
	kmpSearch := func(text, pattern string) (pos []int) {
		pi := kmpCalcPi(pattern)
		match := 0
		for i := range text {
			v := text[i]
			for match > 0 && pattern[match] != v {
				match = pi[match-1]
			}
			if pattern[match] == v {
				match++
			}
			if match == len(pi) {
				pos = append(pos, i-len(pi)+1)
				match = pi[match-1] // 如果不允许重叠，将 cnt 置为 0
			}
		}
		return
	}

	// EXTRA: 最小循环节
	// 返回循环节以及循环次数
	// 如果没有循环节，那么返回原串和 1
	// https://codeforces.com/problemset/problem/182/D 1400
	// https://codeforces.com/problemset/problem/1690/F 1700
	// https://codeforces.com/problemset/problem/526/D 2200
	// https://codeforces.com/problemset/problem/825/F 2400
	// http://poj.org/problem?id=2406 https://www.luogu.com.cn/problem/UVA455
	// LC459 https://leetcode.cn/problems/repeated-substring-pattern/
	calcMinPeriod := func(s string) (string, int) {
		n := len(s)
		pi := kmpCalcPi(s)
		if m := pi[n-1]; m > 0 && n%(n-m) == 0 {
			return s[:n-m], n / (n - m)
		}
		return s, 1 // 无小于 n 的循环节
	}

	// fail 树 / 失配树 / border 树
	// i+1 的父节点为 pi[i]    注：i 从 0 开始
	// 性质：
	// 1. s[:i] 的所有 border 长度：i 到根节点路径上的所有节点
	// 2.（1 的推论）前缀 s[:i] 有长为 x 的真 border：等价于 x 是 i 的祖先节点
	// 3. s[:i] 和 s[:j] 的最长公共 border：s[:LCA(i,j)]   
	// - 求真 border 的情况见下面的注释
	// https://ac.nowcoder.com/study/live/738/3/1
	// https://www.luogu.com.cn/problem/P5829
	failTree := func(s string) {
		pi := kmpCalcPi(s)
		g := make([][]int, len(s)+1)
		for i, p := range pi {
			g[p] = append(g[p], i+1)
		}

		// 求 s[:i] 和 s[:j] 的最长公共真 border
		// fail 树上跑 LCA
		// 直接把 graph_tree.go 中的倍增 LCA 搬过来
		// 唯一需要修改的是 getLCA 中，当 w==v 时，改成返回 pa[v][0]，表示真 border
		// https://www.luogu.com.cn/record/136415394
	}

	//

	// Z-function（扩展 KMP，Z-array）      exkmp
	// z[i] = LCP(s, s[i:])   串与串后缀的最长公共前缀
	//
	// 核心思想：
	// z-Box：上次暴力匹配的左右边界
	// z-Box 的「影子」是等长的 s 的前缀，例如 s=abababzabababab 中 s[7:13] 的影子是 s[:6]，这两段是完全一样的
	// 所以 z-Box 中的后缀，和影子中的后缀是一样的
	// 如果 i 在 z-Box 中，那么 LCP(s, s[i:]) 可以提前计算出一部分（而不是暴力），
	// 这可以通过「影子」中的对应位置的 LCP(s, s[i-boxL:]) 得出，
	// 例如 s=abababzabababab，要计算 LCP(s, s[9:])，可以看影子中的对应位置 LCP(s, s[2:]) = 4，从而直接得到 LCP(s, s[9:]) 至少是 4
	//
	// 视频讲解 https://www.bilibili.com/video/BV1it421W7D8/
	// https://oi-wiki.org/string/z-func/
	// 可视化 https://personal.utdallas.edu/~besp/demo/John2010/z-algorithm.htm
	// - 用这个 abababzabababab
	// 如果 i 在 z-Box 中，那么根据 z[i-boxL] 和 z[boxL] 的信息可以推出，有 min(z[i-boxL], boxR-i+1) 的长度是已匹配的，无需暴力匹配
	// https://cp-algorithms.com/string/z-function.html
	// https://www.geeksforgeeks.org/z-algorithm-linear-time-pattern-searching-algorithm/
	//
	// 模板题
	// https://judge.yosupo.jp/problem/zalgorithm
	// https://codeforces.com/edu/course/2/lesson/3/3/practice/contest/272263/problem/A
	// https://www.luogu.com.cn/problem/P5410
	//
	// https://www.luogu.com.cn/problem/P2375
	// https://codeforces.com/problemset/problem/2010/C2 1700
	// https://codeforces.com/problemset/problem/535/D 1900
	// https://codeforces.com/problemset/problem/1968/G2 2200
	// https://codeforces.com/problemset/problem/2209/F 2200
	// https://codeforces.com/problemset/problem/1051/E 2600 DP 
	// 最小循环节（允许末尾截断）https://codeforces.com/edu/course/2/lesson/3/4/practice/contest/272262/problem/A
	// s 和 t 是否本质相同，shift 多少次 https://codeforces.com/edu/course/2/lesson/3/4/practice/contest/272262/problem/B
	//		即 strings.Index(s+s, t)
	// 每个前缀的出现次数 https://codeforces.com/edu/course/2/lesson/3/4/practice/contest/272262/problem/C
	//      例如 z[i]=3，那么把长为 1,2,3 的前缀的出现次数都 +1
	//		用差分数组实现，代码 https://codeforces.com/edu/course/2/lesson/3/4/practice/contest/272262/submission/89189534
	//		注：字符串倒过来就是每个后缀的出现次数
	// 既是前缀又是后缀的子串个数 https://codeforces.com/problemset/problem/432/D
	//		方法一
	//      求出 z 数组，以及 z 数组排序后的数组 sortedZ。
	//      设长为 L 的同时是 s 前缀和后缀的字符串为 t，那么 t 需要满足 z[n-L] == L。
	//      如果 t 出现在 s 的中间某一段，那么 t 对应的 z[i] 一定 >= L。（后缀的前缀是子串。）
	//      所以，在 sortedZ 中二分找第一个 >= L 的数的下标 j，那么 t 的出现次数就是 n-j。
	//      时间复杂度 O(nlogn)。
	//      https://codeforces.com/contest/432/submission/247583742
	//
	//      方法二
	//      统计 z[i] 的出现次数，记到 cnt 数组中。
	//      原地计算 cnt 数组的后缀和，那么 cnt[L] 就是在方法一中，原本要通过排序+二分才能算出的个数了。
	//      时间复杂度 O(n)。
	//      https://codeforces.com/contest/432/submission/247584529
	//
	//		其他解法有 KMP+DP 或 SA，见 https://www.luogu.com.cn/problem/solution/CF432D
	// 最长回文前缀 https://codeforces.com/edu/course/2/lesson/3/4/practice/contest/272262/problem/D
	//		构造 s+reverse(s)
	// 判断是否存在 i 使得 s[i:]+reverse(s[:i]) == t https://codeforces.com/edu/course/2/lesson/3/4/practice/contest/272262/problem/E
	//		构造 t+s
	// 最短的包含 s 和 t 的字符串 https://codeforces.com/edu/course/2/lesson/3/4/practice/contest/272262/problem/F
	// 		构造 s+t 和 t+s
	// 判断一个字符串 t 是否为 prefix+reverse(s)+suffix，其中 prefix+suffix=s https://atcoder.jp/contests/abc284/tasks/abc284_f
	//      构造 t+reverse(t) 和 reverse(t)+t
	calcZ := func(s string) []int {
		n := len(s)
		z := make([]int, n)
		z[0] = n
		boxL, boxR := 0, 0 // z-box 左右边界（闭区间）
		for i := 1; i < n; i++ {
			if i <= boxR {
				z[i] = min(z[i-boxL], boxR-i+1)
			}
			for i+z[i] < n && s[z[i]] == s[i+z[i]] {
				boxL, boxR = i, i+z[i]
				z[i]++
			}
		}
		return z
	}
	// 在 text 中查找 pattern 的所有（首字母）位置
	// 技巧：把 pattern 拼在 text 前面（中间插入一个不在输入中的字符），得到字符串 s，
	//      只要 LCP(s, s[i:]) == len(pattern)，就说明 i 是一个匹配的位置
	// 可以用这题测试 LC3008 https://leetcode.cn/problems/find-beautiful-indices-in-the-given-array-ii/ 2016
	zSearch := func(text, pattern string) (pos []int) {
		z := calcZ(pattern + "#" + text)
		for i, l := range z[len(pattern)+1:] {
			if l == len(pattern) {
				pos = append(pos, i)
			}
		}
		return
	}
	// zSearch 中的技巧还可以用来比较 text 的任意后缀 text[i:] 与 pattern 的大小（字典序）
	// res[i] = strings.Compare(text[i:], pattern)
	// https://codeforces.com/contest/1051/problem/E 2600
	zCompare := func(text, pattern string) []int {
		z := calcZ(pattern + "#" + text)

		// 返回 strings.Compare(text[i:], pattern)
		compare := func(i int) int {
			lcp := z[len(pattern)+1+i]
			if lcp == len(pattern) {
				if i+lcp == len(text) { // text[i:] = pattern
					return 0
				}
				return 1 // text[i:] 比 pattern 长
			}
			// 比较 LCP 的下一个字母
			if text[i+lcp] < pattern[lcp] {
				return -1
			}
			return 1
		}

		res := make([]int, len(text))
		for i := range res {
			res[i] = compare(i)
		}
		return res
	}

	// Main–Lorentz 算法
	// https://oi-wiki.org/string/main-lorentz/
	mainLorentz := func() {
		// todo
	}
	_ = mainLorentz

	// 最小表示法 - 求串的循环同构串中字典序最小的串
	// 找到位置 i，从这个位置输出即得到字典序最小的串
	// https://oi-wiki.org/string/minimal-string/
	// 其他方法 https://codeforces.com/blog/entry/90035
	// 时间复杂度：O(n)
	// 看代码，如果 s[i+k] < s[j+k]，那么我们排除
	//
	// 模板题 https://www.luogu.com.cn/problem/P13270 https://www.luogu.com.cn/problem/P1368 http://poj.org/problem?id=1509 https://codeforces.com/gym/103585/problem/K
	// https://codeforces.com/problemset/problem/496/B 非暴力做法
	// 应用：判断两个字符串是否循环同构
	// - 都转成最小表示，看是否一样
	// https://codeforces.com/problemset/problem/1017/E 2400
	// LC1163 https://leetcode.cn/problems/last-substring-in-lexicographical-order/ 非循环的情况
	smallestRepresentation := func(s string) string {
		n := len(s)
		s += s
		// 如果要返回一个和原串不同的字符串，初始化 i=1, j=2
		i := 0
		for j := 1; j < n; {
			// 暴力比较：是 i 开头的字典序小，还是 j 开头的字典序小？
			// 相同就继续往后比，至多循环 n 次（如果循环 n 次，说明所有字母都相同，不用再比了）
			k := 0
			for k < n && s[i+k] == s[j+k] {
				k++
			}
			if k >= n {
				break
			}

			if s[i+k] < s[j+k] { // 改成 > 则返回字典序最大的
				// 比如从 i 开始是 "aaab"，从 j 开始是 "aaac"
				// 从 i 开始比从 j 开始更小，排除 j
				// 此外：
				// 从 i+1 开始比从 j+1 开始更小，所以从 j+1 开始不可能是答案，排除
				// 从 i+2 开始比从 j+2 开始更小，所以从 j+2 开始不可能是答案，排除
				// ……
				// 从 i+k 开始比从 j+k 开始更小，所以从 j+k 开始不可能是答案，排除
				// 所以下一个「可能是答案」的开始位置是 j+k+1
				j += k + 1
			} else {
				// 从 j 开始比从 i 开始更小，更新 i=j
				// 此外：
				// 从 j+1 开始比从 i+1 开始更小，所以从 i+1 开始不可能是答案，排除
				// 从 j+2 开始比从 i+2 开始更小，所以从 i+2 开始不可能是答案，排除
				// ……
				// 从 j+k 开始比从 i+k 开始更小，所以从 i+k 开始不可能是答案，排除
				// 所以把 j 跳到 i+k+1，不过这可能比 j+1 小，所以与 j+1 取 max
				// 综上所述，下一个「可能是答案」的开始位置是 max(j+1,i+k+1)
				i, j = j, max(j, i+k)+1
			}
			// 每次要么排除 k+1 个与 i 相关的位置（这样的位置至多 n 个），要么排除 k+1 个与 j 相关的位置（这样的位置至多 n 个）
			// 所以上面关于 k 的循环，∑k <= 2n，所以二重循环的总循环次数是 O(n) 的
		}
		return s[i : i+n]
	}

	// 判断子序列 / 最长匹配长度
	// 返回 t 最长前缀的长度，满足该前缀是 s 的子序列
	// 见 https://leetcode.cn/circle/discuss/0viNMK/ 中的【判断子序列】
	// https://leetcode.cn/problems/is-subsequence/
	// https://leetcode.cn/problems/subsequence-with-the-minimum-score/
	// - https://leetcode.cn/problems/find-the-lexicographically-smallest-valid-sequence/
	// https://codeforces.com/problemset/problem/1989/B 1200
	// https://codeforces.com/problemset/problem/1194/C 1300
	// https://codeforces.com/problemset/problem/778/A 1700
	// https://codeforces.com/problemset/problem/223/B 1900 记录 s 的每个字母匹配到 t 中的第几个
	isSubseq := func(s, t string) int {
		if t == "" {
			return 0
		}
		cnt := 0
		for _, b := range s {
			if t[cnt] != byte(b) {
				continue
			}
			cnt++
			if cnt == len(t) {
				break
			}
		}
		return cnt
	}

	// 子序列自动机
	// 讲解 https://leetcode.cn/problems/is-subsequence/solutions/2813031/jian-ji-xie-fa-pythonjavaccgojsrust-by-e-mz22/
	// 如果值域很大，可以用哈希表/数组记录 pos 然后二分查找 https://www.luogu.com.cn/problem/P5826
	// LC392 https://leetcode.cn/problems/is-subsequence/
	// LC2350 不在 s 中的最短子序列 https://leetcode.cn/problems/shortest-impossible-sequence-of-rolls/
	// - https://codeforces.com/problemset/problem/1845/C 1400
	// - https://codeforces.com/problemset/problem/2104/E 1700
	// https://codeforces.com/problemset/problem/91/A 1500
	// - https://www.luogu.com.cn/problem/P9572?contestId=124047
	// - 【子串】 LC686 https://leetcode.cn/problems/repeated-string-match/
	// https://codeforces.com/problemset/problem/1789/F 2700
	// - 相关 LC2350 https://leetcode.cn/problems/shortest-impossible-sequence-of-rolls/
	// https://atcoder.jp/contests/abc138/tasks/abc138_e
	subsequenceAutomaton := func(s string) {
		const base = 'a'
		n := len(s)
		// nxt[i][j] 表示下标 >= i 的最近字符 j 的下标
		nxt := make([][26]int, n+1)
		for j := range nxt[n] {
			nxt[n][j] = n
		}
		for i := n - 1; i >= 0; i-- {
			nxt[i] = nxt[i+1]
			nxt[i][s[i]-base] = i
		}

		// 返回是 s 的子序列的最长的 t 的前缀的长度
		match := func(t string) int {
			i := -1
			for j, b := range t {
				i = nxt[i+1][b-base]
				if i == n { // 找不到 t[j]
					return j // i
				}
			}
			// 此时 s[i] 匹配 t[-1]
			return len(t) // i
		}
		_ = match
	}

	// 旧写法
	// nxt[i][j] 表示下标 > i 的最近字符 j 的下标
	subsequenceAutomaton = func(s string) {
		const base = 'a'
		// build nxt
		pos := [26]int{}
		for i := range pos {
			pos[i] = len(s)
		}
		nxt := make([][26]int, len(s))
		for i := len(s) - 1; i >= 0; i-- {
			nxt[i] = pos
			pos[s[i]-base] = i
		}

		// 返回是 s 的子序列的最长的 t 的前缀的长度
		match := func(t string) int {
			if t == "" || s == "" {
				return 0
			}
			i, j := 0, 0
			if t[0] == s[0] {
				j = 1 // t[0] 匹配 ok
			}
			for ; j < len(t); j++ {
				i = nxt[i][t[j]-base]
				if i == len(s) {
					break
				}
			}
			return j
		}
		_ = match
	}

	// 回文串：中心扩展法
	// 原理见 https://leetcode.cn/problems/palindromic-substrings/solutions/379987/hui-wen-zi-chuan-by-leetcode-solution/
	// LC647 https://leetcode.cn/problems/palindromic-substrings/
	// LC2472 https://leetcode.cn/problems/maximum-number-of-non-overlapping-palindrome-substrings/
	// https://codeforces.com/problemset/problem/557/E
	// https://ac.nowcoder.com/acm/contest/64272/D
	palindromeExpandAroundCenter := func(s string) {
		n := len(s)
		// i 为偶数表示奇回文串，从 [i/2,i/2] 开始向左右扩展
		// i 为奇数表示偶回文串，从 [(i-1)/2,(i+1)/2] 开始向左右扩展
		for i := range 2*n - 1 {
			l, r := i/2, (i+1)/2
			for l >= 0 && r < n && s[l] == s[r] {
				//
				l--
				r++
			}
		}
	}

	// 最长回文子串 Manacher（马拉车算法）
	// 视频讲解：https://www.bilibili.com/video/BV1UcyYY4EnQ/
	// https://blog.csdn.net/synapse7/article/details/18908413
	// https://www.bilibili.com/video/BV1AX4y1F79W
	// https://www.bilibili.com/video/BV1ft4y117a4
	// https://oi-wiki.org/string/manacher/
	// https://cp-algorithms.com/string/manacher.html
	// https://codeforces.com/blog/entry/12143
	// https://leetcode.cn/problems/longest-palindromic-substring/solution/zui-chang-hui-wen-zi-chuan-by-leetcode-solution/
	// https://www.zhihu.com/question/37289584
	// 可视化 http://manacher-viz.s3-website-us-east-1.amazonaws.com
	// 关于回文分拆的证明 https://codeforces.com/blog/entry/116109 1827C - Palindrome Partition
	//
	// https://oeis.org/A002620 全为 a 的字符串的奇回文子串个数 floor((n+1)^2/4)
	// https://oeis.org/A002620 全为 a 的字符串的偶回文子串个数 floor(n^2/4)
	// https://oeis.org/A000217 全为 a 的字符串的回文子串个数 n*(n+1)/2
	//
	// todo 题单 https://www.luogu.com.cn/training/53971
	// 模板题 https://judge.yosupo.jp/problem/enumerate_palindromes
	//       https://www.luogu.com.cn/problem/P3805
	//       LC5 https://leetcode.cn/problems/longest-palindromic-substring/
	// https://atcoder.jp/contests/abc398/tasks/abc398_f
	// https://codeforces.com/problemset/problem/1326/D2 1800 去掉子串后，剩余部分是回文串
	// https://codeforces.com/problemset/problem/7/D 2200
	// - https://codeforces.com/problemset/problem/835/D 1900
	// https://codeforces.com/problemset/problem/1080/E 2400
	// https://codeforces.com/problemset/problem/1827/C 2600
	// https://codeforces.com/problemset/problem/30/E 2800
	// https://codeforces.com/problemset/problem/159/D 同 17E    思考：改成选 k 个怎么做
	// https://codeforces.com/problemset/problem/17/E 2900 相交的回文子串对数
	// https://codeforces.com/problemset/problem/1081/H 3500
	// https://www.luogu.com.cn/blog/user25308/proof-cf1081h
	// https://www.luogu.com.cn/problem/P4555
	// LC1745 分割成三个非空回文子字符串 https://leetcode.cn/problems/palindrome-partitioning-iv/
	// LC2472 不重叠回文子字符串（长度至少为 k）的最大数目 https://leetcode.cn/problems/maximum-number-of-non-overlapping-palindrome-substrings/
	// - 只需要考虑长度为 k or k+1 的
	// https://www.luogu.com.cn/problem/P5018 对称二叉子树 O(n)
	// todo https://www.luogu.com.cn/problem/P1659
	//  https://www.luogu.com.cn/problem/P3501
	//  https://www.luogu.com.cn/problem/UVA11475
	//  https://www.luogu.com.cn/problem/P6216
	//  https://www.luogu.com.cn/problem/P5446
	manacher := func(s string) {
		// 将 s 改造为 t，这样就不需要分 len(s) 的奇偶来讨论了，因为新串 t 的每个回文子串都是奇回文串（都有回文中心）
		// s 和 t 的下标转换关系：
		// (si+1)*2 = ti
		// ti/2-1 = si
		// ti 为偶数（2,4,6,...）对应 s 中的奇回文串
		// ti 为奇数（3,5,7,...）对应 s 中的偶回文串
		t := append(make([]byte, 0, len(s)*2+3), '^')
		for _, c := range s {
			t = append(t, '#', byte(c))
		}
		t = append(t, '#', '$')

		// 定义一个奇回文串的回文半径=(长度+1)/2，即保留回文中心，去掉一侧后的剩余字符串的长度
		// halfLen[i] 表示在 t 上的以 t[i] 为回文中心的最长回文子串的回文半径
		// 具体地，闭区间 [i-halfLen[i]+1, i+halfLen[i]-1] 是 t 上的一个回文子串
		// 由于 t 中回文子串的首尾字母一定是 #，根据下标转换关系，
		// 可以得到其在 s 中对应的回文子串的区间为 [(i-halfLen[i])/2, (i+halfLen[i])/2-2]
		halfLen := make([]int, len(t)-2)
		halfLen[1] = 1

		// boxR 表示当前右边界下标最大的回文子串的右边界下标+1（初始化成任意 <= 0 的数都可以）
		// boxM 为该最大回文子串的中心位置
		// 二者的关系为 boxR = boxM + halfLen[boxM]
		boxM, boxR := 0, 0
		for i := 2; i < len(halfLen); i++ { // 循环的起止位置对应着原串的首尾字符
			hl := 1 // 注：如果题目比较的是抽象意义的值，单个值可能不满足要求，此时应初始化 hl = 0
			if i < boxR {
				// 记 i 关于 boxM 的对称位置 i'=boxM*2-i
				// 若以 i' 为中心的最长回文子串范围超出了以 boxM 为中心的回文串的范围
				// 则 halfLen[i] 应先初始化为已知的回文半径 boxR-i，然后再继续暴力匹配
				// 否则 halfLen[i] 与 halfLen[i'] 相等
				hl = min(boxR-i, halfLen[boxM*2-i])
			}

			// 暴力扩展
			// 算法的复杂度取决于这部分执行的次数
			// 由于扩展之后 boxR 必然会更新（右移），且扩展的的次数就是 boxR 右移的次数
			// 因此算法的复杂度 = O(len(t)) = O(len(s))
			for t[i-hl] == t[i+hl] {
				hl++
				boxM, boxR = i, i+hl
			}

			halfLen[i] = hl
		}

		// t 中回文子串的长度为 hl*2-1
		// 由于其中 # 的数量总是比字母的数量多 1
		// 因此其在 s 中对应的回文子串的长度为 hl-1
		// 这一结论可用在下面的各个代码中

		// 判断闭区间 [l,r] 是否为回文串  0<=l<=r<len(s)
		// https://codeforces.com/problemset/problem/1326/D2
		// https://codeforces.com/problemset/problem/7/D 
		// - https://codeforces.com/problemset/problem/835/D
		// LC3327 https://leetcode.cn/problems/check-if-dfs-strings-are-palindromes/
		isPalindrome := func(l, r int) bool {
			// 根据下标转换关系得到子串 s[l:r+1] 在 t 中对应的回文中心下标为 l+r+2
			// halfLen[l+r+2]-1 >= r-l+1
			return halfLen[l+r+2] > r-l+1
		}

		// isOdd=true:  返回以 s[i] 为回文中心的最长奇回文子串长度
		// isOdd=false: 返回以 s[i] 和 s[i+1] 为回文中心的最长偶回文子串长度（若不存在，则为 0）
		midLen := func(i int, isOdd bool) int {
			// 根据下标转换关系得到在 t 中对应的回文中心下标
			if isOdd {
				return halfLen[i*2+2] - 1
			}
			return halfLen[i*2+3] - 1
		}

		// 计算最长回文子串的长度，以及【所有】最长回文子串的首字母在 s 中的下标
		{
			maxLen, starts := 0, []int{}
			for i := 2; i < len(halfLen); i++ {
				if hl := halfLen[i]; hl-1 > maxLen {
					// 由于 t 中回文子串的首尾字母一定是 #，再根据下标转换关系，可以得到其在 s 中对应的回文子串的区间为：
					// [(i-hl)/2, (i+hl)/2-2]
					maxLen, starts = hl-1, []int{(i - hl) / 2}
				} else if hl-1 == maxLen {
					starts = append(starts, (i-hl)/2)
				}
			}
		}

		// 计算 s 中的回文子串的个数
		// 答案为 ∑(halfLen[i]/2)，除以 2 是因为每个 halfLen[i] 对应的回文子串集合中，有一半是左右两端点是 '#' 的回文子串，不能计入
		// LC647 https://leetcode.cn/problems/palindromic-substrings/
		{
			totPal := 0
			for _, hl := range halfLen {
				totPal += hl / 2
			}
		}

		// 计算两个数组，其中
		// startPL[i] 表示以 s[i] 为首字母的最长回文子串的长度
		// endPL[i]   表示以 s[i] 为尾字母的最长回文子串的长度
		// [国家集训队]最长双回文串 https://www.luogu.com.cn/problem/P4555
		// LC1960 两个回文子字符串长度的最大乘积 https://leetcode.cn/problems/maximum-product-of-the-length-of-two-palindromic-substrings/
		// LC214 https://leetcode.cn/problems/shortest-palindrome/
		{
			startLen := make([]int, len(s))
			endLen := make([]int, len(s))
			for i := 2; i < len(halfLen); i++ {
				hl := halfLen[i]
				left, right := (i-hl)/2, (i+hl)/2-2 // 见上面计算 maxPL 的注释
				startLen[left] = max(startLen[left], hl-1)
				endLen[right] = max(endLen[right], hl-1)
			}
			for i := 1; i < len(startLen); i++ {
				startLen[i] = max(startLen[i], startLen[i-1]-2) // startPL[i] 还可能是一个更长的回文串缩短后的结果，两者取最大值，同时也方便传递
			}
			for i := len(endLen) - 2; i >= 0; i-- {
				endLen[i] = max(endLen[i], endLen[i+1]-2) // 同上
			}
		}

		// 以 s[i] 为右端点的最短回文子串的左端点
		// 结合单调栈
		// 回文中心越来越大
		// https://codeforces.com/contest/1827/problem/C
		{
			
		}

		// 利用差分数组，可以预处理以 i 结尾的回文子串的个数，从而进一步算出 s 的所有前缀中的回文子串个数
		// https://codeforces.com/problemset/problem/159/D
		// https://codeforces.com/problemset/problem/17/E 正难则反，变成 CF159D
		{
			n := len(s)
			diff := make([]int, n+1)
			for i, hl := range halfLen {
				// 把 t 的下标映射到 s 的下标
				l, r := (i-hl)/2, (i+hl)/2-2
				if r < l { // 该回文中心没有回文串
					continue
				}
				mid := (l + r + 1) / 2 // 如果是偶回文串，mid 在正中间右边
				diff[mid]++
				diff[r+1]--
			}
			cntEnd := diff[:n]
			for i := 1; i < n; i++ {
				cntEnd[i] += cntEnd[i-1]
			}

			// EXTRA 1：再算一次前缀和，就是右端点 <= i 的回文子串个数（s 的所有前缀中的回文子串个数）
			for i := 1; i < n; i++ {
				cntEnd[i] += cntEnd[i-1]
			}

			// EXTRA 2：不相交回文子串对数
			sum := make([]int, n+1)
			for i, c := range cntEnd { // 基于 EXTRA 1
				sum[i+1] = sum[i] + c
			}
			palPairs := 0
			for i, hl := range halfLen {
				l, r := (i-hl)/2, (i+hl)/2-2
				if r < l { // 该回文中心没有回文串
					continue
				}
				palPairs += sum[(l+r)/2] - sum[max(l-1, 0)]
			}
		}

		// 利用差分数组，可以预处理以 i 开头的回文子串的个数，从而进一步算出 s 的所有后缀中的回文子串个数
		{
			n := len(s)
			diff := make([]int, n+1)
			for i, hl := range halfLen {
				// 把 t 的下标映射到 s 的下标
				l, r := (i-hl)/2, (i+hl)/2-2
				if r < l {
					continue
				}
				mid := (l + r) / 2 // 如果是偶回文串，mid 在正中间左边
				diff[l]++
				diff[mid+1]--
			}
			cntBegin := diff[:n]
			for i := 1; i < n; i++ {
				cntBegin[i] += cntBegin[i-1]
			}

			// EXTRA：再算一次后缀和，就是左端点 >= i 的回文子串个数（s 的所有后缀中的回文子串个数）
			for i := n - 2; i >= 0; i++ {
				cntBegin[i] += cntBegin[i+1]
			}
		}

		// todo 任意区间回文子串个数

		_ = []interface{}{isPalindrome, midLen}
	}

	// 只考虑奇回文串
	// LC1960 https://leetcode.cn/problems/maximum-product-of-the-length-of-two-palindromic-substrings/
	// https://codeforces.com/problemset/problem/30/E 2800
	manacherOdd := func(s string) {
		// 注意没有加首尾哨兵
		n := len(s)
		// halfLen[i] 表示以 s[i] 为回文中心的最长奇回文子串的回文半径
		// 即闭区间 [i-halfLen[i]+1, i+halfLen[i]-1] 是一个奇回文子串，长为 halfLen[i]*2-1
		halfLen := make([]int, n)
		// boxR 表示当前右边界下标最大的奇回文子串的右边界下标+1（初始化成任意 <= 0 的数都可以）
		// boxM 为该最大奇回文子串的中心位置，二者的关系为 boxR = boxM + halfLen[boxM]
		boxM, boxR := 0, 0
		for i := range halfLen {
			hl := 1
			if i < boxR {
				hl = min(halfLen[boxM*2-i], boxR-i)
			}
			for i >= hl && i+hl < n && s[i-hl] == s[i+hl] {
				hl++
				boxM, boxR = i, i+hl
			}
			halfLen[i] = hl
		}
	}

	// 只考虑偶回文串
	// https://codeforces.com/problemset/problem/1827/C 2600 单调栈
	manacherEven := func(s string) {
		// 注意没有加首尾哨兵
		n := len(s)
		// halfLen[i] 表示以 s[i],s[i+1] 为回文中心的最长偶回文子串的回文半径
		// 即闭区间 [i-halfLen[i]+1, i+halfLen[i]] 是一个偶回文子串，长为 halfLen[i]*2
		halfLen := make([]int, n-1)
		// boxR 表示当前右边界下标最大的偶回文子串的右边界下标（初始化成任意 <= 0 的数都可以）
		// boxM 为该最大偶回文子串的中心位置（左），二者的关系为 boxR = boxM + halfLen[boxM]
		boxM, boxR := 0, 0
		for i := range halfLen {
			hl := 0
			if i < boxR {
				hl = min(halfLen[boxM*2-i], boxR-i)
			}
			for i >= hl && i+hl+1 < n && s[i-hl] == s[i+hl+1] {
				hl++
				boxM, boxR = i, i+hl
			}
			halfLen[i] = hl
			// 此时可以处理右端点在 i+1 的回文串
		}
	}

	/* 后缀数组
	https://riteme.site/blog/2016-6-19/sais.html（包含 SA-IS 与 DC3 的效率对比）
	https://zork.net/~st/jottings/sais.html
	https://zhuanlan.zhihu.com/p/338547483
	注：Go1.13 开始使用 SA-IS 算法

	可视化 https://visualgo.net/zh/suffixarray

	常用分隔符 #(35) $(36) _(95) |(124)

	讲解+例题+套题 https://oi-wiki.org/string/sa/
	todo 题目推荐 https://www.luogu.com.cn/blog/luckyblock/post-bi-ji-hou-zhui-shuo-zu
	CF 上的课程 https://codeforces.com/edu/course/2
	CF tag https://codeforces.com/problemset?order=BY_RATING_ASC&tags=string+suffix+structures

	题目总结：（部分参考《后缀数组——处理字符串的有力工具》，PDF 见 https://github.com/EndlessCheng/cp-pdf）
	单个字符串
		模板题
			https://www.luogu.com.cn/problem/P3809
			https://atcoder.jp/contests/abc362/tasks/abc362_g 子串计数 注意有重复的 t
			https://judge.yosupo.jp/problem/suffixarray
			https://loj.ac/p/111
		可重叠最长重复子串
			LC1044 https://leetcode.cn/problems/longest-duplicate-substring/
			LC1062 https://leetcode.cn/problems/longest-repeating-substring/
			相当于求 max(height)，实现见下面的 longestDupSubstring
		不可重叠最长重复子串
			https://atcoder.jp/contests/abc141/tasks/abc141_e
			- http://poj.org/problem?id=1743
			可参考《算法与实现》p.223 以及 https://oi-wiki.org/string/sa/#是否有某字符串在文本串中至少不重叠地出现了两次
			重要技巧：按照 height 分组，每组中根据 sa 来处理组内后缀的位置
		可重叠的至少出现 k 次的最长重复子串
			https://www.luogu.com.cn/problem/P2852
			- http://poj.org/problem?id=3261
			二分答案，对 height 分组，判定组内元素个数不小于 k
		本质不同子串个数
			LC1698 https://leetcode.cn/problems/number-of-distinct-substrings-in-a-string/
			https://www.luogu.com.cn/problem/P2408
			https://www.luogu.com.cn/problem/SP694
			https://judge.yosupo.jp/problem/number_of_substrings
			https://atcoder.jp/contests/practice2/tasks/practice2_i
			https://codeforces.com/edu/course/2/lesson/2/5/practice/contest/269656/problem/A
			枚举每个后缀，计算前缀总数，再减掉重复，即 height[i]
			所以个数为 n*(n+1)/2-sum{height[i]} https://oi-wiki.org/string/sa/#_13
			相似思路 LC2261 含最多 K 个可整除元素的子数组 https://leetcode.cn/problems/k-divisible-elements-subarrays/solution/by-freeyourmind-2m6j/
		不同子串长度之和
			https://codeforces.com/edu/course/2/lesson/3/4/practice/contest/272262/problem/H
			思路同上，即 n*(n+1)*(n+2)/6-sum{height[i]*(height[i]+1)/2}
		带限制的不同子串个数
			https://codeforces.com/problemset/problem/271/D
			这题可以枚举每个后缀，跳过 height[i] 个字符，然后在前缀和上二分
		重复次数最多的连续重复子串
			https://codeforces.com/edu/course/2/lesson/2/5/practice/contest/269656/problem/F
			- http://poj.org/problem?id=3693 (数据弱)
			核心思想是枚举长度然后计算 LCP(i,i+l)，然后看是否还能再重复一次，具体代码见 main/edu/2/suffixarray/step5/f/main.go
		重复两次的最长连续重复子串
			LC1316 https://leetcode.cn/problems/distinct-echo-substrings/
			题解 https://leetcode.cn/problems/distinct-echo-substrings/solution/geng-kuai-de-onlog2n-jie-fa-hou-zhui-shu-8wby/
		子串统计类题目
			https://atcoder.jp/contests/abc213/tasks/abc213_f 用单调栈统计矩形面积
			https://codeforces.com/problemset/problem/123/D 2300 注：这是《挑战》上推荐的题目
			- https://codeforces.com/edu/course/2/lesson/2/5/practice/contest/269656/problem/D 本质上就是 CF123D
			https://codeforces.com/problemset/problem/802/I 2300 稍作改动
			https://codeforces.com/problemset/problem/316/G3 2400
			https://codeforces.com/problemset/problem/653/F 2600
			todo https://www.luogu.com.cn/problem/P2178
			 https://www.luogu.com.cn/problem/P3804
			 https://www.luogu.com.cn/problem/P4248 任意两后缀的 LCP 之和
		从字符串首尾取字符最小化字典序 todo
			https://oi-wiki.org/string/sa/#_10
		第 k 小子串 todo
			https://www.luogu.com.cn/problem/P3975 不同位置的相同子串算作一个/多个
			https://codeforces.com/problemset/problem/128/B 2100
			https://atcoder.jp/contests/arc097/tasks/arc097_a
		所有子串排序拼起来的第 k 个字母 todo
			https://qoj.ac/problem/4631 第 k 个字母在原串的下标
			https://www.codechef.com/problems/ALG1705 子串去重后再拼接
			https://codeforces.com/gym/103409/problem/J 子串去重后再拼接，先按照长度排序再按照字典序
	两个字符串
		最长公共子串 LC718 https://leetcode.cn/problems/maximum-length-of-repeated-subarray/
	               LC3135 https://leetcode.cn/problems/equalize-strings-by-adding-or-removing-characters-at-ends/
	               SPOJ LCS https://www.luogu.com.cn/problem/SP1811
	               https://codeforces.com/edu/course/2/lesson/2/5/practice/contest/269656/problem/B
	               http://poj.org/problem?id=2774
			用 '#' 拼接两字符串，遍历 height[1:] 若 sa[i]<len(s1) != (sa[i-1]<len(s1)) 则更新 maxLen
		长度不小于 k 的公共子串的个数 http://poj.org/problem?id=3415
			单调栈
		最短公共唯一子串 https://codeforces.com/contest/427/problem/D
			唯一性可以用 height[i] 与前后相邻值的大小来判定
		公共回文子串 http://judge.u-aizu.ac.jp/onlinejudge/description.jsp?id=2292
			todo
		所有循环串的比较计数 https://atcoder.jp/contests/abc272/tasks/abc272_f https://atcoder.jp/contests/abc272/submissions/35520643
			构造 s+s+"#"+t+t+"|"
		todo http://poj.org/problem?id=3729
		其他
			https://codeforces.com/problemset/problem/822/E 2400
	多个字符串
		多串最长公共子串 SPOJ LCS2 https://www.luogu.com.cn/problem/SP1812 https://loj.ac/p/171
	        LC1923 https://leetcode.cn/problems/longest-common-subpath/ http://poj.org/problem?id=3450
			拼接，二分答案，对 height 分组，判定组内元素对应不同字符串的个数等于字符串个数
		不小于 k 个字符串中的最长子串 http://poj.org/problem?id=3294
			拼接，二分答案，对 height 分组，判定组内元素对应不同字符串的个数不小于 k
		在每个字符串中至少出现两次且不重叠的最长子串 https://www.luogu.com.cn/problem/SP220
			拼接，二分答案，对 height 分组，判定组内元素在每个字符串中至少出现两次且 sa 的最大最小之差不小于二分值（用于判定是否重叠）
		出现或反转后出现在每个字符串中的最长子串 http://poj.org/problem?id=1226
			拼接反转后的串 s[i]+="#"+reverse(s)，拼接所有串，二分答案，对 height 分组，判定组内元素在每个字符串或其反转串中出现
		acSearch（https://www.luogu.com.cn/problem/P3796）的后缀数组做法
			拼接所有串（模式+文本，# 隔开），对每个模式 p 找其左右范围，满足该范围内 height[i] >= len(p)，这可以用 ST+二分或线段树二分求出，然后统计区间内的属于文本串的后缀
		不在其它字符串中出现的最短字典序最小子串 https://leetcode.cn/problems/shortest-uncommon-substring-in-an-array/
	反向问题
		根据 sa 反推有多少个能生成 sa 的字符串 https://codeforces.com/problemset/problem/1526/E 2400
	todo 待整理 http://poj.org/problem?id=3581
	 https://www.luogu.com.cn/problem/P5546
	 https://www.luogu.com.cn/problem/P2048
	 https://www.luogu.com.cn/problem/P4248
	 https://www.luogu.com.cn/problem/P4341
	 https://www.luogu.com.cn/problem/P6095
	 https://www.luogu.com.cn/problem/P4070
	*/
	suffixArray := func(s string) {
		// 后缀数组 sa（后缀序）
		// sa[i] 表示后缀字典序中的第 i 个字符串（的首字母）在 s 中的位置
		// 特别地，后缀 s[sa[0]:] 字典序最小，后缀 s[sa[n-1]:] 字典序最大
		type _tp struct {
			_  []byte
			sa []int32
		}
		sa := (*_tp)(unsafe.Pointer(suffixarray.New([]byte(s)))).sa // 注意这里的参数名称是 s，如果改了，下面的也得改

		// 其他写法
		// sa := *(*[]int32)(unsafe.Pointer(reflect.ValueOf(suffixarray.New([]byte(s))).Elem().FieldByName("sa").Field(0).UnsafeAddr()))
		// sa := *(*[]int)(unsafe.Pointer(reflect.ValueOf(suffixarray.New([]byte(s))).Elem().FieldByName("sa").UnsafeAddr())) // 旧版

		// 计算后缀名次数组
		// 后缀 s[i:] 位于后缀字典序中的第 rank[i] 个
		// 特别地，rank[0] 即 s 在后缀字典序中的排名，rank[n-1] 即 s[n-1:] 在字典序中的排名
		// 相当于 sa 的反函数，即 rank[sa[i]] = i
		rank := make([]int, len(sa))
		for i, p := range sa {
			rank[p] = i
		}

		// 计算高度数组（也叫 LCP 数组）
		// height[0] = 0（哨兵）
		// height[i] = LCP(s[sa[i]:], s[sa[i-1]:])  (i > 0)
		// 获取 s[i] 所在位置的高度：height[rank[i]]
		// 由于 height 数组的性质，可以和二分/单调栈/单调队列结合
		// 见 https://codeforces.com/edu/course/2/lesson/2/5/practice/contest/269656/problem/D
		// 	  https://codeforces.com/edu/course/2/lesson/2/5/practice/contest/269656/problem/E
		//    https://codeforces.com/problemset/problem/873/F
		height := make([]int, len(sa)) // 注：也可以定义 height[n]=0 作为哨兵
		h := 0
		// 计算 s 与 s[sa[rank[0]-1]:] 的 LCP（记作 LCP0）
		// 计算 s[1:] 与 s[sa[rank[1]-1]:] 的 LCP（记作 LCP1）
		// 计算 s[2:] 与 s[sa[rank[2]-1]:] 的 LCP
		// ...
		// 计算 s[n-1:] 与 s[sa[rank[n-1]-1]:] 的 LCP
		// 从 LCP0 到 LCP1，我们只去掉了 s[0] 和 s[sa[rank[0]-1]] 这两个字符
		// 所以 LCP1 >= LCP0 - 1
		// 这样就能加快 LCP 的计算了（类似滑动窗口）
		// 注：实际只计算了 n-1 对 LCP，因为我们跳过了 rank[i] = 0 的情况
		for i, rk := range rank {
			if h > 0 {
				h--
			}
			if rk > 0 {
				for j := int(sa[rk-1]); i+h < len(s) && j+h < len(s) && s[i+h] == s[j+h]; h++ {
				}
			}
			height[rk] = h
		}

		st := newSparseTable(height, func(a int, b int) int { return min(a, b) })
		// 返回 LCP(s[i:], s[j:])，即两个后缀的最长公共前缀
		// 注：若允许离线可以用 Trie+Tarjan 做到线性
		// https://codeforces.com/problemset/problem/822/E
		lcp := func(i, j int) int {
			if i == j {
				return len(sa) - i
			}
			// 将 s[i:] 和 s[j:] 通过 rank 数组映射为 height 的下标
			ri, rj := rank[i], rank[j]
			if ri > rj {
				ri, rj = rj, ri
			}
			// ri+1 是因为 height 的定义是 sa[i] 和 sa[i-1]
			// rj+1 是因为 query 是左闭右开
			return st.query(ri+1, rj+1)
		}

		// EXTRA: 比较两个子串，返回 strings.Compare(s[l1:r1], s[l2:r2])，注意是左闭右开区间
		// https://codeforces.com/edu/course/2/lesson/2/5/practice/contest/269656/problem/C
		// https://codeforces.com/problemset/problem/611/D
		// LC1977 https://leetcode.cn/problems/number-of-ways-to-separate-numbers/
		// https://leetcode.cn/problems/lexicographically-smallest-string-after-reverse/
		compareSubstring := func(l1, r1, l2, r2 int) int {
			len1, len2 := r1-l1, r2-l2
			l := lcp(l1, l2)
			if l >= min(len1, len2) {
				// 一个是子串另一个子串的前缀，或者完全相等
				return len1 - len2
			}
			// 此时两个子串一定不相等
			return rank[l1] - rank[l2] // 也可以写 int(s[l1+l]) - int(s[l2+l])
		}

		// EXTRA: 可重叠最长重复子串
		// LC1044 https://leetcode.cn/problems/longest-duplicate-substring/
		longestDupSubstring := func() string {
			maxP, maxH := 0, 0
			for i, h := range height {
				if h > maxH {
					maxP, maxH = i, h
				}
			}
			return s[sa[maxP] : int(sa[maxP])+maxH]
		}

		// EXTRA: 按后缀字典序求前缀和
		// vals[i] 表示 s[i] 的某个属性
		vals := make([]int, len(sa))
		prefixSum := make([]int, len(sa)+1)
		for i, p := range sa {
			prefixSum[i+1] = prefixSum[i] + vals[p]
		}

		// EXTRA: 找出数组中的所有字符串，其是某个字符串的子串
		// 先拼接字符串，然后根据 height 判断前后是否有能匹配的
		// NOTE: 下面的代码展示了一种「标记 s[i] 属于原数组的哪个元素」的技巧: 在 i>0&&s[i]=='#' 时将 cnt++，其余的 s[i] 指向的 cnt 就是原数组的下标
		// LC1408 https://leetcode.cn/problems/string-matching-in-an-array/ 「小题大做」
		findAllSubstring := func(a []string) (ans []string) {
			s := "#" + strings.Join(a, "#")
			n := len(s)
			lens := make([]int, n) // lens[i] > 0 表示 s[i] 是原数组中的某个字符串的首字母，且 lens[i] 为该字符串长度
			cnt := 0
			for i := 1; i < n; i++ {
				if s[i-1] == '#' {
					lens[i] = len(a[cnt])
					cnt++
				}
			}
			// 计算 sa & height ...
			for i, p := range sa {
				if l := lens[p]; l > 0 {
					if height[i] >= l || i+1 < n && height[i+1] >= l {
						ans = append(ans, s[p:int(p)+l])
					}
				}
			}
			return
		}

		// debug
		for i, h := range height {
			suffix := s[sa[i]:]
			if h == 0 {
				println(" ", suffix)
			} else {
				println(h, suffix)
			}
		}

		// 注：极限优化用
		// 同 sa.Lookup([]byte(t), -1) 
		// 但 sa.Lookup 会 copy sa slice，下面的代码可以避免 copy
		// ！请勿修改返回值
		lookUp := func(t string) []int32 {
			// 找后缀序中的第一个 >= t 的后缀
			i := sort.Search(len(sa), func(i int) bool { return strings.Compare(s[sa[i]:], t) >= 0 })
			// 找后缀序中的第一个「前缀不含 t」的后缀
			j := i + sort.Search(len(sa)-i, func(j int) bool { return !strings.HasPrefix(s[sa[j+i]:], t) })
			return sa[i:j]
		}

		_ = []any{compareSubstring, longestDupSubstring, findAllSubstring, lookUp}
	}

	// 若输入为 []int32，通过将每个元素拆成 4 个 byte，从而可以调用库函数计算 SA
	// 若有负数，且需要满足有序性，可以整体减去 math.MinInt32（或者简单地 +1e9 等）转成 uint32
	suffixArrayInt := func(s []int32) []int32 {
		n := len(s)
		tmp := make([]byte, 0, n*4)
		for _, v := range s {
			tmp = append(tmp, byte(v>>24), byte(v>>16), byte(v>>8), byte(v))
		}

		type _tp struct {
			_  []byte
			sa []int32
		}
		_sa := (*_tp)(unsafe.Pointer(suffixarray.New(tmp))).sa

		sa := make([]int32, 0, n)
		for _, p := range _sa {
			if p&3 == 0 { // 是 4 的倍数的 _sa[i] 就对应着数组 s 的 sa[i]
				sa = append(sa, p>>2)
			}
		}
		return sa
	}

	// 另一种写法，O(1) 得到 _s
	// 注意由于小端序的缘故，这里得到的 _s 和上面是不一样的，所以只有当题目与顺序无关时才可以使用
	suffixArrayInt = func(s []int32) []int32 {
		_sh := (*reflect.SliceHeader)(unsafe.Pointer(&s))
		_sh.Len *= 4
		_sh.Cap *= 4
		tmp := *(*[]byte)(unsafe.Pointer(_sh))

		type _tp struct {
			_  []byte
			sa []int32
		}
		_sa := (*_tp)(unsafe.Pointer(suffixarray.New(tmp))).sa

		sa := make([]int32, 0, len(s))
		for _, p := range _sa {
			if p&3 == 0 { // 是 4 的倍数的 _sa[i] 就对应着数组 a 的 sa[i]
				sa = append(sa, p>>2)
			}
		}
		return sa
	}

	// 注：这是《挑战》上的实现方案，复杂度 O(nlog^2(n))
	// 相关思想 https://codeforces.com/problemset/problem/1654/F 2800
	suffixArrayInt2 := func(a []int) []int {
		n := len(a)
		sa := make([]int, n+1)
		rank := make([]int, n+1)
		k := 0
		compareSA := func(i, j int) bool {
			if rank[i] != rank[j] {
				return rank[i] < rank[j]
			}
			ri, rj := -1, -1
			if i+k <= n {
				ri = rank[i+k]
			}
			if j+k <= n {
				rj = rank[j+k]
			}
			return ri < rj
		}
		for i := 0; i <= n; i++ {
			sa[i] = i
			rank[i] = -1
			if i < n {
				rank[i] = a[i]
			}
		}
		for k = 1; k <= n; k *= 2 {
			sort.Slice(sa, func(i, j int) bool { return compareSA(sa[i], sa[j]) })
			tmp := make([]int, n+1)
			tmp[sa[0]] = 0
			for i := 1; i <= n; i++ {
				tmp[sa[i]] = tmp[sa[i-1]]
				if compareSA(sa[i-1], sa[i]) {
					tmp[sa[i]]++
				}
			}
			rank = tmp
		}
		sa = sa[1:]
		return sa
	}

	// O(n^2) 计算 LCP —— 如果你不想用后缀数组的话
	// 见字符串题单 https://leetcode.cn/circle/discuss/SJFwQI/
	// https://codeforces.com/problemset/problem/1948/D 1700 也有更简单的做法
	// https://codeforces.com/problemset/problem/2045/H 2200
	// https://codeforces.com/problemset/problem/1562/E 2500 LIS
	lcpArray := func(s string) {
		n := len(s)
		lcp := make([][]int, n+1)
		for i := range lcp {
			lcp[i] = make([]int, n+1)
		}
		for i := n - 1; i >= 0; i-- {
			for j := n - 1; j >= 0; j-- { // 或者 j >= i，或者 j > i
				if s[i] == s[j] {
					lcp[i][j] = lcp[i+1][j+1] + 1
				}
			}
		}

		// O(1) 计算 strings.Compare(s[l1:r1], s[l2:r2])
		// 如果上面内层循环写的是 j >= 0，那么这两个子串没有左右位置要求
		compare := func(l1, r1, l2, r2 int) int {
			len1, len2 := r1-l1, r2-l2
			l := lcp[l1][l2]
			if l >= min(len1, len2) {
				if len1 == len2 { // 相等
					return 0
				}
				if len1 < len2 { // <    s[l1:r1] 是 s[l2:r2] 的前缀
					return -1
				}
				return 1 // >    s[l2:r2] 是 s[l1:r1] 的前缀
			}
			if s[l1+l] < s[l2+l] { // <
				return -1
			}
			return 1 // >
		}

		// compare 的简化版
		less := func(l1, r1, l2, r2 int) bool {
			len1, len2 := r1-l1, r2-l2
			l := lcp[l1][l2]
			if l >= min(len1, len2) {
				return len1 < len2
			}
			return s[l1+l] < s[l2+l]
		}

		// 判断 s[l1:r1] 是否为 s[l2:r2] 的前缀
		isPrefix := func(l1, r1, l2, r2 int) bool {
			len1, len2 := r1-l1, r2-l2
			return len1 <= len2 && lcp[l1][l2] >= len1
		}

		_ = []any{compare, less, isPrefix}
	}

	_ = []any{
		unsafeToBytes, unsafeToString,
		indexAll,
		stringHashSingleMod, stringHashDoubleMod,
		kmpCalcPi, kmpSearch, calcMinPeriod, failTree,
		calcZ, zSearch, zCompare, // Z 函数
		smallestRepresentation,
		isSubseq, subsequenceAutomaton, // 子序列自动机
		palindromeExpandAroundCenter, manacher, manacherOdd, manacherEven, // 中心扩展法、马拉车
		suffixArray, suffixArrayInt, suffixArrayInt2, // 后缀数组
		lcpArray,
	}
}

// AC 自动机见 trie.go
// 后缀自动机见 sam.go
