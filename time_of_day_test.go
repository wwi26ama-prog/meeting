package meeting

import "fmt"

func ExampleTimeOfDay_String() {
	fmt.Println(NewTimeOfDay(14, 30))
	fmt.Println(NewTimeOfDay(9, 5))

	// Output:
	// 14:30
	// 09:05
}

func ExampleTimeOfDay_Add() {
	fmt.Println(NewTimeOfDay(14, 0).Add(NewDuration(1, 30)))
	fmt.Println(NewTimeOfDay(9, 45).Add(NewDuration(0, 30)))
	fmt.Println(NewTimeOfDay(10, 50).Add(NewDuration(1, 20)))
	fmt.Println(NewTimeOfDay(8, 0).Add(NewDuration(0, 0)))

	// Output:
	// 15:30
	// 10:15
	// 12:10
	// 08:00
}

// `Add` liefert eine neue Uhrzeit und ändert die Uhrzeit `start` nicht.
func ExampleTimeOfDay_Add_unchanged() {
	start := NewTimeOfDay(14, 0)
	end := start.Add(NewDuration(1, 30))
	fmt.Println(start, end)

	// Output:
	// 14:00 15:30
}

func ExampleTimeOfDay_Before() {
	fmt.Println(NewTimeOfDay(9, 0).Before(NewTimeOfDay(10, 0)))
	fmt.Println(NewTimeOfDay(10, 0).Before(NewTimeOfDay(9, 0)))
	fmt.Println(NewTimeOfDay(9, 15).Before(NewTimeOfDay(9, 30)))
	fmt.Println(NewTimeOfDay(9, 30).Before(NewTimeOfDay(9, 15)))

	// Output:
	// true
	// false
	// true
	// false
}

// Bei verschiedenen Stunden zählen die Minuten nicht.
func ExampleTimeOfDay_Before_minutes() {
	fmt.Println(NewTimeOfDay(9, 45).Before(NewTimeOfDay(10, 15)))
	fmt.Println(NewTimeOfDay(10, 15).Before(NewTimeOfDay(9, 45)))

	// Output:
	// true
	// false
}

func ExampleTimeOfDay_Before_equal() {
	fmt.Println(NewTimeOfDay(9, 30).Before(NewTimeOfDay(9, 30)))

	// Output:
	// false
}
