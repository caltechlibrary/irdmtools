package irdmtools

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/caltechlibrary/eprinttools"
	"github.com/caltechlibrary/simplified"
)

// The primary object and the related objects of an EPrint come from the files of the RDM record. The
// files are a map, and the crosswalk must not let the map's random order show: the same record gives the
// same EPrint every time.

func filesRecord(preview string, keys ...string) *simplified.Record {
	entries := map[string]*simplified.Entry{}
	for _, k := range keys {
		entries[k] = &simplified.Entry{Key: k}
	}
	return &simplified.Record{
		ID:       "abcde-12345",
		Metadata: &simplified.Metadata{},
		Files:    &simplified.Files{Enabled: true, Entries: entries, DefaultPreview: preview},
	}
}

func crosswalkFiles(t *testing.T, rec *simplified.Record) *eprinttools.EPrint {
	t.Helper()
	ep := new(eprinttools.EPrint)
	if err := CrosswalkRdmToEPrint(&Config{InvenioAPI: "https://example.org"}, rec, ep); err != nil {
		t.Fatal(err)
	}
	return ep
}

func basenames(list []map[string]interface{}) []string {
	var out []string
	for _, o := range list {
		out = append(out, fmt.Sprint(o["basename"]))
	}
	return out
}

func TestCrosswalkFileObjectsAreStable(t *testing.T) {
	keys := []string{"e.pdf", "b.csv", "a.txt", "d.zip", "c.png", "f.json"}
	t.Run("a default preview is the primary object, the rest follow in key order", func(t *testing.T) {
		for run := 0; run < 100; run++ {
			ep := crosswalkFiles(t, filesRecord("d.zip", keys...))
			if got := fmt.Sprint(ep.PrimaryObject["basename"]); got != "d.zip" {
				t.Fatalf("run %d: primary object %q, want d.zip", run, got)
			}
			want := []string{"a.txt", "b.csv", "c.png", "e.pdf", "f.json"}
			if got := basenames(ep.RelatedObjects); !reflect.DeepEqual(got, want) {
				t.Fatalf("run %d: related objects %v, want %v", run, got, want)
			}
		}
	})
	t.Run("with no default preview the first file by key is the primary object", func(t *testing.T) {
		for run := 0; run < 100; run++ {
			ep := crosswalkFiles(t, filesRecord("", keys...))
			if got := fmt.Sprint(ep.PrimaryObject["basename"]); got != "a.txt" {
				t.Fatalf("run %d: primary object %q, want a.txt", run, got)
			}
			want := []string{"b.csv", "c.png", "d.zip", "e.pdf", "f.json"}
			if got := basenames(ep.RelatedObjects); !reflect.DeepEqual(got, want) {
				t.Fatalf("run %d: related objects %v, want %v", run, got, want)
			}
		}
	})
	t.Run("one file is the primary object and there are no related objects", func(t *testing.T) {
		ep := crosswalkFiles(t, filesRecord("", "only.pdf"))
		if got := fmt.Sprint(ep.PrimaryObject["basename"]); got != "only.pdf" || len(ep.RelatedObjects) != 0 {
			t.Errorf("primary %q, related %v", got, ep.RelatedObjects)
		}
	})
}
