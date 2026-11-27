# Meetings

Ein Meeting hat ein Thema, findet an einem Datum statt, beginnt zu einer
Uhrzeit, dauert eine gewisse Zeit und hat Teilnehmende. Jede dieser Angaben
ist hier ein eigener Typ, und das Struct `Meeting` fasst sie zusammen.

In dieser Einheit bekommen die Structs Methoden, mit denen ein Programm
prüfen kann, ob sich zwei Meetings überschneiden.

```mermaid
classDiagram
    class Meeting {
        + Topic: string
        + String() string
        + End() TimeOfDay
        + Overlaps(other Meeting) bool
        + AddParticipant(p Person)
    }

    class Date {
        + Day: int
        + Month: int
        + Year: int
        + String() string
    }

    class TimeOfDay {
        + Hour: int
        + Minute: int
        + String() string
        + Add(d Duration) TimeOfDay
        + Before(other TimeOfDay) bool
    }

    class Duration {
        + Hours: int
        + Minutes: int
        + String() string
    }

    class Person {
        + Name: string
        + Email: string
        + String() string
    }

    Meeting *-- Date : Date
    Meeting *-- TimeOfDay : Start
    Meeting *-- Duration : Duration
    Meeting *-- "n" Person : Participants
```

Felder, deren Typ selbst im Diagramm steht, stehen nicht im Kasten,
sondern am Pfeil mit dem Namen des Felds, z. B. `Start` für das Feld
vom Typ `TimeOfDay`.

Der ausgefüllte Rhombus bedeutet, dass die Beziehung eine _Komposition_ ist:
Die Werte in den Feldern `Date`, `Start`, `Duration` und `Participants`
sind Teile des Meetings und existieren nur mit ihm. Jedes Meeting hat
eigene Kopien seiner Teile, auch von den Personen.
Das `n` steht für die Liste `Participants` mit beliebig vielen Personen.

## Aufbau

- Das Paket `meeting` im Verzeichnis dieser Einheit enthält einen Typ pro Datei:
  [`date.go`](date.go), [`time_of_day.go`](time_of_day.go), [`duration.go`](duration.go),
  [`person.go`](person.go) und [`meeting.go`](meeting.go).
- [`cmd/planner`](cmd/planner): ein Programm, das die Meetings einer Woche
  ausgibt und zeigt, welche sich überschneiden.

## Aufgaben

Die Typen, die Konstruktoren `New...` und die Methoden `String` sind vorgegeben.
Für jede weitere Methode sind Name, Parameter und eine Beschreibung im Kommentar
vorgegeben, die erwarteten Ergebnisse stehen in den Tests.
Zu schreiben ist jeweils der Rumpf der Methode.
Empfohlene Reihenfolge:

1. [`time_of_day.go`](time_of_day.go): `Add` rechnet eine Dauer zu einer Uhrzeit hinzu,
   `Before` vergleicht zwei Uhrzeiten.
2. [`meeting.go`](meeting.go): `End` berechnet das Ende eines Meetings,
   `Overlaps` prüft, ob sich zwei Meetings überschneiden.
3. [`meeting.go`](meeting.go): `AddParticipant` fügt eine Person
   zu einem Meeting hinzu.

Die Tests späterer Aufgaben schlagen fehl, bis die früheren gelöst sind:
`End` verwendet `Add`, und `Overlaps` verwendet `End` und `Before`.
Einzelne Tests lassen sich gezielt ausführen,
z. B. mit `go test . -run ExampleMeeting_Overlaps`.

## Hinweise

- Was an den Structs neu ist, erläutern die Kommentare im Quelltext:
  Konstruktoren in `date.go`, Structs vergleichen und neue Werte statt
  Änderungen in `time_of_day.go`, Structs in Structs, beliebig viele Argumente
  und Zeiger als Empfänger in `meeting.go`.
- Alle Meetings enden am selben Tag, vor Mitternacht.
  Die Methoden müssen keine Meetings über Mitternacht berücksichtigen.
- Endet ein Meeting genau dann, wenn ein anderes beginnt, überschneiden
  sie sich nicht. Zwei Meetings hintereinander sind also kein Problem.
- `TimeOfDay`, `Date` und `Duration` gibt es nur für die Übung.
  In einem echten Programm verwendet man die Typen `time.Time` und
  `time.Duration` aus der Standardbibliothek (siehe die Erweiterungen).

## Erweiterungen

- **Konflikte für Personen:** Eine Überschneidung stört nur, wenn jemand
  an beiden Meetings teilnimmt. Eine Methode `Conflicts(other Meeting) []Person`
  liefert die Personen, die an beiden Meetings teilnehmen, falls diese sich
  überschneiden. Im Programm `cmd/planner` überschneiden sich Planung und
  Kundentermin, haben aber niemanden gemeinsam.
- **Geteilte Personen:** Jedes Meeting speichert Kopien seiner Teilnehmenden.
  Was passiert, wenn Ada ihre E-Mail-Adresse ändert? Wie ließe sich das
  mit Zeigern lösen (`[]*Person`), und was prüft `==` dann in `AddParticipant`?
- **Verschieben:** Eine Methode `Postpone(d Duration)` verschiebt ein Meeting
  um eine Dauer nach hinten. Braucht sie einen Zeiger als Empfänger?
- **Über Mitternacht:** Was müsste sich an `Add`, `End` und `Overlaps` ändern,
  damit ein Meeting z. B. um 23:00 beginnen und zwei Stunden dauern kann?
- **Das Paket `time`:** Die Standardbibliothek hat die Typen `time.Time`
  und `time.Duration` mit Methoden wie `Add` und `Before`.
  Wie sähe `Meeting` damit aus?

## Ausführen

Im Verzeichnis dieser Einheit (dort, wo die Datei `go.mod` liegt):

- `go test ./...`: führt alle Tests aus.
- `go run ./cmd/planner`: gibt die Meetings einer Woche
  und ihre Überschneidungen aus.

Beim Lösen der Aufgaben helfen die Tests. Das Programm liefert
sinnvolle Ergebnisse erst, wenn alle Aufgaben gelöst sind.
