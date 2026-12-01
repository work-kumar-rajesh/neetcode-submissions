func isAnagram(s string, t string) bool {
	count := make([]int,26)

	for idx,_ := range s {
		count[s[idx]-'a']++
	}

	for idx,_ := range t {
		count[t[idx]-'a']--
	}

	for i := 0 ; i < 26 ; i++ {
		if count[i] != 0 { return false }
	}

	return true
}
