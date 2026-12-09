package irdmtools

import (
	"encoding/json"
	"testing"

	// Caltech Library Packages
	"github.com/caltechlibrary/eprinttools"
)

// A CaltechDATA record (data.ds) carries an ORCID on a creator with no clpid.
// The citation's author must keep it.
func TestCrosswalkEPrintKeepsTheORCIDOfACreator(t *testing.T) {
	src := `{"id": "https://data.caltech.edu/records/abc12-def34", "title": "A Title",
	  "creators": {"items": [
	    {"name": {"family": "Polski", "given": "Robert"}, "orcid": "0000-0003-0887-8099"},
	    {"name": {"family": "Hucka", "given": "Michael"}, "id": "Hucka-M", "orcid": "0000-0001-9105-5960"},
	    {"name": {"family": "Nobody", "given": "Nora"}}
	  ]}}`
	eprint := new(eprinttools.EPrint)
	if err := json.Unmarshal([]byte(src), eprint); err != nil {
		t.Fatalf("decode: %v", err)
	}
	cite := new(Citation)
	if err := cite.CrosswalkEPrint("data.ds", "abc12-def34", "https://example.org/x", eprint); err != nil {
		t.Fatalf("CrosswalkEPrint: %v", err)
	}
	if len(cite.Author) != 3 {
		t.Fatalf("got %d authors, want 3: %+v", len(cite.Author), cite.Author)
	}
	want := []string{"0000-0003-0887-8099", "0000-0001-9105-5960", ""}
	for i, w := range want {
		if cite.Author[i].ORCID != w {
			t.Errorf("author %d (%s) ORCID %q, want %q", i, cite.Author[i].FamilyName, cite.Author[i].ORCID, w)
		}
	}
}
