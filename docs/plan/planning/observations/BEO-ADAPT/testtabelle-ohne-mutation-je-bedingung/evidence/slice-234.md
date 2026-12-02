**Vorgang:** slice-234

**Fund:** Die Beispieltabelle von [ADR-0053](../../../../../adr/0053-constructs-zeichenketten-ausblenden.md) nannte drei reale Konsumenten-Zeilen für `${'$'}`, `\$` und
`\"` in Go, deren Ergebnis von der geprüften Bedingung nicht abhing — keine enthielt das Muster an der
Stelle, die eine falsche Lesart freilegen würde. Keine Mutation der Bedingung hätte die daraus
gemachte Testtabelle rot gemacht (Delta-Review N-2). Dieselbe Klasse wie in slice-237/238, eine Stufe
früher: an der Beispieltabelle der ADR statt an der Testtabelle des Codes.
