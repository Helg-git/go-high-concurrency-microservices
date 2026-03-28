package main

// 求一个 int 切片里的最大值
func MaxInt(nums []int) int {
    max := nums[0]
    for _, n := range nums {
        if n > max {
            max = n
        }
    }
    return max
}

// 求一个 float64 切片里的最大值——把上面的复制粘贴改个类型
func MaxFloat(nums []float64) float64 {
    max := nums[0]
    for _, n := range nums {
        if n > max {
            max = n
        }
    }
    return max
}

