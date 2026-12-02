# Eine Zeile der Testtabelle wird still von der Vertragstabelle abgesetzt

**Sub-Area:** Spec-Straten

Die Testtabelle ist aus der Beispieltabelle der ADR abgeleitet. Passt ein gemessener Wert nicht zur Spalte der ADR,
wird die Erwartung im Test geändert, die ADR aber nicht — und die ADR nennt die Spalte „gemessen“. Der Fehler sitzt dann im Vertrag,
den Test und Code stützen.
