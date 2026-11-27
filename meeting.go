// Package meeting enthält Typen, mit denen sich Meetings beschreiben lassen:
// ein Datum, eine Uhrzeit, eine Dauer, Personen und das Meeting selbst.
package meeting

// Diese Datei enthält den Typ `Meeting`, der die übrigen Typen zusammenfasst.
// Die Aufgaben berechnen das Ende eines Meetings, prüfen, ob sich zwei Meetings
// überschneiden, und fügen Teilnehmende hinzu.

import (
	"fmt"
	"slices"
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
func (m Meeting) End() TimeOfDay {
	// Hinweis:
	// Der Beginn des Meetings ist eine Uhrzeit vom Typ `TimeOfDay`,
	// und für eine Uhrzeit gibt es schon die Methode `Add`.

	return m.Start.Add(m.Duration)
}

// Overlaps liefert `true`, wenn sich die Meetings `m` und `other` überschneiden:
// Sie finden am selben Tag statt, und es gibt eine Zeit, zu der beide laufen.
// Endet ein Meeting genau dann, wenn das andere beginnt, überschneiden sie sich
// nicht. Die Teilnehmenden spielen keine Rolle.
func (m Meeting) Overlaps(other Meeting) bool {
	// Hinweis:
	// Zeichnen Sie die Meetings als Strecken auf einem Zeitstrahl, auch ein
	// Meeting, das ganz in einem anderen liegt. Einfacher als alle Fälle einer
	// Überschneidung sind die Fälle ohne: Wann liegen zwei Meetings am selben
	// Tag nebeneinander? Die Methoden `End` und `Before` helfen beim Vergleich,
	// zwei Daten vergleichen Sie mit `==`.

	return m.Date == other.Date && m.Start.Before(other.End()) && other.Start.Before(m.End())
	// Anmerkung:
	// Zwei Bedingungen genügen:
	// Am selben Tag überschneiden sich zwei Meetings nicht, wenn `m` endet,
	// bevor `other` beginnt, oder umgekehrt, jeweils einschließlich
	// "genau dann". Die Verneinung davon ist: Jedes Meeting beginnt,
	// bevor das andere endet. Das deckt alle Fälle einer Überschneidung ab,
	// auch ein Meeting, das ganz in einem anderen liegt. Weil `Before` für
	// gleiche Uhrzeiten `false` liefert, überschneiden sich zwei Meetings nicht,
	// wenn eines genau dann endet, wenn das andere beginnt.
}

// AddParticipant fügt die Person `p` zu den Teilnehmenden des Meetings hinzu.
// Nimmt sie schon teil, ändert sich nichts.
func (m *Meeting) AddParticipant(p Person) {
	// Hinweis:
	// Mit `append` hängen Sie eine Person an die Liste `m.Participants` an.
	// Zwei Personen sind mit `==` gleich, wenn Name und E-Mail-Adresse gleich sind.
	// Ob die Liste eine Person schon enthält, prüfen Sie mit einer Schleife
	// oder mit der Funktion `slices.Contains` aus der Standardbibliothek.

	if !slices.Contains(m.Participants, p) {
		m.Participants = append(m.Participants, p)
	}
}

// Ein Zeiger als Empfänger:
// - `AddParticipant` ändert das Meeting, für das sie aufgerufen wird.
//   Dafür erhält sie mit `(m *Meeting)` einen Zeiger auf das Meeting.
//   Mit `(m Meeting)` erhielte sie eine Kopie, und die neue Person
//   ginge nach dem Aufruf verloren.
// - Aufgerufen wird sie wie die anderen Methoden, z. B. `retro.AddParticipant(ada)`.
//   Go bildet den Zeiger auf die Variable `retro` selbst.
