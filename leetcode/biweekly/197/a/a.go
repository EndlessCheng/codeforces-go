package main

// https://space.bilibili.com/206214
func candyDistribution1(numAdults, numChildren int) (ans int) {
	for {
		adults := min(numAdults, 4)
		numAdults -= adults
		numChildren -= 12 - adults // 剩余糖果分给儿童
		if numChildren < 0 {       // Bob 收到了糖果
			return
		}
		ans += 5
	}
}

func candyDistribution2(numAdults, numChildren int) int {
	if numAdults/4 > numChildren/8 {
		return numChildren / 8 * 5
	}

	numChildren -= numAdults/4*8 + 12 - numAdults%4
	if numChildren < 0 {
		return numAdults / 4 * 5
	}

	return (numAdults/4 + 1 + numChildren/12) * 5
}

func candyDistribution(numAdults, numChildren int) int {
	return min(numChildren/8, (numChildren+numAdults)/12) * 5
}
