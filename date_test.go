package meeting

import "fmt"

func ExampleDate_String() {
	fmt.Println(NewDate(26, 11, 2026))
	fmt.Println(NewDate(1, 2, 2027))

	// Output:
	// 26.11.2026
	// 01.02.2027
}
