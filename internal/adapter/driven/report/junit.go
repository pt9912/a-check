package report

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"strings"

	"github.com/pt9912/a-check/internal/hexagon/core"
)

// reportJUnit writes the JUnit form (SPEC-CLI-001): the passed test case Scan
// with the checked amount and the notices, then one test case per
// finding, failed for an open and skipped for a covered one. The case name carries the message, because a reader may drop a second
// case of the same name.
func (a Adapter) reportJUnit(r core.Report) {
	counts := fmt.Sprintf(`name="a-check" tests="%d" failures="%d"`, len(r.Findings)+1, len(open(r)))
	if r.Exceptions != nil {
		counts += fmt.Sprintf(` skipped="%d"`, len(r.Findings)-len(open(r)))
	}
	writef(a.out, "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<testsuites %s>\n  <testsuite %s>\n", counts, counts)
	writef(a.out, "    <testcase classname=\"a-check\" name=\"Scan\">\n      <system-out>%s</system-out>\n    </testcase>\n", xmlText(scanLines(r)))
	for _, f := range r.Findings {
		suffix := suffix(r, f)
		writef(a.out, "    <testcase classname=\"%s\" name=\"%s\" file=\"%s\">\n",
			xmlAttr("a-check."+f.Rule), xmlAttr(fmt.Sprintf("%s:%d: %s%s", f.Path, f.Line, f.Msg, suffix)), xmlAttr(f.Path))
		if f.Exception != "" {
			writef(a.out, "      <skipped message=\"%s\"/>\n    </testcase>\n", xmlAttr(coveredBy(r, f)))
			continue
		}
		writef(a.out, "      <failure type=\"%s\" message=\"%s\">%s</failure>\n    </testcase>\n",
			xmlAttr(f.Rule), xmlAttr(f.Msg), xmlText(findingLine(r, f)))
	}
	writef(a.out, "  </testsuite>\n</testsuites>\n")
}

// scanLines is the system-out text: one compact JSON object per line, first the
// checked amount, then each notice, last the exceptions if configured.
func scanLines(r core.Report) string {
	var b strings.Builder
	b.WriteString(encode(struct {
		Scanned jsonScanned `json:"scanned"`
	}{jsonScanned(r.Scanned)}, ""))
	for _, n := range jsonNotices(r.Notices) {
		b.WriteString(encode(n, ""))
	}
	if r.Exceptions != nil {
		b.WriteString(encode(struct {
			Exceptions jsonExceptions `json:"exceptions"`
		}{exceptionEntries(r.Exceptions)}, ""))
	}
	return b.String()
}

// xmlAttr escapes s for a quoted attribute: tab, line feed and carriage return
// become character references, a character XML 1.0 does not allow and a byte
// that is no valid UTF-8 become U+FFFD.
func xmlAttr(s string) string {
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(s)) // a bytes.Buffer returns no write error
	return b.String()
}

// xmlText escapes s for element content, where line feed, tab and quotes stand
// as they are.
func xmlText(s string) string {
	return strings.NewReplacer("&#xA;", "\n", "&#x9;", "\t", "&#34;", `"`, "&#39;", "'").Replace(xmlAttr(s))
}
