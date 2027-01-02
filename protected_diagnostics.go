package ioedb

import (
	"context"
	"github.com/ncruces/go-sqlite3"
	"sort"
)

func (*Database) String() string             { return "Database[owned handle]" }
func (d *Database) GoString() string         { return d.String() }
func (*Collection[T]) String() string        { return "Collection[typed handle]" }
func (c *Collection[T]) GoString() string    { return c.String() }
func (Options) String() string               { return "Options[redacted configuration]" }
func (o Options) GoString() string           { return o.String() }
func (Options) MarshalJSON() ([]byte, error) { return []byte(`{"options":"redacted"}`), nil }

// KeyUse is authorized local inspection metadata, not metric labels or retirement approval.
type KeyUse struct {
	Key           KeyID
	Live, Expired int
}
type KeyUsageReport struct {
	Format                    int
	Generation                StorageGenerationID
	Keys                      []KeyUse
	Complete                  bool
	ExternalDependenciesKnown bool
}

// KeyUsage includes retained expired ciphertext. Unknown external backup/staging/
// retention dependencies explicitly prevent inferring permission to destroy keys.
func (d *Database) KeyUsage(ctx context.Context, limit int) (KeyUsageReport, error) {
	var out KeyUsageReport
	if e := rejectReentry(ctx, d); e != nil {
		return out, e
	}
	if limit < 1 || limit > 100000 {
		return out, rejection("EDB_KEY_SCAN_LIMIT")
	}
	unlock, e := d.writerKeyPolicy(ctx)
	if e != nil {
		return out, e
	}
	defer unlock()
	counts := map[KeyID]KeyUse{}
	e = d.engine.Read(ctx, func(conn *sqlite3.Conn) error {
		rows := 0
		for _, b := range d.catalog {
			now, e := d.visibilityTime(b)
			if e != nil {
				return e
			}
			s, _, e := conn.Prepare("SELECT id FROM " + b.Physical)
			if e != nil {
				return e
			}
			for s.Step() {
				if e = ctx.Err(); e != nil {
					s.Close()
					return e
				}
				rows++
				if rows > limit {
					s.Close()
					return rejection("EDB_KEY_SCAN_LIMIT")
				}
				var id RecordID
				if id.UnmarshalBinary(s.ColumnBlob(0, nil)) != nil {
					s.Close()
					return rejection("EDB_INVALID_RECORD")
				}
				r, e := readStored(conn, b, id, d.Metadata().GenerationID)
				if e == nil {
					e = d.authenticateProtected(b, id, r.raw, r.raw)
				}
				if e != nil {
					s.Close()
					return e
				}
				v, e := strictJSON(r.raw)
				if e != nil {
					s.Close()
					return e
				}
				var walk func(map[string]any, []fieldDescriptor) error
				walk = func(m map[string]any, fields []fieldDescriptor) error {
					for _, f := range fields {
						value := m[leaf(f.Path)]
						if value == nil {
							continue
						}
						if f.Kind == "protected" {
							wire, ok := value.(string)
							if !ok {
								return rejection("EDB_PROTECTED_ENVELOPE")
							}
							data, e := protectedEnvelope(wire)
							if e != nil {
								return e
							}
							var key KeyID
							if key.UnmarshalBinary(data[1:17]) != nil {
								return rejection("EDB_PROTECTED_ENVELOPE")
							}
							use := counts[key]
							use.Key = key
							if r.expiry != nil && *r.expiry <= now.UnixMicro() {
								use.Expired++
							} else {
								use.Live++
							}
							counts[key] = use
						} else if f.Kind == "object" {
							nested, _ := value.(map[string]any)
							if e := walk(nested, f.Children); e != nil {
								return e
							}
						}
					}
					return nil
				}
				m, _ := v.(map[string]any)
				if e = walk(m, b.Def.Schema.Fields); e != nil {
					s.Close()
					return e
				}
			}
			e = s.Err()
			s.Close()
			if e != nil {
				return e
			}
		}
		return nil
	})
	if e != nil {
		return out, e
	}
	out.Format = d.Metadata().FormatVersion
	out.Generation = d.Metadata().GenerationID
	for _, value := range counts {
		out.Keys = append(out.Keys, value)
	}
	sort.Slice(out.Keys, func(i, j int) bool { return out.Keys[i].Key.String() < out.Keys[j].Key.String() })
	out.Complete = true
	return out, nil
}
