package main

import (
	"strconv"
	"strings"
)

// https://space.bilibili.com/206214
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
