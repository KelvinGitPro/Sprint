package sprint

func BalanceOut(arr []bool) []bool {
    // Step 1: Count trues and falses
    countTrue := 0
    countFalse := 0
    for _, v := range arr {
        if v {
            countTrue++
        } else {
            countFalse++
        }
    }

    // Step 2: Compare counts and append missing values
    if countTrue > countFalse {
        diff := countTrue - countFalse
        for i := 0; i < diff; i++ {
            arr = append(arr, false)
        }
    } else if countFalse > countTrue {
        diff := countFalse - countTrue
        for i := 0; i < diff; i++ {
            arr = append(arr, true)
        }
    }
    // If they're equal, we do nothing

    return arr
}
