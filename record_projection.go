package irdmtools

import (
	"github.com/caltechlibrary/simplified"
)

// RecordProjectionSQL is the SELECT expression that turns one row of rdm_records_metadata into the
// JSON record the crosswalks read: the fields they use, `created` and `updated` from the table
// columns (to the second, with time zone), and nulls stripped. It names the columns `created`,
// `updated` and `json` unqualified, so the caller selects FROM rdm_records_metadata alone:
//
//	SELECT id, RecordProjectionSQL FROM rdm_records_metadata WHERE json->>'id' = $1
//
// The files of a record are not in it: they come from rdm_records_files joined to files_object, see
// RecordFile and RecordFromProjection. GetRecord reads a record this way, one at a time; a caller
// reading many records in one query uses the same expression and gets the same records.
//
// NOTE: 'is_published' reads the key `is_publshed` (sic), which no RDM record has, so it never
// appears in the result. It is kept as it is because correcting it would change every record
// GetRecord returns.
const RecordProjectionSQL = `jsonb_strip_nulls(jsonb_build_object(
    'created', created::timestamp (0) with time zone, 
    'updated', updated::timestamp (0) with time zone,
    'is_published', json->'is_publshed',
    'metadata', json->'metadata',
    'access', json->'access',
    'files', json->'files',
    'parent', json->'parent',
    'id', json->'id',
    'custom_fields', json->'custom_fields',
    'status', json->'status',
    'revision_id', json->'revision_id',
    'pids', json->'pids'
))`

// RecordFile is one file of a record: a row of rdm_records_files joined to files_object. Rows
// are read with
//
//	SELECT (CASE WHEN fd.json->'files'->>'default_preview' = fo.key THEN TRUE ELSE FALSE END), fo.key
//	FROM rdm_records_files fd JOIN files_object fo ON (fd.key = fo.key)
//	WHERE fd.record_id = $1 ORDER BY fo.key ASC
//
// where $1 is the uuid of the rdm_records_metadata row.
type RecordFile struct {
	Key              string
	IsDefaultPreview bool
}

// RecordFromProjection decodes the JSON that RecordProjectionSQL produced and adds the record's
// files. With no files the record keeps the files object it came with (or none).
func RecordFromProjection(src []byte, files []RecordFile) (*simplified.Record, error) {
	rec := &simplified.Record{}
	if err := JSONUnmarshal(src, &rec); err != nil {
		return nil, err
	}
	fileEntries := map[string]*simplified.Entry{}
	for _, f := range files {
		fileEntries[f.Key] = &simplified.Entry{Key: f.Key}
		if f.IsDefaultPreview {
			if rec.Files == nil {
				rec.Files = &simplified.Files{}
			}
			rec.Files.DefaultPreview = f.Key
		}
	}
	if len(fileEntries) > 0 {
		if rec.Files == nil {
			rec.Files = &simplified.Files{}
		}
		rec.Files.Entries = fileEntries
	}
	return rec, nil
}
