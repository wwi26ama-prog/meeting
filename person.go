package meeting

// Diese Datei enthält den Typ `Person` für die Teilnehmenden eines Meetings
// mit seinem Konstruktor und seiner Methode `String`. Sie enthält keine Aufgaben.

import "fmt"

// Person ist eine Person, die an Meetings teilnimmt.
type Person struct {
	Name  string
	Email string
}

// NewPerson liefert die Person mit dem Namen `name` und der E-Mail-Adresse `email`.
func NewPerson(name, email string) Person {
	return Person{Name: name, Email: email}
}

// String liefert den Namen und die E-Mail-Adresse der Person,
// z. B. "Ada Lovelace <ada@example.org>".
func (p Person) String() string {
	return fmt.Sprintf("%s <%s>", p.Name, p.Email)
}
