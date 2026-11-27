package meeting

import "fmt"

func ExampleDuration_String() {
	fmt.Println(NewDuration(1, 30))
	fmt.Println(NewDuration(0, 15))
	fmt.Println(NewDuration(2, 0))

	// Output:
	// 1:30 h
	// 0:15 h
	// 2:00 h
}
