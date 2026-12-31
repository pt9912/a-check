package config

import (
	"fmt"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/pt9912/a-check/internal/hexagon/core"
)

// DayLayout is the form of expires and of --today: YYYY-MM-DD.
const DayLayout = "2006-01-02"

const exceptionKeys = "{id, rule, scope, symbol, pattern, owner, reason, approved_by, expires, ref}"

// decodeExceptions reads exceptions (AC-FA-CONF-004, ADR-0056): a non-empty list
// of objects; rule, scope and the ids are checked in the core.
func decodeExceptions(m *core.Model, n yaml.Node, path string) error {
	if n.Kind == 0 {
		return nil
	}
	if n.Kind != yaml.SequenceNode || len(n.Content) == 0 {
		return fmt.Errorf("%s: exceptions: erwartet eine nicht leere Liste von %s", path, exceptionKeys)
	}
	var entries []core.Exception
	for i, c := range n.Content {
		e, err := decodeException(c)
		if err != nil {
			return fmt.Errorf("%s: exceptions[%d]: %w", path, i, err)
		}
		entries = append(entries, e)
	}
	if err := core.CheckExceptions(entries); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	m.Exceptions = entries
	return nil
}

// decodeException decodes one entry strictly by hand, like decodeRuleID.
func decodeException(c *yaml.Node) (core.Exception, error) {
	if c.Kind != yaml.MappingNode {
		return core.Exception{}, fmt.Errorf("erwartet ein Objekt %s", exceptionKeys)
	}
	e := core.Exception{Line: c.Line}
	fields := map[string]*string{"id": &e.ID, "rule": &e.Rule, "scope": &e.Scope, "symbol": &e.Symbol, "pattern": &e.Pattern,
		"owner": &e.Owner, "reason": &e.Reason, "approved_by": &e.ApprovedBy, "expires": &e.Expires, "ref": &e.Ref}
	for i := 0; i+1 < len(c.Content); i += 2 {
		k, v := c.Content[i].Value, c.Content[i+1]
		dst, known := fields[k]
		switch {
		case !known:
			return e, fmt.Errorf("unbekannter Schlüssel %q", k)
		case *dst != "":
			return e, fmt.Errorf("doppelter Schlüssel %q", k)
		}
		val, err := exceptionValue(k, v)
		if err != nil {
			return e, err
		}
		*dst = val
	}
	for _, k := range []string{"id", "rule", "scope", "owner", "reason", "approved_by", "expires"} {
		if *fields[k] == "" {
			return e, fmt.Errorf("%s fehlt", k)
		}
	}
	e.Scope = strings.TrimPrefix(e.Scope, "./")
	for _, s := range []*string{&e.Owner, &e.Reason, &e.ApprovedBy, &e.Ref} {
		*s = strings.Join(strings.Fields(*s), " ")
	}
	return e, nil
}

// exceptionValue reads one value: id in its own form, expires as a calendar day
// (the decoder tags an unquoted day !!timestamp and an impossible one !!str),
// the other keys as a string that is not only white space.
func exceptionValue(key string, v *yaml.Node) (string, error) {
	switch {
	case key == "id":
		return idValue(v)
	case v.Kind == yaml.AliasNode:
		return "", fmt.Errorf("%s: der YAML-Alias *%s zählt nicht als Wert, den Wert ausschreiben", key, v.Value)
	case key == "expires":
		if v.Kind != yaml.ScalarNode || (v.Tag != "!!timestamp" && v.Tag != "!!str") || !ValidDay(v.Value) {
			return "", fmt.Errorf("expires %q ist kein Kalendertag der Form JJJJ-MM-TT", v.Value)
		}
	case v.Kind != yaml.ScalarNode || v.Tag != "!!str" || strings.TrimSpace(v.Value) == "":
		return "", fmt.Errorf("%s muss ein nicht leerer String sein", key)
	}
	return v.Value, nil
}

// ValidDay reports whether s is an existing calendar day in the form YYYY-MM-DD.
func ValidDay(s string) bool {
	_, err := time.Parse(DayLayout, s)
	return err == nil
}
