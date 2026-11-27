package meeting

// Diese Datei enthält den Typ `Date` für ein Datum mit seinem Konstruktor
// und seiner Methode `String`. Sie enthält keine Aufgaben.

import "fmt"

// Date ist ein Datum aus Tag, Monat und Jahr.
type Date struct {
	Day   int
	Month int
	Year  int
}

// NewDate liefert das Datum mit dem Tag `day`, dem Monat `month`
// und dem Jahr `year`, z. B. `NewDate(26, 11, 2026)` für den 26. November 2026.
// Ob es das Datum gibt, prüft die Funktion nicht.
func NewDate(day, month, year int) Date {
	return Date{Day: day, Month: month, Year: year}
}

// Ein Konstruktor:
// - Go hat keine Konstruktoren wie andere Sprachen. Üblich ist eine Funktion
//   `New...`, die einen fertigen Wert liefert, hier `NewDate`.
// - `Date{Day: day, Month: month, Year: year}` erzeugt den Wert und nennt dabei
//   die Felder. Ein Feld, das nicht genannt wird, erhält seinen Nullwert,
//   z. B. `0` für `int` oder `""` für `string`.
// - Die Felder sind exportiert (groß geschrieben). Ein `Date` lässt sich deshalb
//   auch ohne `NewDate` erzeugen. Der Konstruktor macht den Aufruf kürzer.

// String liefert das Datum im Format "TT.MM.JJJJ", z. B. "26.11.2026".
func (d Date) String() string {
	return fmt.Sprintf("%02d.%02d.%04d", d.Day, d.Month, d.Year)
}

// Die Methode `String`:
// - `fmt.Println` und `%v` in `fmt.Printf` rufen die Methode `String` selbst auf,
//   wenn ein Typ eine hat. `fmt.Println(NewDate(1, 12, 2026))` gibt deshalb
//   `01.12.2026` aus und nicht `{1 12 2026}`.
// - `%02d` gibt eine Zahl mit mindestens zwei Stellen aus
//   und füllt vorne mit Nullen auf, z. B. `01`.
