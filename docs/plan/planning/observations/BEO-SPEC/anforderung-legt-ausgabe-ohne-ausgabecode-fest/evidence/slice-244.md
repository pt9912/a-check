**Vorgang:** slice-244

**Fund:** Der Entwurf zu [AC-FA-CONF-004](../../../../../../../spec/lastenheft.md#ac-fa-conf-004) bestimmte die Deckung je Befund „nach
Auswertung aller Regeln“. Die Entdoppelung läuft aber **innerhalb** der Auswertung (`dedupeFindings` in `EvaluateBuild`): Von zwei
Verstößen auf einer Zeile blieb nur einer, und seine Ausnahme hätte den anderen mitgedeckt (Review F-1). Die Tabelle der ADR nannte die
Entdoppelung nicht. Siebter Beleg.
