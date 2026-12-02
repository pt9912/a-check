# Ein Bestandsvertrag beschreibt ein Verhalten anders, als der Code es führt

**Sub-Area:** Spec-Straten

Ein neuer Vertrag baut auf einer Aussage des Bestands auf (Spezifikation oder ADR) und verweist für sie auf ihn.
Beim Lesen gegen den erzeugenden Code zeigt sich, dass Bestandsvertrag und Code nicht dasselbe sagen — etwa eine
Evidenzstufe, die der Vertrag als fail-open führt und der Code als fail-closed. Der neue Vertrag kann sich dann nicht
einfach auf „wie im Bestand“ stützen; er muss wählen, und welche Seite gilt, ist eine eigene Entscheidung.
