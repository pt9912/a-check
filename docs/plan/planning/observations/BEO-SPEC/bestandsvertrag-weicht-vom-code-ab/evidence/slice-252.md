**Vorgang:** slice-252

**Fund:** Der Punkt `exclude` im Konfigurationsschema der Spezifikation und das Handbuch sagten ohne Einschränkung zu, ein ausgeschlossener Teilbaum dürfe unlesbar sein. Der Code hielt
das nur im Quelltext-Scan; die Dateisuche von `shapes` und `build_edges` brach dort mit Exit 2 ab.
