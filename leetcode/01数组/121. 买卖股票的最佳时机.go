package main

// 121. 买卖股票的最佳时机

// 给定一个数组 prices ，它的第i 个元素prices[i] 表示一支给定股票第 i 天的价格。
// 你只能选择 某一天 买入这只股票，并选择在 未来的某一个不同的日子 卖出该股票。
// 设计一个算法来计算你所能获取的最大利润。
// 返回你可以从这笔交易中获取的最大利润。如果你不能获取任何利润，返回 0 。

// maxProfit .
// 因为股票只能买卖一次，那么贪心的想法很自然就是取左侧最小值，取右侧最大值，两者的差值就是最大利润
func maxProfit(prices []int) int {
	// 最小成本、最大利润
	minCost, maxResult := prices[0], 0

	// 遍历后面每一天的股票价格，计算最大利润或者更新最小成本
	for i := 1; i < len(prices); i++ {
		if prices[i] > minCost {
			// 价格大于之前的最小成本 -- 计算最大利润
			maxResult = max(maxResult, prices[i]-minCost)
		} else {
			// 价格小于之前的最小成本 -- 更新最小成本，确保后面的天数中可以获取到更大的利润
			minCost = prices[i]
		}
	}

	return maxResult
}
