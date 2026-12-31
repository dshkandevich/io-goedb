package ioedb

import (
	"strings"
	"time"

	"github.com/ncruces/go-sqlite3"
)

// removeExpiredConflicts examines exact primary/native unique conflicts only.
// All checks/deletes/candidate remain within the same admitted writer transaction.
func (d *Database) removeExpiredConflicts(conn *sqlite3.Conn, q mutationRequest, raw []byte, now time.Time) error {
	if q.binding.Def.Schema.TTL.Mode == "Disabled" {
		return nil
	}
	conflicts := map[RecordID]storedRecord{}
	add := func(id RecordID) error {
		r, e := readStored(conn, q.binding, id, d.Metadata().GenerationID)
		if isMissingError(e) {
			return nil
		}
		if e != nil {
			return e
		}
		if visibleAt(r, now) {
			return rejection("CONFLICT")
		}
		conflicts[id] = r
		if len(conflicts) > 16 || len(conflicts) > d.resources.BatchRecords {
			return rejection("EDB_REUSE_LIMIT")
		}
		return nil
	}
	if q.kind == insertMutation {
		if e := add(q.id); e != nil {
			return e
		}
	}
	candidate, e := strictJSON(raw)
	if e != nil {
		return e
	}
	for _, index := range q.binding.Indexes {
		spec := index.Spec
		if !spec.Unique {
			continue
		}
		ddl, e := indexSQL(index.Physical, q.binding.Physical, spec, q.binding.Def.Schema.Fields)
		if e != nil {
			return e
		}
		predicate := "1"
		if pos := strings.Index(ddl, " WHERE "); pos >= 0 {
			predicate = ddl[pos+7:]
		}
		check, _, e := conn.Prepare("SELECT (" + predicate + ") FROM (SELECT ? AS payload)")
		if e != nil {
			return e
		}
		if e = check.BindText(1, string(raw)); e != nil {
			check.Close()
			return e
		}
		member := check.Step() && check.ColumnInt(0) != 0
		e = check.Err()
		check.Close()
		if e != nil {
			return e
		}
		if !member {
			continue
		}
		var clauses []string
		var args []any
		nullKey := false
		for _, key := range spec.Fields {
			v := pathValue(candidate, key.Path)
			if v == nil {
				nullKey = true
				break
			}
			expr, _, _, e := scalarExpression(q.binding.Def.Schema.Fields, key.Path, "")
			if e != nil {
				return e
			}
			col := key.Collation
			if col == "" {
				col = "BINARY"
			}
			clauses = append(clauses, expr+" COLLATE "+col+"=?")
			args = append(args, bindValue(v))
		}
		if nullKey {
			continue
		}
		clauses = append(clauses, "("+predicate+")")
		if q.kind != insertMutation {
			clauses = append(clauses, "id!=?")
			args = append(args, q.id[:])
		}
		s, _, e := conn.Prepare("SELECT id FROM " + q.binding.Physical + " WHERE " + strings.Join(clauses, " AND ") + " LIMIT 17")
		if e != nil {
			return e
		}
		if e = bindStatement(s, args); e != nil {
			s.Close()
			return e
		}
		var ids []RecordID
		for s.Step() {
			var id RecordID
			if id.UnmarshalBinary(s.ColumnBlob(0, nil)) != nil {
				s.Close()
				return rejection("EDB_INVALID_RECORD")
			}
			ids = append(ids, id)
		}
		e = s.Err()
		s.Close()
		if e != nil {
			return e
		}
		for _, id := range ids {
			if e = add(id); e != nil {
				return e
			}
		}
	}
	bytes := 0
	for _, r := range conflicts {
		bytes += len(r.raw)
		if bytes > d.resources.BatchBytes {
			return rejection("EDB_REUSE_LIMIT")
		}
	}
	for id, r := range conflicts {
		if _, e = d.applyMutation(conn, mutationRequest{kind: expireMutation, binding: q.binding, id: id, guard: r.revision}); e != nil {
			return e
		}
	}
	return nil
}
