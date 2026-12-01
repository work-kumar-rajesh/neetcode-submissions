func trap(height []int) int {
    n := len(height)

    if n == 0 {
        return 0
    }

    prefix := make([]int, n)
    suffix := make([]int, n)

    // Calculate prefix maximum
    prefix[0] = height[0]

    for i := 1; i < n; i++ {
        prefix[i] = max(prefix[i-1], height[i])
    }

    // Calculate suffix maximum
    suffix[n-1] = height[n-1]

    for i := n-2; i >= 0; i-- {
        suffix[i] = max(suffix[i+1], height[i])
    }

    // Calculate trapped water
    ans := 0

    for i := 0; i < n; i++ {
        water := min(prefix[i], suffix[i]) - height[i]
        ans += water
    }

    return ans
}