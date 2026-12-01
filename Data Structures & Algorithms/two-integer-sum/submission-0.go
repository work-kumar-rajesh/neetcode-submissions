func twoSum(nums []int, target int) []int {
    store := make(map[int]int)

	for idx := range nums {
		val,ok := store[target-nums[idx]]
		if ok {
			return []int{val,idx}
		}
		store[nums[idx]] = idx
	}

	return []int{}
}
