**Vorgang:** slice-245
**Fund:** `TestExceptions_Limits` sagte „ein Zyklus, der wächst“, geprüft war nur, dass `web` irgendwo in der Ausgabe steht (Review F-6). Beim Beheben zeigte sich die
Ursache: Die Fixture vergrößerte den Zyklus nicht. Für `web` fehlte die Auflösungswurzel, der Import blieb ohne Schicht.
