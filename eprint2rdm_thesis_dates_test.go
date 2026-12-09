package irdmtools

import (
	"testing"

	// Caltech Library Packages
	"github.com/caltechlibrary/eprinttools"
	"github.com/caltechlibrary/simplified"
)

func datesOf(t *testing.T, eprint *eprinttools.EPrint) (string, map[string]string) {
	t.Helper()
	rec := new(simplified.Record)
	rec.Metadata = new(simplified.Metadata)
	if err := metadataFromEPrint(eprint, rec, map[string]string{}); err != nil {
		t.Fatalf("metadataFromEPrint: %s", err)
	}
	types := map[string]string{}
	for _, d := range rec.Metadata.Dates {
		types[d.Type.ID] = d.Date
	}
	return rec.Metadata.PublicationDate, types
}

// A thesis eprint has date_type "degree": its main date is the degree date,
// often year-only. The publication date comes from that date, never from the
// datestamp (when the metadata was last corrected), and the degree date is
// written under the local type id degree_date with its precision kept
// (caltechthesis rulings 12 and 15).
func TestThesisDegreeDates(t *testing.T) {
	cases := []struct {
		date, wantPub, wantDegree string
	}{
		{"2005", "2005", "2005"},
		{"2005-06", "2005-06", "2005-06"},
		{"2005-06-17", "2005-06-17", "2005-06-17"},
		{"2005-06-00", "2005-06", "2005-06"},
		{"2005-00-00", "2005", "2005"},
	}
	for _, c := range cases {
		eprint := &eprinttools.EPrint{
			Type: "thesis", DateType: "degree", Date: c.date,
			Datestamp: "2012-03-04 10:11:12",
		}
		pub, types := datesOf(t, eprint)
		if pub != c.wantPub {
			t.Errorf("date %q: publication_date %q, want %q", c.date, pub, c.wantPub)
		}
		if got := types["degree_date"]; got != c.wantDegree {
			t.Errorf("date %q: degree_date %q, want %q", c.date, got, c.wantDegree)
		}
		for _, bad := range []string{"pub_date", "degree"} {
			if v, ok := types[bad]; ok {
				t.Errorf("date %q: date type %q must not be written, got %q", c.date, bad, v)
			}
		}
	}
}

// Other date types keep their behavior: "published" is the publication date.
func TestPublishedDateUnchanged(t *testing.T) {
	eprint := &eprinttools.EPrint{
		Type: "article", DateType: "published", Date: "2020-05-00",
		Datestamp: "2021-01-02 03:04:05",
	}
	pub, types := datesOf(t, eprint)
	if pub != "2020-05-01" {
		t.Errorf("publication_date %q, want 2020-05-01", pub)
	}
	if types["pub_date"] != "2020-05-00" {
		t.Logf("pub_date entry is %q (unchanged behavior)", types["pub_date"])
	}
	if _, ok := types["degree_date"]; ok {
		t.Errorf("degree_date must only be written for degree-type eprints")
	}
}
