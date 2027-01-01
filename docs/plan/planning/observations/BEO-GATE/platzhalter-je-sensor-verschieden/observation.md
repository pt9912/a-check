# Zwei Sensoren erkennen eine offene Closure-Notiz an verschiedenen Platzhaltern

**Sub-Area:** Gate-/Werkzeug-Schicht

`verify-risiko-ausgaenge` und `verify-trigger-audit` überspringen einen Slice in Arbeit, wenn seine Closure-Notiz noch leer ist. Jeder sucht dafür einen eigenen
Wortlaut, und die Kopier-Anleitung der Slice-Ziel-Form nennt keinen. Mit einem anderen Platzhalter ist `make verify` während der Arbeit rot.
