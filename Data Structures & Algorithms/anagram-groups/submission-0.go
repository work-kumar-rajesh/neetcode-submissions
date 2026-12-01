func groupAnagrams(strs []string) [][]string {
	store := make(map[[26]int][]string)
	ans := make([][]string,0)

	for idx := range strs {
		var curr [26]int
		for i := range strs[idx] {
			curr[strs[idx][i]-'a']++
		}
		store[curr] = append(store[curr],strs[idx])
	}

	for _,value := range store {
		group := make([]string,0)
		for i := range value {
			group = append(group,value[i])
		}
		ans = append(ans,group)
	}
	
	return ans
}
