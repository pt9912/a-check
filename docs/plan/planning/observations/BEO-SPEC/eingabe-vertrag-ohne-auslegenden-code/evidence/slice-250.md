**Vorgang:** slice-250
**Fund:** Das Boundary-Kriterium von [AC-FA-CLI-004](../../../../../../../spec/lastenheft.md#ac-fa-cli-004) legte die ungültige `.a-check.yml` ins Arbeitsverzeichnis; der Code liest sie aus der Scan-Wurzel `/src`. Der danach geschriebene Test prüfte den falschen Ort, und eine Mutation, die `/src/.a-check.yml` lädt, blieb grün (Review F-1).
