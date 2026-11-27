package meeting

import "fmt"

func ExamplePerson_String() {
	fmt.Println(NewPerson("Ada Lovelace", "ada@example.org"))

	// Output:
	// Ada Lovelace <ada@example.org>
}
