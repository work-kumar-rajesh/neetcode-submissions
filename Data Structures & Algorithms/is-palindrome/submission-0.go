func isPalindrome(s string) bool {
	alphaNumeric := ""

	for idx := range s {
		curr := s[idx]
		if curr >= 'A' && curr <= 'Z' {
			alphaNumeric += string('a'+ curr-'A')
		}
		if curr >= 'a' && curr <= 'z' {
			alphaNumeric += string(curr)
		}
		if curr >= '0' && curr <= '9' {
			alphaNumeric += string(curr)
		}
	}

	i,j := 0 ,len(alphaNumeric)-1

	for i <= j {
		if alphaNumeric[i] != alphaNumeric[j] { return false }
		i++
		j--
	}
	return true
}
