**Vorgang:** slice-243

**Fund:** Die Umsetzung las `roots` mit Zeilen aus `n.Content`, während `yaml.v3` einen
Null-Eintrag beim Decodieren in `[]string` still verwirft — die Zeilen verschoben sich gegen die Werte
(Review M-1). `strict` prüfte den Tag `!!bool`, aber ein erzwungener Tag (`!!bool "true"`,
`!!bool yes`) trägt ihn auch (M-2). Beide Male entschied der Decoder vor dem Code, und kein Test
kannte die Form.
