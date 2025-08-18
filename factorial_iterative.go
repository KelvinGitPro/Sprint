package sprint

//import "fmt"

func FactorialIterative(n int) int {
	if n < 0 {
		return 0
	}
	result := 1
	for i := 2; i <= n; i++ {
		// check for overflow before multiplying
		if result > (1<<31-1)/i {
			return 0
		}
		result *= i
	}
	return result
}

//func main() {
//	fmt.Println(FactorialIterative(5))  // 120
//	fmt.Println(FactorialIterative(-3)) // 0
//	fmt.Println(FactorialIterative(13)) // 0 (overflow)
// }
