package main

import "slices"

// https://space.bilibili.com/206214
func rearrangeArray1(nums []int, k int64) []int {
	slices.Sort(nums)

	n := len(nums)
	s := int64(0)
	for i, x := range nums {
		s += int64(x)
		if s < k {
			continue
		}
		if s == k {
			// 整个数组的元素和为 k，或者 nums 所有元素都相等
			if i == n-1 || nums[0] == nums[n-1] {
				return nil
			}
			if nums[i] == nums[n-1] {
				nums[i], nums[0] = nums[0], nums[i]
				// s 不变，此时 nums[i] < nums[n-1]，那么下一行代码执行后，s > k
			}
			nums[i], nums[n-1] = nums[n-1], nums[i]
		}
		break
	}
	return nums
}

func rearrangeArray2(nums []int, k int64) []int {
	n := len(nums)
	minI := slices.Index(nums, slices.Min(nums))
	nums[minI], nums[0] = nums[0], nums[minI] // 最小值换到最左边

	maxI := slices.Index(nums, slices.Max(nums))
	nums[maxI], nums[n-1] = nums[n-1], nums[maxI] // 最大值换到最右边

	// 其余逻辑不变
	s := int64(0)
	for i, x := range nums {
		s += int64(x)
		if s < k {
			continue
		}
		if s == k {
			if i == n-1 || nums[0] == nums[n-1] {
				return nil
			}
			if nums[i] == nums[n-1] {
				nums[i], nums[0] = nums[0], nums[i]
			}
			nums[i], nums[n-1] = nums[n-1], nums[i]
		}
		break
	}
	return nums
}

func rearrangeArray(nums []int, k int64) []int {
	n := len(nums)
	s := int64(0)
	for i, x := range nums {
		s += int64(x)
		if s < k {
			continue
		}
		if s == k {
			if i == n-1 {
				return nil
			}
			if x == nums[i+1] {
				allSame := true
				for j, y := range nums {
					if y != x {
						p := i
						if j > i {
							p++
						}
						nums[j], nums[p] = nums[p], nums[j] // 交换后，nums[i] != nums[i+1]
						allSame = false
						break
					}
				}
				if allSame {
					return nil
				}
			}
			nums[i], nums[i+1] = nums[i+1], nums[i]
		}
		break
	}
	return nums
}
