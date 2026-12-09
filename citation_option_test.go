package irdmtools

import (
	"encoding/json"
	"strings"
	"testing"

	// Caltech Library Packages
	"github.com/caltechlibrary/eprinttools"
)

func crosswalkOptions(t *testing.T, fields string) *Citation {
	t.Helper()
	src := `{"id": "https://thesis.library.caltech.edu/1/", "title": "A Thesis", "thesis_type": "phd"`
	if fields != "" {
		src += `, ` + fields
	}
	src += `}`
	eprint := new(eprinttools.EPrint)
	if err := json.Unmarshal([]byte(src), eprint); err != nil {
		t.Fatalf("decode %s: %v", src, err)
	}
	cite := new(Citation)
	if err := cite.CrosswalkEPrint("thesis.ds", "1", "https://example.org/1", eprint); err != nil {
		t.Fatalf("CrosswalkEPrint: %v", err)
	}
	return cite
}

// A thesis names its option (major) and minor option: the group alumni pages show them.
func TestCrosswalkEPrintKeepsOptionMajorAndMinor(t *testing.T) {
	c := crosswalkOptions(t, `"option_major": {"items": [{"value": "Civil Engineering"}, {"value": "Applied Mechanics"}]}, "option_minor": {"items": [{"value": "Computer Science"}, {}]}`)
	if got := strings.Join(c.OptionMajor, "|"); got != "Civil Engineering|Applied Mechanics" {
		t.Errorf("option_major %q", got)
	}
	if got := strings.Join(c.OptionMinor, "|"); got != "Computer Science" {
		t.Errorf("option_minor %q", got)
	}
}

// EPrints records carry an option id such as "civileng" with no value: keep the id.
// A value is preferred when both are there, and blank items are dropped.
func TestCrosswalkEPrintOptionFallsBackToTheIDAndDropsBlanks(t *testing.T) {
	c := crosswalkOptions(t, `"option_major": {"items": [{"id": "civileng"}, {"id": "mech", "value": "Mechanical Engineering"}, {}]}`)
	if got := strings.Join(c.OptionMajor, "|"); got != "civileng|Mechanical Engineering" {
		t.Errorf("option_major %q", got)
	}
	if c.OptionMinor != nil {
		t.Errorf("option_minor %v", c.OptionMinor)
	}
}

func TestCrosswalkEPrintNoOptionsIsOmittedFromTheJSON(t *testing.T) {
	c := crosswalkOptions(t, "")
	b, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "option_") {
		t.Errorf("%s", b)
	}
	c = crosswalkOptions(t, `"option_major": {"items": [{"value": "Physics"}]}`)
	b, _ = json.Marshal(c)
	if !strings.Contains(string(b), `"option_major":["Physics"]`) || strings.Contains(string(b), "option_minor") {
		t.Errorf("%s", b)
	}
}

// thesis.ds holds each option as a plain string, {"items": ["chemeng"]}: the shape of the real records.
func TestCrosswalkEPrintKeepsOptionsHeldAsPlainStrings(t *testing.T) {
	c := crosswalkOptions(t, `"option_major": {"items": ["chemeng", "chemistry"]}, "option_minor": {"items": ["cs"]}`)
	if got := strings.Join(c.OptionMajor, "|"); got != "chemeng|chemistry" {
		t.Errorf("option_major %q", got)
	}
	if got := strings.Join(c.OptionMinor, "|"); got != "cs" {
		t.Errorf("option_minor %q", got)
	}
}
