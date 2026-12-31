**Vorgang:** slice-252

**Fund:** Jede Bedingung der Verzeichnis-Beschneidung hatte ihre Mutation, und ein Vergleichstest hielt sie gegen den vollen Durchlauf. Trotzdem
ging ein Treffer still verloren (Review N-1): Der Abgleich nutzte `.*` statt `[^/]*`, und kein Name im Testbaum trug einen Zeilenumbruch,
an dem sich beide unterscheiden.
