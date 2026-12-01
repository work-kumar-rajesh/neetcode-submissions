
import "slices"

func threeSum(nums []int) [][]int {
    n := len(nums)
    slices.Sort(nums)

    ans := make([][]int, 0)

    for i := 0; i < n; i++ {
        if i > 0 && nums[i] == nums[i-1] {
            continue
        }

        required := -nums[i]
        j, k := i+1, n-1

        for j < k {
            curr := nums[j] + nums[k]

            if curr == required {
                ans = append(ans, []int{nums[i], nums[j], nums[k]})

                temp := nums[j]
                for j < k && nums[j] == temp {
                    j++
                }

                temp = nums[k]
                for j < k && nums[k] == temp {
                    k--
                }

                continue
            }

            if curr < required {
                j++
            } else {
                k--
            }
        }
    }

    return ans
}
