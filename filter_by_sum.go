package sprint

func FilterBySum(arr [][]int, limit int) [][]int {
    result := [][]int{} // empty, not nil

    for _, subarray := range arr {
        sum := 0
        for _, value := range subarray {
            sum += value
        }
        if sum >= limit {
            result = append(result, subarray)
        }
    }

    return result
}

