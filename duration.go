package meeting

// Diese Datei enthält den Typ `Duration` für die Dauer eines Meetings
// mit seinem Konstruktor und seiner Methode `String`. Sie enthält keine Aufgaben.

import "fmt"

// Duration ist eine Dauer in Stunden und Minuten.
type Duration struct {
	Hours   int
	Minutes int
}

// NewDuration liefert die Dauer von `hours` Stunden und `minutes` Minuten,
// z. B. `NewDuration(1, 30)` für anderthalb Stunden.
func NewDuration(hours, minutes int) Duration {
	return Duration{Hours: hours, Minutes: minutes}
}

// String liefert die Dauer im Format "H:MM h", z. B. "1:30 h".
func (d Duration) String() string {
	return fmt.Sprintf("%d:%02d h", d.Hours, d.Minutes)
}
