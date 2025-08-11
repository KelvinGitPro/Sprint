package sprint
import "sort"

func SortIntegerTable(table []int) []int {
    sort.Ints(table) // sorts in place
    return table
}
