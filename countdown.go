package sprint

import "fmt"

func Countdown(n int) string {
	result := ""

	// Count down by 2s
	for i := n; i > 0; i -= 2 {
		result += fmt.Sprintf("%d, ", i)
	}

	// End with "0!"
	result += "0!"

	return result
}
