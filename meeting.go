// Package meeting enthält Typen, mit denen sich Meetings beschreiben lassen:
// ein Datum, eine Uhrzeit, eine Dauer, Personen und das Meeting selbst.
package meeting

// Diese Datei enthält den Typ `Meeting`, der die übrigen Typen zusammenfasst.
// Die Aufgaben berechnen das Ende eines Meetings, prüfen, ob sich zwei Meetings
// überschneiden, und fügen Teilnehmende hinzu.

import (
	"fmt"
	"strings"
)

// Meeting ist ein Termin zu einem Thema an einem Tag,
// mit Beginn, Dauer und Teilnehmenden.
type Meeting struct {
	Topic        string
	Date         Date
	Start        TimeOfDay
	Duration     Duration
	Participants []Person
}

// Structs in Structs:
// - Die Felder eines Structs können selbst Structs sein: `Date`, `Start`
//   und `Duration` sind Werte der Typen aus den anderen Dateien,
//   `Participants` ist eine Liste von Werten des Typs `Person`.
// - Auf deren Felder und Methoden greift man mit mehreren Punkten zu,
//   z. B. `m.Start.Hour` für die Stunde, zu der das Meeting `m` beginnt,
//   oder `m.Start.Before(...)`.
// - Ein `Meeting` lässt sich nicht mit `==` vergleichen, weil es eine Liste
//   enthält, und Listen lassen sich nicht mit `==` vergleichen.
//   Seine Felder `Date`, `Start` und `Duration` aber schon.

// NewMeeting liefert ein Meeting zum Thema `topic` am Datum `date`,
// das zur Uhrzeit `start` beginnt und `duration` dauert.
// Nach diesen Parametern folgen die Teilnehmenden, beliebig viele oder keine.
func NewMeeting(topic string, date Date, start TimeOfDay, duration Duration, participants ...Person) Meeting {
	return Meeting{
		Topic:        topic,
		Date:         date,
		Start:        start,
		Duration:     duration,
		Participants: participants,
	}
}

// Beliebig viele Argumente:
// - Die drei Punkte in `participants ...Person` erlauben am Ende des Aufrufs
//   beliebig viele Argumente vom Typ `Person`, auch keines, z. B.
//   `NewMeeting("Retro", date, start, duration, ada, alan)` oder
//   `NewMeeting("Retro", date, start, duration)`.
// - In der Funktion ist `participants` eine Liste vom Typ `[]Person`.

// String liefert das Meeting als eine Zeile, z. B.
// "Retro am 26.11.2026 um 14:00 (1:30 h) mit Ada Lovelace, Alan Turing".
// Ohne Teilnehmende fehlt der Teil ab "mit".
func (m Meeting) String() string {
	text := fmt.Sprintf("%s am %v um %v (%v)", m.Topic, m.Date, m.Start, m.Duration)
	if len(m.Participants) == 0 {
		return text
	}
	names := []string{}
	for _, p := range m.Participants {
		names = append(names, p.Name)
	}
	return text + " mit " + strings.Join(names, ", ")
	// Die Methoden `String` der Felder:
	// - `%v` ruft für `m.Date`, `m.Start` und `m.Duration` deren Methode `String` auf.
	//   Jeder Typ ist so selbst dafür zuständig, wie er als Text aussieht.
	// - Von den Personen erscheint hier nur der Name, deshalb liest die Schleife
	//   das Feld `Name` jeder Person, statt `String` zu verwenden.
}

// End liefert die Uhrzeit, zu der das Meeting endet,
// z. B. 15:30 für ein Meeting, das um 14:00 beginnt und 1:30 h dauert.
//
// TODO
func (m Meeting) End() TimeOfDay {
	return TimeOfDay{}
}

// Overlaps liefert `true`, wenn sich die Meetings `m` und `other` überschneiden:
// Sie finden am selben Tag statt, und es gibt eine Zeit, zu der beide laufen.
// Endet ein Meeting genau dann, wenn das andere beginnt, überschneiden sie sich
// nicht. Die Teilnehmenden spielen keine Rolle.
//
// TODO
func (m Meeting) Overlaps(other Meeting) bool {
	return false
}

// AddParticipant fügt die Person `p` zu den Teilnehmenden des Meetings hinzu.
// Nimmt sie schon teil, ändert sich nichts.
//
// TODO
func (m *Meeting) AddParticipant(p Person) {
}

// Ein Zeiger als Empfänger:
// - `AddParticipant` ändert das Meeting, für das sie aufgerufen wird.
//   Dafür erhält sie mit `(m *Meeting)` einen Zeiger auf das Meeting.
//   Mit `(m Meeting)` erhielte sie eine Kopie, und die neue Person
//   ginge nach dem Aufruf verloren.
// - Aufgerufen wird sie wie die anderen Methoden, z. B. `retro.AddParticipant(ada)`.
//   Go bildet den Zeiger auf die Variable `retro` selbst.
