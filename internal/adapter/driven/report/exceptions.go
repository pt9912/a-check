package report

import (
	"fmt"

	"github.com/pt9912/a-check/internal/hexagon/core"
)

// This file holds what the forms say about exceptions (AC-FA-CONF-004,
// SPEC-CLI-001). Without the block r.Exceptions is nil and every finding open.

// open returns the findings no exception covers; they alone decide the exit code
// and the counts.
func open(r core.Report) []core.Finding {
	out := make([]core.Finding, 0, len(r.Findings))
	for _, f := range r.Findings {
		if f.Exception == "" {
			out = append(out, f)
		}
	}
	return out
}

// coveredBy is the note at a covered finding.
func coveredBy(r core.Report, f core.Finding) string {
	return fmt.Sprintf("gedeckt durch %s bis %s", f.Exception, r.Exceptions.Expires(f.Exception))
}

type jsonExceptions struct {
	Today   string          `json:"today"`
	Entries []jsonException `json:"entries"`
}

type jsonException struct {
	ID         string `json:"id"`
	Rule       string `json:"rule"`
	Scope      string `json:"scope"`
	Symbol     string `json:"symbol"`
	Pattern    string `json:"pattern"`
	Owner      string `json:"owner"`
	Reason     string `json:"reason"`
	ApprovedBy string `json:"approved_by"`
	Expires    string `json:"expires"`
	Ref        string `json:"ref"`
	Status     string `json:"status"`
	Covered    int    `json:"covered"`
}

// jsonExceptionBlock adds the covered findings; the JUnit form has them as test
// cases and shows only today and the entries.
type jsonExceptionBlock struct {
	jsonExceptions
	Covered []jsonCovered `json:"covered"`
}

type jsonCovered struct {
	Exception string `json:"exception"`
	jsonFinding
}

func exceptionEntries(x *core.ExceptionReport) jsonExceptions {
	out := jsonExceptions{Today: x.Today}
	for _, e := range x.Entries {
		out.Entries = append(out.Entries, jsonException{ID: e.ID, Rule: e.Rule, Scope: e.Scope, Symbol: e.Symbol, Pattern: e.Pattern,
			Owner: e.Owner, Reason: e.Reason, ApprovedBy: e.ApprovedBy, Expires: e.Expires, Ref: e.Ref, Status: e.Status, Covered: e.Covered})
	}
	return out
}

func exceptionBlock(r core.Report) *jsonExceptionBlock {
	if r.Exceptions == nil {
		return nil
	}
	b := &jsonExceptionBlock{jsonExceptions: exceptionEntries(r.Exceptions), Covered: []jsonCovered{}}
	for _, f := range r.Findings {
		if f.Exception != "" {
			b.Covered = append(b.Covered, jsonCovered{f.Exception, jsonFindingOf(f)})
		}
	}
	return b
}
