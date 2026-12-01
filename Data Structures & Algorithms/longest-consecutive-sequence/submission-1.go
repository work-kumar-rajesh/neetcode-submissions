func longestConsecutive(nums []int) int {
	store := make(map[int]struct{})

	ans := 0

	for idx := range nums {
		store[nums[idx]] = struct{}{}
	}

	for key,_ := range store {
		if _,ok := store[key-1] ; ok {
			continue
		}

		count := 0 
		curr := key

		for {
			_,found := store[curr]
			if !found{break}
			count++
			curr++
		}
		ans = max(ans,count)
	}
	return ans
}
