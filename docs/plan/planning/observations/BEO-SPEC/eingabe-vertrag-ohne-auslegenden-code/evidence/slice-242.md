**Vorgang:** slice-242

**Fund:** `root-unmatched` verglich den `roots`-Eintrag nach dem Abschneiden von `/` als Präfix;
die Auflösung normalisiert ihn mit `path.Clean` (`./src/…` löst heute auf und wäre ein Befund
geworden). Lastenheft und ADR begründeten den Schalter mit „jeder Import dorthin bleibt extern“ —
das gilt nur bei mehreren Wurzeln; eine einzige löst über die Schicht-Globs auch ohne Datei darunter
auf. Gefunden hat es der unabhängige Review (F-1, F-2), gemessen mit `a-check:dev`.
