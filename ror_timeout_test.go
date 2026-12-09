package irdmtools

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// TestLookupRORTimesOut checks that a ROR API that never answers does not
// hang the crosswalk: lookupROR gives up after rorTimeout.
func TestLookupRORTimesOut(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-release
	}))
	defer srv.Close()
	defer close(release)

	saveAPI, saveTimeout := rorOrgAPI, rorTimeout
	rorOrgAPI, rorTimeout = srv.URL, 200*time.Millisecond
	defer func() { rorOrgAPI, rorTimeout = saveAPI, saveTimeout }()

	done := make(chan bool, 1)
	go func() {
		_, ok := lookupROR("10.1234/abc", true)
		done <- ok
	}()
	select {
	case ok := <-done:
		if ok {
			t.Errorf("expected no match from a silent server")
		}
	case <-time.After(5 * time.Second):
		t.Fatalf("lookupROR did not return; it has no timeout")
	}
}

// TestLookupRORFindsID checks the normal path still returns the trimmed id.
func TestLookupRORFindsID(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"number_of_results":1,"items":[{"id":"https://ror.org/05dxps055"}]}`))
	}))
	defer srv.Close()
	saveAPI := rorOrgAPI
	rorOrgAPI = srv.URL
	defer func() { rorOrgAPI = saveAPI }()
	if id, ok := lookupROR("x", true); !ok || id != "05dxps055" {
		t.Errorf("got %q, %v", id, ok)
	}
}
