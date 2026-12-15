package irdmtools

import (
	"reflect"
	"strings"
	"testing"
)

// GetModifiedKeys compared the year, month and day of lastmod one by one, so a record changed on the
// 5th of December was missed when the range began on 20 November (5 < 20), and one changed in January
// was missed by a range that began in December (1 < 12). Whole dates must be compared as one value.
func TestModifiedKeysStatementComparesWholeDates(t *testing.T) {
	for _, bad := range []string{
		"lastmod_year >= ?", "lastmod_month >= ?", "lastmod_day >= ?",
		"lastmod_year <= ?", "lastmod_month <= ?", "lastmod_day <= ?",
	} {
		if strings.Contains(modifiedKeysSQL, bad) {
			t.Errorf("statement still compares one part of the date alone (%q):\n%s", bad, modifiedKeysSQL)
		}
	}
	for _, want := range []string{
		"(lastmod_year, lastmod_month, lastmod_day) >= (?, ?, ?)",
		"(lastmod_year, lastmod_month, lastmod_day) <= (?, ?, ?)",
	} {
		if !strings.Contains(modifiedKeysSQL, want) {
			t.Errorf("statement lacks %q:\n%s", want, modifiedKeysSQL)
		}
	}
	if n := strings.Count(modifiedKeysSQL, "?"); n != 6 {
		t.Errorf("%d placeholders, want 6", n)
	}
}

func TestModifiedKeysArgs(t *testing.T) {
	got, err := modifiedKeysArgs("2026-11-20", "2027-01-03")
	if err != nil {
		t.Fatal(err)
	}
	want := []any{2026, 11, 20, 2027, 1, 3}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("args = %v, want %v", got, want)
	}
	for _, c := range [][2]string{{"yesterday", "2026-12-01"}, {"2026-12-01", "2026-13-45"}, {"2026-12", "2026-12-01"}, {"", ""}} {
		if _, err := modifiedKeysArgs(c[0], c[1]); err == nil {
			t.Errorf("no error for %q, %q", c[0], c[1])
		}
	}
}
