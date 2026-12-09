package irdmtools

import (
	"errors"
	"strings"
	"testing"
)

// A CrossRef work whose type has no resource_types entry (a journal issue, for
// one) is refused on purpose: a data error (exit 65) whose message names the
// type and says where the mapping goes.
func TestCrosswalkUnmappedResourceType(t *testing.T) {
	work := loadCrossRefFixture(t, journalIssueDOI)
	if work.Message.Type != "journal-issue" {
		t.Fatalf("expected the journal issue fixture, got type %q", work.Message.Type)
	}
	_, _, err := CrosswalkCrossRefWorkWarnings(new(Config), work, &Doi2RdmOptions{ResourceTypes: map[string]string{"journal-article": "publication-article"}})
	if err == nil {
		t.Fatalf("expected an error for an unmapped type")
	}
	var ee *ExitError
	if !errors.As(err, &ee) || ee.Class != ExitData {
		t.Errorf("expected a data error (exit %d), got %T %v", ExitData, err, err)
	}
	for _, want := range []string{`"journal-issue"`, "resource_types", journalIssueDOI} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q should mention %s", err.Error(), want)
		}
	}
}
