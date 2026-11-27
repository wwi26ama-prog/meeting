package meeting

// Diese Datei enthält den Typ `TimeOfDay` für die Uhrzeit, zu der ein Meeting
// beginnt oder endet. Die Aufgaben rechnen eine Dauer zu einer Uhrzeit hinzu
// und vergleichen zwei Uhrzeiten.

import "fmt"

// TimeOfDay ist eine Uhrzeit aus Stunde und Minute.
type TimeOfDay struct {
	Hour   int
	Minute int
}

// Ein Typ nur für die Übung:
// - `TimeOfDay` gibt es nur für die Aufgaben dieser Einheit. An einem kleinen,
//   überschaubaren Typ lässt sich zeigen, wie Structs und ihre Methoden
//   zusammenspielen.
// - In einem echten Programm verwendet man die Typen der Standardbibliothek:
//   `time.Time` für einen Zeitpunkt aus Datum und Uhrzeit und `time.Duration`
//   für eine Dauer. Sie bringen Methoden wie `Add` und `Before` schon mit
//   und berücksichtigen auch Mitternacht, Zeitzonen und die Sommerzeit.
// - Dasselbe gilt für die Typen `Date` und `Duration` dieser Einheit.

// NewTimeOfDay liefert die Uhrzeit mit der Stunde `hour` und der Minute `minute`,
// z. B. `NewTimeOfDay(14, 30)` für 14:30 Uhr.
func NewTimeOfDay(hour, minute int) TimeOfDay {
	return TimeOfDay{Hour: hour, Minute: minute}
}

// String liefert die Uhrzeit im Format "HH:MM", z. B. "09:05".
func (t TimeOfDay) String() string {
	return fmt.Sprintf("%02d:%02d", t.Hour, t.Minute)
}

// Add liefert die Uhrzeit, die um die Dauer `d` nach `t` liegt,
// z. B. 15:30 für 14:00 und 1:30 h oder 10:15 für 9:45 und 0:30 h.
// Die Minute des Ergebnisses liegt immer zwischen `0` und `59`.
// Die Methode geht davon aus, dass das Ergebnis vor Mitternacht liegt.
func (t TimeOfDay) Add(d Duration) TimeOfDay {
	// Hinweis:
	// Rechnen Sie die Uhrzeit und die Dauer jeweils in Minuten um
	// und addieren Sie beide. Aus der Summe erhalten Sie mit `/ 60`
	// die Stunden und mit `% 60` die übrigen Minuten.

	minutes := t.Hour*60 + t.Minute + d.Hours*60 + d.Minutes
	return NewTimeOfDay(minutes/60, minutes%60)
}

// Ein neuer Wert statt einer Änderung:
// - Mit dem Empfänger `(t TimeOfDay)` erhält `Add` eine Kopie der Uhrzeit.
//   Die Methode ändert `t` nicht, sondern liefert eine neue Uhrzeit.
// - Nach `end := start.Add(d)` hat `start` also noch denselben Wert.
//   So arbeitet auch die Methode `Add` des Typs `time.Time`
//   aus der Standardbibliothek.

// Before liefert `true`, wenn die Uhrzeit `t` vor der Uhrzeit `other` liegt,
// z. B. 9:45 vor 10:15. Für zwei gleiche Uhrzeiten liefert sie `false`.
func (t TimeOfDay) Before(other TimeOfDay) bool {
	// Hinweis:
	// Vergleichen Sie zuerst die Stunden. Nur wenn sie gleich sind,
	// entscheiden die Minuten. Alternativ können Sie beide Uhrzeiten
	// in Minuten umrechnen und die Zahlen vergleichen.

	if t.Hour != other.Hour {
		return t.Hour < other.Hour
	}
	return t.Minute < other.Minute
}

// Structs vergleichen:
// - `t == other` ist `true`, wenn alle Felder der beiden Structs gleich sind,
//   hier also Stunde und Minute. Das funktioniert, solange sich alle Felder
//   mit `==` vergleichen lassen, z. B. Zahlen, Strings oder wieder solche Structs.
// - `<` gibt es für Structs nicht: Go weiß nicht, in welcher Reihenfolge
//   die Felder zählen. Deshalb braucht `TimeOfDay` eine eigene Methode `Before`.
