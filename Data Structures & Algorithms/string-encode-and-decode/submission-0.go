type Solution struct{}

func (s *Solution) Encode(strs []string) string {
	var sb strings.Builder

	for idx := range strs {
		curr := strs[idx]
		length := len(curr)
		sb.WriteString(strconv.Itoa(length))
		sb.WriteByte('#')
		sb.WriteString(curr)
	}

	return sb.String()
}

func (s *Solution) Decode(encoded string) []string {
	ans := make([]string,0)
	idx := 0 

	for idx < len(encoded) {
		curr := ""
		for encoded[idx] != '#' {
			curr = curr + string(encoded[idx])
			idx++
		}
		count,_ := strconv.Atoi(curr)
		final := ""
		for count > 0 {
			idx++
			count--
			final = final + string(encoded[idx])
		}
		idx++
		ans = append(ans,final)
	}
	return ans 
}
















