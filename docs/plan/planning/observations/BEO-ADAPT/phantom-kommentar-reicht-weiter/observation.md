# Ein Phantom-Kommentar reicht in Kotlin und Rust weiter als zuvor

**Sub-Area:** Adapter

Ein `/*` in einer Zeichenkette, die der Kommentar-Strip nicht erkennt, gilt als Kommentaranfang. Gleicht ein überzähliges `*/` weiter unten die Zählung aus,
liest a-check den Text bis dorthin nicht und sagt es nicht.
