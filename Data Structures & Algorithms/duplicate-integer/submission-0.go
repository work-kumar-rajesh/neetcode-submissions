func hasDuplicate(nums []int) bool {
    store := make(map[int]struct{})
	for idx := range nums {
		if _,ok := store[nums[idx]] ; ok {
			return true
		}
		store[nums[idx]] = struct{}{}
	}
	return false
}
