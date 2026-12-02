**Stand:** offen (1×)

Unterhalb der Schwelle. Der erste Fall: eine gleichnamige Kotlin-Datei, die das Symbol nicht deklariert — die
Spezifikation und die ADR zur deklarations-bewussten Auflösung führen sie nur als Paketverzeichnis-Evidenz (fail-open,
extern), `strength` im Code als Datei-Evidenz (Stufe 2, fail-closed: Exit 2 bei Zwiespalt über mehrere Wurzeln).
Offen ist, welche Seite gilt; die ADR zur Zielschicht aus der Datei hält sich an den Code und nennt es.
