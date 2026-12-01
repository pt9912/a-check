**Vorgang:** slice-240
**Fund:** Die Spezifikation sagte für `forbidden-construct` „je Treffer ein Befund“; der Code (`constructsFromSource` mit `dedupeSort`) meldet je Muster und Datei nur die erste Zeile. Wörtlich umgesetzt, hätte sich die heutige `port-impurity`-Ausgabe geändert (Review M-2).
