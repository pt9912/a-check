**Vorgang:** slice-248

**Fund:** [SPEC-RULE-001](../../../../../../../spec/spezifikation.md#spec-rule-001--regel-auswertung) sagte „bei `composition_root: forbid` mit dem Zusatz ` (composition_root: forbid)`“. Der
Code (`constructFindings`) setzt ihn, wenn die **Datei** unter `composition_root` liegt, nicht schon, wenn der
**Eintrag** `forbid` trägt; der Zonen-Trenner `|` stand nirgends (Review F-1). Der Satz war aus dem Gedächtnis
verkürzt, obwohl der Code gelesen war. Fünfter Beleg.
