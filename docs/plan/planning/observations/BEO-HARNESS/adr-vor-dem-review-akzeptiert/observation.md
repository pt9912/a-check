# Eine ADR wird vor dem Review `Accepted` gesetzt und danach überarbeitet

**Sub-Area:** Harness-Einstieg

Ein Spec-Slice legt die ADR im ersten Commit gleich als `Accepted` an; der unabhängige Review findet
danach Fehler, und die Korrektur überschreibt eine angenommene ADR. Solange nichts gepusht ist, bleibt
`make doc-immutable` über die Range grün (die Datei existiert an der Basis nicht) — die Hard Rule
`AGENTS.md` §3.5 ist trotzdem gebrochen, und die Wahl steht zwischen einer Folge-ADR für ungelieferte
Arbeit und dem Bruch.
