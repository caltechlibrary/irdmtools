package irdmtools

import (
	"database/sql"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
)

// The projection of an RDM record (DR-0011 in feeds_v1.6: irdmtools exports it, feeds does not copy it).

func TestRecordProjectionSQLNames(t *testing.T) {
	sqlText := RecordProjectionSQL
	if strings.TrimSpace(sqlText) == "" {
		t.Fatal("RecordProjectionSQL is empty")
	}
	if !strings.Contains(sqlText, "jsonb_strip_nulls") {
		t.Errorf("nulls are not stripped")
	}
	// The keys the crosswalks read, as getRecordFromPg builds them today.
	for _, key := range []string{"created", "updated", "is_published", "metadata", "access", "files", "parent",
		"id", "custom_fields", "status", "revision_id", "pids"} {
		if !strings.Contains(sqlText, "'"+key+"'") {
			t.Errorf("projection lacks %q", key)
		}
	}
	// Each key reads the same key of the stored JSON (is_published reads the misspelled key, see the
	// constant), and created and updated come from the columns.
	for _, key := range []string{"metadata", "access", "files", "parent", "id", "custom_fields", "status", "revision_id", "pids"} {
		if !strings.Contains(sqlText, "'"+key+"', json->'"+key+"'") {
			t.Errorf("%q does not read json->%q", key, key)
		}
	}
	for _, col := range []string{"created", "updated"} {
		if !strings.Contains(sqlText, "'"+col+"', "+col+"::timestamp (0) with time zone") {
			t.Errorf("%q does not read the column", col)
		}
	}
	// A projection is an expression over one row, the caller supplies FROM and WHERE.
	for _, word := range []string{" FROM ", " WHERE ", " LIMIT ", ";"} {
		if strings.Contains(strings.ToUpper(sqlText), word) {
			t.Errorf("projection must not contain %q", strings.TrimSpace(word))
		}
	}
}

func TestRecordFromProjection(t *testing.T) {
	const base = `{"id":"abcde-12345","status":"published","access":{"record":"public","files":"public"},` +
		`"metadata":{"title":"A title"},"files":{"enabled":true}}`
	t.Run("no file rows keeps the record's own files", func(t *testing.T) {
		rec, err := RecordFromProjection([]byte(base), nil)
		if err != nil {
			t.Fatal(err)
		}
		if rec.ID != "abcde-12345" {
			t.Errorf("id %q", rec.ID)
		}
		if rec.Files == nil || !rec.Files.Enabled || rec.Files.Entries != nil || rec.Files.DefaultPreview != "" {
			t.Errorf("files %+v", rec.Files)
		}
	})
	t.Run("file rows become entries and the preview", func(t *testing.T) {
		rec, err := RecordFromProjection([]byte(base), []RecordFile{
			{Key: "a.pdf", IsDefaultPreview: true}, {Key: "b.csv"}})
		if err != nil {
			t.Fatal(err)
		}
		if rec.Files == nil || len(rec.Files.Entries) != 2 {
			t.Fatalf("files %+v", rec.Files)
		}
		for _, k := range []string{"a.pdf", "b.csv"} {
			if e := rec.Files.Entries[k]; e == nil || e.Key != k {
				t.Errorf("entry %q is %+v", k, e)
			}
		}
		if rec.Files.DefaultPreview != "a.pdf" {
			t.Errorf("default preview %q", rec.Files.DefaultPreview)
		}
		if !rec.Files.Enabled {
			t.Errorf("enabled was lost")
		}
	})
	t.Run("file rows on a record without a files object", func(t *testing.T) {
		rec, err := RecordFromProjection([]byte(`{"id":"x-1"}`), []RecordFile{{Key: "only.txt"}})
		if err != nil {
			t.Fatal(err)
		}
		if rec.Files == nil || len(rec.Files.Entries) != 1 || rec.Files.DefaultPreview != "" {
			t.Errorf("files %+v", rec.Files)
		}
	})
	t.Run("no files at all leaves Files nil", func(t *testing.T) {
		rec, err := RecordFromProjection([]byte(`{"id":"x-2"}`), nil)
		if err != nil {
			t.Fatal(err)
		}
		if rec.Files != nil {
			t.Errorf("files %+v", rec.Files)
		}
	})
	t.Run("not JSON is an error", func(t *testing.T) {
		if rec, err := RecordFromProjection([]byte(`{"id":`), nil); err == nil {
			t.Errorf("want an error, got %+v", rec)
		}
	})
}

// A record read with the exported projection must equal the one getRecordFromPg builds. Needs a
// local RDM snapshot: TEST_REPO_ID, TEST_RDM_DB_HOST and TEST_RDM_DB_USER, as Test02GetRecord.
func TestRecordFromProjectionMatchesGetRecord(t *testing.T) {
	c := new(Config)
	if err := c.LoadEnv("TEST_"); err != nil {
		t.Fatal(err)
	}
	if c.RepoID == "" || c.InvenioDbHost == "" {
		t.Skip("not configured for testing, no TEST_REPO_ID or TEST_RDM_DB_HOST")
	}
	db, err := sql.Open("postgres", c.MakeDSN())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	c.pgDB = db
	// A deterministic spread: the ids with the most files and a few without, so both paths run.
	rows, err := db.Query(`(SELECT json->>'id' FROM rdm_records_metadata ORDER BY md5(json->>'id') LIMIT 25)
UNION (SELECT m.json->>'id' FROM rdm_records_metadata m JOIN rdm_records_files f ON f.record_id = m.id
 GROUP BY m.id, m.json->>'id' ORDER BY count(*) DESC LIMIT 3)`)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	rows.Close()
	if len(ids) == 0 {
		t.Skip("no records")
	}
	for _, id := range ids {
		want, err := GetRecord(c, id, false)
		if err != nil {
			t.Fatalf("GetRecord %s: %s", id, err)
		}
		var uuid string
		var src []byte
		if err := db.QueryRow(fmt.Sprintf(`SELECT id, %s FROM rdm_records_metadata WHERE json->>'id' = $1 LIMIT 1`,
			RecordProjectionSQL), id).Scan(&uuid, &src); err != nil {
			t.Fatalf("projection of %s: %s", id, err)
		}
		frows, err := db.Query(`SELECT (CASE WHEN fd.json->'files'->>'default_preview' = fo.key THEN TRUE ELSE FALSE END), fo.key
FROM rdm_records_files fd JOIN files_object fo ON (fd.key = fo.key) WHERE fd.record_id = $1 ORDER BY fo.key ASC`, uuid)
		if err != nil {
			t.Fatal(err)
		}
		var files []RecordFile
		for frows.Next() {
			var f RecordFile
			if err := frows.Scan(&f.IsDefaultPreview, &f.Key); err != nil {
				t.Fatal(err)
			}
			files = append(files, f)
		}
		frows.Close()
		got, err := RecordFromProjection(src, files)
		if err != nil {
			t.Fatalf("RecordFromProjection %s: %s", id, err)
		}
		if !reflect.DeepEqual(want, got) {
			a, _ := JSONMarshal(want)
			b, _ := JSONMarshal(got)
			t.Errorf("%s differs\nGetRecord:  %.300s\nprojection: %.300s", id, a, b)
		}
	}
	_ = os.Stderr
}
