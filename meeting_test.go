package meeting

import "fmt"

func ExampleMeeting_String() {
	ada := NewPerson("Ada Lovelace", "ada@example.org")
	alan := NewPerson("Alan Turing", "alan@example.org")
	retro := NewMeeting("Retro", NewDate(26, 11, 2026), NewTimeOfDay(14, 0), NewDuration(1, 30), ada, alan)
	standup := NewMeeting("Standup", NewDate(27, 11, 2026), NewTimeOfDay(9, 0), NewDuration(0, 15))

	fmt.Println(retro)
	fmt.Println(standup)

	// Output:
	// Retro am 26.11.2026 um 14:00 (1:30 h) mit Ada Lovelace, Alan Turing
	// Standup am 27.11.2026 um 09:00 (0:15 h)
}

func ExampleMeeting_End() {
	retro := NewMeeting("Retro", NewDate(26, 11, 2026), NewTimeOfDay(14, 0), NewDuration(1, 30))
	standup := NewMeeting("Standup", NewDate(27, 11, 2026), NewTimeOfDay(9, 50), NewDuration(0, 15))

	fmt.Println(retro.End())
	fmt.Println(standup.End())

	// Output:
	// 15:30
	// 10:05
}

// Die Tests zu `Overlaps` prüfen jedes Paar von Meetings in beiden Richtungen,
// denn ob sich zwei Meetings überschneiden, hängt nicht von der Reihenfolge ab.
// Alle Meetings finden am selben Tag statt, außer im Test für verschiedene Tage.

func ExampleMeeting_Overlaps() {
	day := NewDate(26, 11, 2026)
	planning := NewMeeting("Planung", day, NewTimeOfDay(9, 0), NewDuration(1, 0)) // 09:00 bis 10:00
	review := NewMeeting("Review", day, NewTimeOfDay(9, 30), NewDuration(1, 0))   // 09:30 bis 10:30
	lunch := NewMeeting("Mittag", day, NewTimeOfDay(12, 0), NewDuration(0, 45))   // 12:00 bis 12:45

	fmt.Println(planning.Overlaps(review), review.Overlaps(planning))
	fmt.Println(planning.Overlaps(lunch), lunch.Overlaps(planning))
	fmt.Println(planning.Overlaps(planning))

	// Output:
	// true true
	// false false
	// true
}

// Ein Meeting, das ganz in einem anderen liegt, überschneidet sich mit ihm.
func ExampleMeeting_Overlaps_inside() {
	day := NewDate(26, 11, 2026)
	workshop := NewMeeting("Workshop", day, NewTimeOfDay(8, 0), NewDuration(4, 0)) // 08:00 bis 12:00
	call := NewMeeting("Telefonat", day, NewTimeOfDay(10, 0), NewDuration(0, 30))  // 10:00 bis 10:30

	fmt.Println(workshop.Overlaps(call), call.Overlaps(workshop))

	// Output:
	// true true
}

// Endet ein Meeting genau dann, wenn das andere beginnt, überschneiden sie sich nicht.
func ExampleMeeting_Overlaps_adjacent() {
	day := NewDate(26, 11, 2026)
	review := NewMeeting("Review", day, NewTimeOfDay(14, 0), NewDuration(1, 0)) // 14:00 bis 15:00
	retro := NewMeeting("Retro", day, NewTimeOfDay(15, 0), NewDuration(1, 0))   // 15:00 bis 16:00

	fmt.Println(review.Overlaps(retro), retro.Overlaps(review))

	// Output:
	// false false
}

// Zur selben Uhrzeit an verschiedenen Tagen überschneiden sich Meetings nicht.
func ExampleMeeting_Overlaps_otherDay() {
	monday := NewMeeting("Standup", NewDate(30, 11, 2026), NewTimeOfDay(9, 0), NewDuration(0, 15))
	tuesday := NewMeeting("Standup", NewDate(1, 12, 2026), NewTimeOfDay(9, 0), NewDuration(0, 15))

	fmt.Println(monday.Overlaps(tuesday), tuesday.Overlaps(monday))

	// Output:
	// false false
}

func ExampleMeeting_AddParticipant() {
	ada := NewPerson("Ada Lovelace", "ada@example.org")
	alan := NewPerson("Alan Turing", "alan@example.org")
	retro := NewMeeting("Retro", NewDate(26, 11, 2026), NewTimeOfDay(14, 0), NewDuration(1, 30))

	retro.AddParticipant(ada)
	retro.AddParticipant(alan)
	fmt.Println(retro)

	// Output:
	// Retro am 26.11.2026 um 14:00 (1:30 h) mit Ada Lovelace, Alan Turing
}

// Eine Person, die schon teilnimmt, wird nicht noch einmal hinzugefügt.
func ExampleMeeting_AddParticipant_twice() {
	ada := NewPerson("Ada Lovelace", "ada@example.org")
	alan := NewPerson("Alan Turing", "alan@example.org")
	retro := NewMeeting("Retro", NewDate(26, 11, 2026), NewTimeOfDay(14, 0), NewDuration(1, 30), ada)

	retro.AddParticipant(alan)
	retro.AddParticipant(ada)
	fmt.Println(retro.Participants)

	// Output:
	// [Ada Lovelace <ada@example.org> Alan Turing <alan@example.org>]
}
