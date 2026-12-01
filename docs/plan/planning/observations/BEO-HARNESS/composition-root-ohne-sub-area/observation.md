# Die Composition Root hat keine Sub-Area

**Sub-Area:** Harness-Einstieg

Die Modus-Deklaration in `harness/conventions.md` führt `internal/hexagon/` und `internal/adapter/`,
aber nicht `internal/cli/` (und `cmd/`). Ein Slice, der dort ändert, kann die Sub-Area-Wahl seines
§8 nicht vollständig treffen und lässt die Stelle aus.
