import "slices"

func topKFrequent(nums []int, k int) []int {
	frequency := make(map[int]int)

	for idx := range nums {
		frequency[nums[idx]]++
	}

	store := make([][]int,0)

	for key,value := range frequency {
		store = append(store,[]int{key,value})
	}

	slices.SortFunc(store,func(a,b []int)int {
		return b[1]-a[1]
	})
	ans := make([]int,k)

	for i := 0 ; i < k ; i++ {
		ans[i] =store[i][0]
	}
	return ans
}
