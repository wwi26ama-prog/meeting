// Das Programm planner gibt die Meetings einer Woche aus
// und zeigt, welche davon sich überschneiden.
package main

// Dieses Programm verwendet die Typen und Methoden des Pakets `meeting`.
// Es enthält keine Aufgaben und funktioniert erst, wenn die Aufgaben
// im Paket gelöst sind.

import (
	"fmt"

	"meeting"
)

func main() {
	ada := meeting.NewPerson("Ada Lovelace", "ada@example.org")
	alan := meeting.NewPerson("Alan Turing", "alan@example.org")
	grace := meeting.NewPerson("Grace Hopper", "grace@example.org")

	monday := meeting.NewDate(30, 11, 2026)
	tuesday := meeting.NewDate(1, 12, 2026)

	meetings := []meeting.Meeting{
		meeting.NewMeeting("Standup", monday, meeting.NewTimeOfDay(9, 0), meeting.NewDuration(0, 15), ada, alan, grace),
		meeting.NewMeeting("Planung", monday, meeting.NewTimeOfDay(10, 0), meeting.NewDuration(1, 30), ada, grace),
		meeting.NewMeeting("Kundentermin", monday, meeting.NewTimeOfDay(11, 0), meeting.NewDuration(1, 0), alan),
		meeting.NewMeeting("Standup", tuesday, meeting.NewTimeOfDay(9, 0), meeting.NewDuration(0, 15), ada, alan, grace),
		meeting.NewMeeting("Review", tuesday, meeting.NewTimeOfDay(14, 0), meeting.NewDuration(1, 0), ada, alan),
		meeting.NewMeeting("Retro", tuesday, meeting.NewTimeOfDay(15, 0), meeting.NewDuration(1, 0), ada, alan),
	}
	printSchedule(meetings)
}

// printSchedule gibt die Meetings `meetings` aus und danach jedes Paar
// von Meetings, die sich überschneiden.
func printSchedule(meetings []meeting.Meeting) {
	fmt.Println("Meetings:")
	for _, m := range meetings {
		fmt.Printf("- %v\n", m)
	}

	fmt.Println()
	fmt.Println("Überschneidungen:")
	found := false
	for i := range meetings {
		for j := i + 1; j < len(meetings); j++ {
			first, second := meetings[i], meetings[j]
			if first.Overlaps(second) {
				fmt.Printf("- am %v: %s (%v bis %v) und %s (%v bis %v)\n", first.Date,
					first.Topic, first.Start, first.End(), second.Topic, second.Start, second.End())
				found = true
			}
		}
	}
	if !found {
		fmt.Println("- keine")
	}
	// Jedes Paar einmal:
	// - Die innere Schleife beginnt bei `i + 1`. So wird jedes Paar von Meetings
	//   genau einmal geprüft, und kein Meeting wird mit sich selbst verglichen.
	// - `first` und `second` sind Kopien der beiden Meetings aus der Liste.
	//   Das genügt, weil die Schleife die Meetings nur liest.
}
