
func maxArea(heights []int) int {
    n := len(heights)
    i, j := 0, n-1

    ans := 0

    for i < j {
        width := j - i
        height := min(heights[i], heights[j])

        area := width * height
        ans = max(ans, area)

        if heights[i] < heights[j] {
            i++
        } else {
            j--
        }
    }

    return ans
}
