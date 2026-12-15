package copypasta

/* 交互题

模板见 template/interactive_problem

## 基础

https://codeforces.com/problemset/problem/2280/B 1000
https://codeforces.com/problemset/problem/1167/B 1400
参考代码：https://codeforces.com/contest/1167/submission/283370006

## 二分

https://codeforces.com/problemset/problem/1807/E 1300 数组
https://codeforces.com/problemset/problem/1999/G1 1500
https://codeforces.com/problemset/problem/1698/D 1600
https://codeforces.com/problemset/problem/1479/A 1700 数组（同 LC162）
https://codeforces.com/problemset/problem/1999/G2 1700 三分
https://codeforces.com/problemset/problem/1010/B 1800
https://codeforces.com/problemset/problem/2168/B ~1800 通信题
https://codeforces.com/problemset/problem/1063/C 1900
https://codeforces.com/problemset/problem/1486/C2 1900 数组
https://codeforces.com/problemset/problem/1697/D 1900
https://codeforces.com/problemset/problem/1103/B 2000 倍增 + 二分
https://codeforces.com/problemset/problem/1624/F 2000 动态二分
https://codeforces.com/problemset/problem/2219/B2 2000 奇偶性
https://codeforces.com/problemset/problem/1363/D 2100
https://codeforces.com/problemset/problem/713/B 2200 分类讨论
https://codeforces.com/problemset/problem/1520/F2 2200
https://codeforces.com/problemset/problem/1592/D 2300
https://codeforces.com/problemset/problem/2163/D2 2500
https://codeforces.com/problemset/problem/1838/F 3000

## 位运算

https://codeforces.com/problemset/problem/1556/D 1800
https://codeforces.com/problemset/problem/1780/D 1800
https://codeforces.com/problemset/problem/1207/E 1900 脑筋急转弯
https://codeforces.com/problemset/problem/2077/B 1900
https://codeforces.com/problemset/problem/1088/D 2000
https://codeforces.com/problemset/problem/1451/E2 2300
https://codeforces.com/problemset/problem/1534/E 2300
https://codeforces.com/problemset/problem/835/E 2400
https://codeforces.com/problemset/problem/1934/D2 2400
https://codeforces.com/problemset/problem/1365/G 2800

## 数组/字符串 思维 构造

https://codeforces.com/problemset/problem/727/C 1400 问 a[i]+a[j]
https://codeforces.com/problemset/problem/1425/F 1400
https://codeforces.com/problemset/problem/2013/C 1400
https://codeforces.com/problemset/problem/1407/C 1600
https://codeforces.com/problemset/problem/1797/C 1600 网格图
https://codeforces.com/problemset/problem/2037/E 1600
https://codeforces.com/problemset/problem/1934/C 1700 网格图
https://codeforces.com/problemset/problem/2135/B 1700 曼哈顿距离
https://codeforces.com/problemset/problem/730/B 1800 C++ std::minmax 源码
https://codeforces.com/problemset/problem/2038/G 1900
https://codeforces.com/problemset/problem/896/B 2000
https://codeforces.com/problemset/problem/1521/C 2000
https://codeforces.com/problemset/problem/1634/D 2000
https://codeforces.com/problemset/problem/1023/E 2100 网格图
https://codeforces.com/problemset/problem/1205/C 2400 网格图
https://codeforces.com/problemset/problem/1617/D2 2400
https://codeforces.com/problemset/problem/2109/C3 2600 数学 加减乘除数位和 从 X 到 Y
https://leetcode.cn/problems/guess-the-majority-in-a-hidden-array/ LC1538 找出隐藏数组中出现次数最多的元素
https://www.luogu.com.cn/problem/P12399 最大子段和

## 随机

https://codeforces.com/problemset/problem/2074/E 1600
https://codeforces.com/problemset/problem/1729/E 1800 进阶问题：保证 q(a,b) = q(b,a)
https://codeforces.com/problemset/problem/843/B 2000 数组 链表
https://codeforces.com/problemset/problem/1114/E 2200 数论
https://codeforces.com/problemset/problem/1840/G2 2500

## DP

https://codeforces.com/problemset/problem/1839/E 2400

## 树

https://codeforces.com/problemset/problem/2001/C 1500 二分
https://codeforces.com/problemset/problem/2258/C 1600 直径
https://codeforces.com/problemset/problem/1146/C 1700 二分 直径
https://codeforces.com/problemset/problem/1534/D 1800 奇偶
https://codeforces.com/problemset/problem/1044/B 1900
https://codeforces.com/problemset/problem/1305/D 1900 LCA 排除法 拓扑排序
https://codeforces.com/problemset/problem/1592/D 2300 二分
https://codeforces.com/problemset/problem/1174/F 2400
https://codeforces.com/problemset/problem/1370/F2 2700

## 图

https://codeforces.com/problemset/problem/1815/B 2000
https://codeforces.com/problemset/problem/1498/E 2200 竞赛图 SCC
https://codeforces.com/problemset/problem/1514/E 2700 竞赛图 SCC

## 数论

https://codeforces.com/problemset/problem/679/A 1400 判断质数
https://codeforces.com/problemset/problem/1155/E 2200 拉格朗日插值
https://codeforces.com/problemset/problem/1355/F 2600
https://codeforces.com/problemset/problem/1406/E 2600 埃氏筛背景 + 分块

## 其他

https://codeforces.com/problemset/problem/1503/B 1700 构造、棋盘染色
https://codeforces.com/problemset/problem/1918/E 2200 快排
https://codeforces.com/problemset/problem/1137/D 2400 快慢指针
- 做法同 LC142. 环形链表 II https://leetcode.cn/problems/linked-list-cycle-ii/
https://codeforces.com/problemset/problem/1470/C 2500 打表找规律
https://codeforces.com/problemset/problem/1826/F 2800 数学

*/
