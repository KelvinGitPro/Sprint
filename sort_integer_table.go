package sprint
import "sort"

func SortIntegerTable(table []int) []int {
    
	func SortIntegerTable(table []int) []int {
    n := len(table)
    for i := 0; i < n-1; i++ {
        for j := 0; j < n-i-1; j++ {
            if table[j] > table[j+1] {
                // Swap elements
                table[j], table[j+1] = table[j+1], table[j]
            }
        }
    }
    return table
}

	
	
	// sort.Ints(table) // sorts in place
	// return table
	
}
