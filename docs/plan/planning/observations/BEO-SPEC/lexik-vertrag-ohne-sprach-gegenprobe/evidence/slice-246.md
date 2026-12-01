**Vorgang:** slice-246
**Fund:** Die Grammatik der Build-Kanten war aus dem Issue und zwei Konsumenten geschrieben, nicht gegen die Gradle-Kotlin-DSL: `$name` als Vorlage fehlte (der shapes-Lexer kennt nur `${…}`), `buildscript { dependencies { classpath(…) } }` und `subprojects { … }` wären als Modulkanten gelesen worden, `project()` ohne Argument war ungeklärt (F-8, F-9, N-4).
