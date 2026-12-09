package irdmtools

import (
	"encoding/json"
	"testing"

	// Caltech Library Packages
	"github.com/caltechlibrary/eprinttools"
)

// crosswalkLocalGroups runs CrosswalkEPrint on an EPrint-shaped record with the
// given local_group and divisions JSON (the shape of authors.ds, data.ds and
// thesis.ds records) and returns the citation's local groups.
func crosswalkLocalGroups(t *testing.T, localGroup, divisions string) []*CitationAgent {
	t.Helper()
	src := `{"id": "https://authors.library.caltech.edu/records/abc12-def34", "title": "A Title"`
	if localGroup != "" {
		src += `, "local_group": ` + localGroup
	}
	if divisions != "" {
		src += `, "divisions": ` + divisions
	}
	src += `}`
	eprint := new(eprinttools.EPrint)
	if err := json.Unmarshal([]byte(src), eprint); err != nil {
		t.Fatalf("decode %s: %v", src, err)
	}
	cite := new(Citation)
	if err := cite.CrosswalkEPrint("authors.ds", "abc12-def34", "https://example.org/abc12-def34", eprint); err != nil {
		t.Fatalf("CrosswalkEPrint: %v", err)
	}
	return cite.LocalGroup
}

// Records from RDM (authors.ds, data.ds) name a group by its id alone. The
// citation must keep that id, because the group pages are built from it.
func TestCrosswalkEPrintKeepsTheClgidOfALocalGroup(t *testing.T) {
	got := crosswalkLocalGroups(t, `{"items": [{"id": "CMS@Caltech"}, {"id": "Physics-Department"}]}`, "")
	if len(got) != 2 {
		t.Fatalf("got %d local groups, want 2: %+v", len(got), got)
	}
	if got[0].CLgid != "CMS@Caltech" || got[1].CLgid != "Physics-Department" {
		t.Errorf("clgids %q and %q", got[0].CLgid, got[1].CLgid)
	}
	if got[0].Literal != "" {
		t.Errorf("a group with no name has no literal, got %q", got[0].Literal)
	}
}

func TestCrosswalkEPrintKeepsIDAndNameOfALocalGroup(t *testing.T) {
	got := crosswalkLocalGroups(t, `{"items": [{"id": "COVID-19", "value": "COVID-19 Research"}]}`, "")
	if len(got) != 1 || got[0].CLgid != "COVID-19" || got[0].Literal != "COVID-19 Research" {
		t.Errorf("got %+v", got)
	}
}

// Theses (from EPrints) name a group by its name only, as before.
func TestCrosswalkEPrintKeepsTheNameOfAThesisLocalGroup(t *testing.T) {
	got := crosswalkLocalGroups(t, `{"items": [{"value": "Dynamics Laboratory"}]}`, "")
	if len(got) != 1 || got[0].Literal != "Dynamics Laboratory" || got[0].CLgid != "" {
		t.Errorf("got %+v", got)
	}
}

func TestCrosswalkEPrintSkipsALocalGroupWithNeitherIDNorName(t *testing.T) {
	got := crosswalkLocalGroups(t, `{"items": [{}, {"id": "", "value": ""}, {"id": "Real-Group"}]}`, "")
	if len(got) != 1 || got[0].CLgid != "Real-Group" {
		t.Errorf("got %+v", got)
	}
}

func TestCrosswalkEPrintDivisionsStayLiteral(t *testing.T) {
	got := crosswalkLocalGroups(t, `{"items": [{"id": "Lab-A"}]}`, `{"items": [{"value": "div_eng"}]}`)
	if len(got) != 2 || got[0].CLgid != "Lab-A" || got[1].Literal != "div_eng" || got[1].CLgid != "" {
		t.Errorf("got %+v", got)
	}
}

func TestCrosswalkEPrintWithNoLocalGroupHasNone(t *testing.T) {
	if got := crosswalkLocalGroups(t, "", ""); len(got) != 0 {
		t.Errorf("got %+v", got)
	}
}
