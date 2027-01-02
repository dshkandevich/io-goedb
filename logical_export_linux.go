package ioedb

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/dshkandevich/io-goedb/internal/identity"
	engine "github.com/dshkandevich/io-goedb/internal/sqlite"
	"github.com/ncruces/go-sqlite3"
)

type exportKind struct{}
type ExportID = identity.ID[exportKind]

func NewExportID() (ExportID, error)           { return identity.New[exportKind]() }
func ParseExportID(s string) (ExportID, error) { return identity.Parse[exportKind](s) }

type ExportOptions struct {
	Namespace, Collection, Description string
	Recovery, AllowOrdinaryCleartext   bool
	MaxBytes                           int64
	MaxRecords                         int
	Timeout                            time.Duration
}
type ExportManifest struct {
	Ledger                                                                  []AppliedMigration `json:",omitempty"`
	OmittedCatalog                                                          []string           `json:",omitempty"`
	Version                                                                 uint32
	ID                                                                      ExportID
	Kind                                                                    string
	Complete, RecoveryComplete                                              bool
	Source                                                                  Metadata
	Reference                                                               time.Time
	Namespace, Collection, Description, ProtectedPolicy, OrdinaryDataPolicy string
	Contracts                                                               []catalogCollection
	RequiredKeys                                                            []KeyID
	Records, OmittedExpired, RedactedFields                                 int
	Bytes                                                                   int64
	RecordsSHA256                                                           string
}
type ExportResult struct {
	ID             ExportID
	State          ArtifactState
	ManifestSHA256 string
	Records        int
	Published      bool
}

// PortableRecord is a bounded wire DTO, not public ordinary document JSON.
// Payload contains only declared ordinary values and opt-in recovery ciphertext.
type PortableRecord struct {
	Namespace, Collection string
	ID                    RecordID
	Revision              Revision
	SchemaVersion         uint32
	CreatedAt, UpdatedAt  int64
	ExpiresAt             *int64
	Payload               json.RawMessage
	Redacted              []string
}

func (PortableRecord) String() string     { return "PortableRecord[redacted]" }
func (p PortableRecord) GoString() string { return p.String() }

type exportWriter struct {
	w        io.Writer
	limit, n int64
}

func (w *exportWriter) Write(p []byte) (int, error) {
	if int64(len(p)) > w.limit-w.n {
		return 0, rejection("EDB_ARTIFACT_LIMIT")
	}
	n, e := w.w.Write(p)
	w.n += int64(n)
	return n, e
}
func redactProtected(m map[string]any, fields []fieldDescriptor, paths *[]string) {
	for _, f := range fields {
		name := leaf(f.Path)
		v, ok := m[name]
		if !ok {
			continue
		}
		if f.Kind == "protected" {
			delete(m, name)
			*paths = append(*paths, f.Path)
		} else if f.Kind == "object" {
			if nested, ok := v.(map[string]any); ok {
				redactProtected(nested, f.Children, paths)
			}
		}
	}
}
func (d *Database) Export(ctx context.Context, target string, o ExportOptions) (out ExportResult, retErr error) {
	if e := rejectReentry(ctx, d); e != nil {
		return out, e
	}
	budget, e := normalizeBackup(BackupOptions{Description: o.Description, AllowOrdinaryCleartext: o.AllowOrdinaryCleartext, MaxBytes: o.MaxBytes, MaxRecords: o.MaxRecords, Timeout: o.Timeout})
	if e != nil {
		return out, e
	}
	if o.Namespace != "" && !validKey(o.Namespace) || o.Collection != "" && (!validKey(o.Collection) || o.Namespace == "") {
		return out, rejection("EDB_EXPORT_SELECTION")
	}
	if !filepath.IsAbs(target) || filepath.Clean(target) != target {
		return out, rejection("EDB_UNSAFE_PATH")
	}
	if _, e = os.Lstat(target); !os.IsNotExist(e) {
		return out, rejection("EDB_TARGET_EXISTS")
	}
	ctx, cancel := context.WithTimeout(ctx, budget.Timeout)
	defer cancel()
	unlock, e := d.writerKeyPolicy(ctx)
	if e != nil {
		return out, e
	}
	defer unlock()
	id, e := NewExportID()
	if e != nil {
		return out, e
	}
	out.ID = id
	stage := filepath.Join(filepath.Dir(target), ".edb-export-"+id.String()+".incomplete")
	a, e := engine.CreateArtifactDirectory(stage)
	if e != nil {
		return out, e
	}
	defer func() {
		if e := a.Close(); retErr == nil {
			retErr = e
		}
	}()
	free, e := a.AvailableBytes()
	if e != nil {
		return out, e
	}
	if free < 16<<20 {
		return out, rejection("EDB_DISK_PRESSURE")
	}
	f, e := a.CreateFile("records.ndjson")
	if e != nil {
		return out, e
	}
	h := sha256.New()
	w := &exportWriter{w: io.MultiWriter(f, h), limit: budget.MaxBytes}
	encoder := json.NewEncoder(w)
	manifest := ExportManifest{Version: 1, ID: id, Kind: "ioedb-logical", Complete: true, RecoveryComplete: o.Recovery && o.Namespace == "" && o.Collection == "", Source: d.Metadata(), Namespace: o.Namespace, Collection: o.Collection, Description: o.Description, ProtectedPolicy: "redacted", OrdinaryDataPolicy: "private-local-cleartext"}
	if o.Recovery {
		manifest.ProtectedPolicy = "ciphertext"
	}
	keys := map[KeyID]bool{}
	e = d.engine.Read(ctx, func(c *sqlite3.Conn) error {
		if e := d.engine.ValidateMetadata(c); e != nil {
			return e
		}
		ledger, hasLedger, e := loadMigrationLedger(c)
		if e != nil {
			return e
		}
		if o.Recovery && manifest.RecoveryComplete {
			manifest.Ledger = ledger
		} else if hasLedger {
			manifest.OmittedCatalog = append(manifest.OmittedCatalog, "migration-ledger")
		}
		if o.Namespace != "" || o.Collection != "" {
			manifest.OmittedCatalog = append(manifest.OmittedCatalog, "unselected-scopes")
		}

		strict := false
		for _, b := range d.catalog {
			strict = strict || b.Def.Schema.TTL.Strict
		}
		var err error
		manifest.Reference, err = d.effectiveTime(strict)
		if err != nil {
			return err
		}
		names := make([]string, 0, len(d.catalog))
		for name := range d.catalog {
			names = append(names, name)
		}
		sort.Strings(names)
		scanned := 0
		for _, name := range names {
			b := d.catalog[name]
			if o.Namespace != "" && o.Namespace != b.Def.Namespace || o.Collection != "" && o.Collection != b.Def.Name {
				continue
			}
			manifest.Contracts = append(manifest.Contracts, b)
			s, _, err := c.Prepare("SELECT id FROM " + b.Physical + " ORDER BY id")
			if err != nil {
				return err
			}
			for s.Step() {
				if err = ctx.Err(); err != nil {
					s.Close()
					return err
				}
				scanned++
				if scanned > budget.MaxRecords {
					s.Close()
					return rejection("EDB_ARTIFACT_LIMIT")
				}
				var id RecordID
				if id.UnmarshalBinary(s.ColumnBlob(0, nil)) != nil {
					s.Close()
					return rejection("EDB_INVALID_RECORD")
				}
				r, err := readStored(c, b, id, d.Metadata().GenerationID)
				if err == nil {
					err = d.authenticateProtected(b, id, r.raw, r.raw)
				}
				if err != nil {
					s.Close()
					return err
				}
				if !o.Recovery && !visibleAt(r, manifest.Reference) {
					manifest.OmittedExpired++
					continue
				}
				record := PortableRecord{Namespace: b.Def.Namespace, Collection: b.Def.Name, ID: r.id, Revision: r.revision, SchemaVersion: r.schema, CreatedAt: r.created, UpdatedAt: r.updated, ExpiresAt: r.expiry, Payload: r.raw}
				if !o.Recovery {
					v, _ := strictJSON(r.raw)
					m := v.(map[string]any)
					redactProtected(m, b.Def.Schema.Fields, &record.Redacted)
					record.Payload, _ = json.Marshal(m)
					manifest.RedactedFields += len(record.Redacted)
				} else {
					v, _ := strictJSON(r.raw)
					if err = collectLogicalKeys(v.(map[string]any), b.Def.Schema.Fields, keys); err != nil {
						s.Close()
						return err
					}
				}
				if err = encoder.Encode(record); err != nil {
					s.Close()
					return err
				}
				manifest.Records++
			}
			err = s.Err()
			ce := s.Close()
			if err == nil {
				err = ce
			}
			if err != nil {
				return err
			}
		}
		if len(manifest.Contracts) == 0 {
			return rejection("EDB_EXPORT_SELECTION")
		}
		return nil
	})
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		return out, engine.SafeError(e)
	}
	manifest.Bytes = w.n
	manifest.RecordsSHA256 = hex.EncodeToString(h.Sum(nil))
	for k := range keys {
		manifest.RequiredKeys = append(manifest.RequiredKeys, k)
	}
	sort.Slice(manifest.RequiredKeys, func(i, j int) bool { return manifest.RequiredKeys[i].String() < manifest.RequiredKeys[j].String() })
	raw, e := json.Marshal(manifest)
	if e != nil || len(raw) > 1<<20 {
		return out, rejection("EDB_ARTIFACT_LIMIT")
	}
	shape := json.NewDecoder(bytes.NewReader(raw))
	shape.UseNumber()
	if _, e = parseJSON(shape, 0); e != nil {
		return out, e
	}
	if e = writeArtifactFile(a, "manifest.json", raw); e != nil {
		return out, e
	}
	readback, e := a.ReadFile("manifest.json", 1<<20)
	if e != nil || !bytes.Equal(readback, raw) {
		return out, rejection("EDB_ARTIFACT_MANIFEST")
	}
	sum := sha256.Sum256(raw)
	out.ManifestSHA256 = hex.EncodeToString(sum[:])
	out.Records = manifest.Records
	out.State = Captured
	if e = ctx.Err(); e != nil {
		return out, e
	}
	out.Published, e = engine.PublishArtifact(stage, target)
	if e != nil {
		if out.Published {
			out.State = PublicationUnknown
		}
		return out, e
	}
	return out, nil
}
func writeArtifactFile(a *engine.ArtifactDirectory, name string, raw []byte) error {
	f, e := a.CreateFile(name)
	if e != nil {
		return e
	}
	_, e = f.Write(raw)
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		return engine.SafeError(e)
	}
	return a.Sync()
}
func collectLogicalKeys(m map[string]any, fields []fieldDescriptor, keys map[KeyID]bool) error {
	for _, f := range fields {
		v, ok := m[leaf(f.Path)]
		if !ok || v == nil {
			continue
		}
		if f.Kind == "protected" {
			raw, e := protectedEnvelope(v)
			if e != nil {
				return e
			}
			var k KeyID
			if k.UnmarshalBinary(raw[1:17]) != nil {
				return rejection("EDB_PROTECTED_ENVELOPE")
			}
			keys[k] = true
		} else if f.Kind == "object" {
			if nested, ok := v.(map[string]any); ok {
				if e := collectLogicalKeys(nested, f.Children, keys); e != nil {
					return e
				}
			}
		}
	}
	return nil
}

type ExportTrust struct {
	ExpectedID             ExportID
	ExpectedManifestSHA256 string
	AllowOrdinaryCleartext bool
	Options                Options
	MaxBytes               int64
	MaxRecords             int
}
type VerifiedExport struct {
	path, digest string
	manifest     ExportManifest
}

func (v VerifiedExport) ID() ExportID     { return v.manifest.ID }
func (VerifiedExport) String() string     { return "VerifiedExport[opaque]" }
func (v VerifiedExport) GoString() string { return v.String() }
func normalizeExportTrust(t ExportTrust) (ExportTrust, error) {
	b, e := normalizeBackup(BackupOptions{AllowOrdinaryCleartext: t.AllowOrdinaryCleartext, MaxBytes: t.MaxBytes, MaxRecords: t.MaxRecords})
	if e != nil || !t.ExpectedID.Valid() || len(t.ExpectedManifestSHA256) != 64 {
		return t, rejection("EDB_ARTIFACT_TRUST")
	}
	t.MaxBytes = b.MaxBytes
	t.MaxRecords = b.MaxRecords
	return t, nil
}
func decodePortable(raw []byte, out any) error {
	if len(raw) > MaxDocumentBytes*2 {
		return rejection("EDB_ARTIFACT_LIMIT")
	}
	shape := json.NewDecoder(bytes.NewReader(raw))
	shape.UseNumber()
	if _, e := parseJSON(shape, 0); e != nil {
		return e
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(out) != nil {
		return rejection("EDB_EXPORT_RECORD")
	}
	if _, e := d.Token(); e != io.EOF {
		return rejection("EDB_EXPORT_RECORD")
	}
	return nil
}
func walkExport(ctx context.Context, a *engine.ArtifactDirectory, m ExportManifest, limit int64, fn func(PortableRecord) error) error {
	f, e := a.OpenReadFile("records.ndjson")
	if e != nil {
		return e
	}
	defer f.Close()
	scanner := bufio.NewScanner(io.LimitReader(artifactContextReader{ctx, f}, limit+1))
	scanner.Buffer(make([]byte, 4096), MaxDocumentBytes*2)
	count := 0
	for scanner.Scan() {
		count++
		if count > m.Records {
			return rejection("EDB_EXPORT_COUNT")
		}
		var r PortableRecord
		if e = decodePortable(scanner.Bytes(), &r); e != nil {
			return e
		}
		if e = fn(r); e != nil {
			return e
		}
	}
	if e = scanner.Err(); e != nil {
		return engine.SafeError(e)
	}
	if count != m.Records {
		return rejection("EDB_EXPORT_COUNT")
	}
	return nil
}
func VerifyExport(ctx context.Context, path string, t ExportTrust) (out VerifiedExport, retErr error) {
	t, e := normalizeExportTrust(t)
	if e != nil {
		return out, e
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	a, e := engine.OpenArtifactDirectory(path)
	if e != nil {
		return out, e
	}
	defer func() {
		if e := a.Close(); retErr == nil {
			retErr = e
		}
	}()
	raw, e := a.ReadFile("manifest.json", 1<<20)
	if e != nil {
		return out, e
	}
	digest := sha256.Sum256(raw)
	if hex.EncodeToString(digest[:]) != t.ExpectedManifestSHA256 {
		return out, rejection("EDB_ARTIFACT_TRUST")
	}
	var m ExportManifest
	// Manifest has a separate bounded metadata parser (record cap is smaller).
	shape := json.NewDecoder(bytes.NewReader(raw))
	shape.UseNumber()
	if _, e = parseJSON(shape, 0); e != nil {
		return out, e
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&m) != nil {
		return out, rejection("EDB_EXPORT_MANIFEST")
	}
	if _, e := decoder.Token(); e != io.EOF {
		return out, rejection("EDB_EXPORT_MANIFEST")
	}
	if m.Source.CreatedAt <= 0 || len(m.Source.Name) < 1 || len(m.Source.Name) > 128 || !utf8.ValidString(m.Source.Name) || m.Source.CreatedBy != "core-004" || m.Source.CatalogRevision < 1 || (m.Source.RequiredCapabilities != `["core.v1","indexes.v1","ttl.v1"]` && m.Source.RequiredCapabilities != migrationCapabilities) || !descriptionOK(m.Source.Description) || !descriptionOK(m.Description) || m.OmittedExpired < 0 || m.OmittedExpired > t.MaxRecords-m.Records || m.RedactedFields < 0 || m.ProtectedPolicy == "ciphertext" && (m.OmittedExpired != 0 || m.RedactedFields != 0) {
		return out, rejection("EDB_EXPORT_MANIFEST")
	}
	if m.Version != 1 || m.ID != t.ExpectedID || m.Kind != "ioedb-logical" || !m.Complete || !m.Source.DatabaseID.Valid() || !m.Source.GenerationID.Valid() || m.Source.FormatVersion != 4 || m.Reference.IsZero() || m.Records < 0 || m.Records > t.MaxRecords || m.Bytes < 0 || m.Bytes > t.MaxBytes || m.OrdinaryDataPolicy != "private-local-cleartext" || m.RecoveryComplete && (m.ProtectedPolicy != "ciphertext" || m.Namespace != "" || m.Collection != "" || len(m.OmittedCatalog) > 0) || m.ProtectedPolicy != "redacted" && m.ProtectedPolicy != "ciphertext" || len(m.Contracts) < 1 || len(m.Contracts) > 128 {
		return out, rejection("EDB_EXPORT_MANIFEST")
	}
	omissions := map[string]bool{}
	for _, name := range m.OmittedCatalog {
		if omissions[name] || name != "migration-ledger" && name != "unselected-scopes" {
			return out, rejection("EDB_EXPORT_MANIFEST")
		}
		omissions[name] = true
	}
	if omissions["unselected-scopes"] != (m.Namespace != "" || m.Collection != "") || omissions["migration-ledger"] != (m.Source.RequiredCapabilities == migrationCapabilities && !m.RecoveryComplete) || len(m.Ledger) > 0 && !m.RecoveryComplete {
		return out, rejection("EDB_EXPORT_MANIFEST")
	}
	if m.RecoveryComplete != (m.ProtectedPolicy == "ciphertext" && m.Namespace == "" && m.Collection == "" && len(m.OmittedCatalog) == 0) {
		return out, rejection("EDB_EXPORT_INCOMPLETE")
	}
	if len(m.Ledger) > maxMigrationEntries {
		return out, rejection("EDB_MIGRATION_LEDGER_LIMIT")
	}
	if m.RecoveryComplete && (m.Source.RequiredCapabilities == migrationCapabilities) != (len(m.Ledger) > 0) {
		return out, rejection("EDB_EXPORT_INCOMPLETE")
	}
	for _, entry := range m.Ledger {
		if e := validateAppliedMigration(entry, m.Source.DatabaseID); e != nil {
			return out, e
		}
	}
	f, e := a.OpenReadFile("records.ndjson")
	if e != nil {
		return out, e
	}
	h := sha256.New()
	n, e := io.Copy(h, io.LimitReader(artifactContextReader{ctx, f}, t.MaxBytes+1))
	ce := f.Close()
	if e == nil {
		e = ce
	}
	if e != nil || n != m.Bytes || hex.EncodeToString(h.Sum(nil)) != m.RecordsSHA256 {
		return out, rejection("EDB_ARTIFACT_DIGEST")
	}
	expected, e := Compose(t.Options.Manifest)
	if e != nil {
		return out, e
	}
	defs := Manifest{}
	contracts := map[string]catalogCollection{}
	claims := map[string]string{}
	claim := func(kind, id, name string) bool {
		k := kind + "/" + id
		if previous, ok := claims[k]; ok {
			return previous == name && kind == "namespace"
		}
		claims[k] = name
		return true
	}
	for _, b := range m.Contracts {
		name := b.Def.Namespace + "/" + b.Def.Name
		if m.Namespace != "" && m.Namespace != b.Def.Namespace || m.Collection != "" && m.Collection != b.Def.Name || !claim("namespace", b.NamespaceID.String(), b.Def.Namespace) || !claim("collection", b.ID.String(), name) || !claim("schema", b.SchemaID.String(), name) {
			return out, rejection("EDB_EXPORT_MANIFEST")
		}
		for path, id := range b.Fields {
			if !claim("field", id.String(), name+"/"+path) {
				return out, rejection("EDB_EXPORT_MANIFEST")
			}
		}
		for key, index := range b.Indexes {
			if !claim("index", index.ID.String(), name+"/"+key) {
				return out, rejection("EDB_EXPORT_MANIFEST")
			}
		}
		if _, exists := contracts[name]; exists {
			return out, rejection("EDB_EXPORT_MANIFEST")
		}
		if e := validatePortableContract(b); e != nil {
			return out, e
		}
		if !b.ID.Valid() || !b.NamespaceID.Valid() || !b.SchemaID.Valid() || b.Physical != "c_"+hex.EncodeToString(b.ID[:]) {
			return out, rejection("EDB_EXPORT_MANIFEST")
		}
		d, e := bindDescriptor(b.Def.Schema, t.Options.Registry, nil)
		if e != nil {
			return out, e
		}
		b.Def.Schema = d
		contracts[name] = b
		defs.collections = append(defs.collections, b.Def)
	}
	defs, e = Compose(defs)
	if e != nil || defs.Fingerprint() != expected.Fingerprint() {
		return out, rejection("EDB_SCHEMA_MISMATCH")
	}
	required := protectedPurposes(contracts)
	snapshot := KeySnapshot{}
	if m.ProtectedPolicy == "ciphertext" && len(required) > 0 {
		if t.Options.KeyProvider == nil {
			return out, rejection("EDB_KEY_UNAVAILABLE")
		}
		snapshot, e = providerSnapshot(ctx, t.Options.KeyProvider)
		if e == nil {
			snapshot, e = freezeKeys(snapshot, required)
		}
		if e != nil {
			return out, e
		}
		defer eraseSnapshot(&snapshot)
	}
	seen := map[string]bool{}
	keys := map[KeyID]bool{}
	redacted := 0
	e = walkExport(ctx, a, m, t.MaxBytes, func(r PortableRecord) error {
		b, ok := contracts[r.Namespace+"/"+r.Collection]
		if !ok || !r.ID.Valid() || !r.Revision.Valid() || r.Revision.generation != m.Source.GenerationID || r.SchemaVersion != b.Def.Schema.Version || r.CreatedAt <= 0 || r.UpdatedAt < r.CreatedAt || r.UpdatedAt > 253402300799999999 || r.ExpiresAt != nil && (*r.ExpiresAt <= 0 || *r.ExpiresAt > 253402300799999999) {
			return rejection("EDB_EXPORT_RECORD")
		}
		if e := validatePortableEnvelope(b, r); e != nil {
			return e
		}
		key := r.Namespace + "/" + r.Collection + "/" + r.ID.String()
		if seen[key] {
			return rejection("EDB_EXPORT_DUPLICATE")
		}
		seen[key] = true
		v, e := strictJSON(r.Payload)
		if e != nil {
			return e
		}
		values, ok := v.(map[string]any)
		if !ok {
			return rejection("EDB_EXPORT_RECORD")
		}
		if m.ProtectedPolicy == "ciphertext" {
			if len(r.Redacted) > 0 {
				return rejection("EDB_EXPORT_RECORD")
			}
			canonical, e := canonicalCandidate(r.Payload, b.Def.Schema, false)
			if e != nil || !bytes.Equal(canonical, r.Payload) {
				return rejection("EDB_EXPORT_RECORD")
			}
			if e = walkProtectedValues(values, b.Def.Schema.Fields, func(f fieldDescriptor, wire string) (string, error) {
				raw, e := openProtectedFor(m.Source, b, r.ID, f, wire, snapshot)
				for i := range raw {
					raw[i] = 0
				}
				return wire, e
			}); e != nil {
				return e
			}
			return collectLogicalKeys(values, b.Def.Schema.Fields, keys)
		}
		if r.ExpiresAt != nil && *r.ExpiresAt <= m.Reference.UnixMicro() {
			return rejection("EDB_EXPORT_RECORD")
		}
		unique := map[string]bool{}
		for _, path := range r.Redacted {
			if unique[path] {
				return rejection("EDB_EXPORT_RECORD")
			}
			unique[path] = true
			if _, e = protectedField(b.Def.Schema.Fields, path); e != nil {
				return e
			}
			if logicalPathPresent(values, path) {
				return rejection("EDB_EXPORT_RECORD")
			}
		}
		// Ordinary payloads still require validation. Only explicitly redacted required
		// protected leaves are relaxed; import must reprovision them against full schema.
		desc := redactedDescriptor(b.Def.Schema, unique)
		canonical, e := canonicalCandidate(r.Payload, desc, false)
		if e != nil || !bytes.Equal(canonical, r.Payload) {
			return rejection("EDB_EXPORT_RECORD")
		}
		if e = walkProtectedValues(values, b.Def.Schema.Fields, func(fieldDescriptor, string) (string, error) { return "", rejection("EDB_EXPORT_REDACTION") }); e != nil {
			return e
		}
		redacted += len(unique)
		return nil
	})
	if e != nil {
		return out, e
	}
	if redacted != m.RedactedFields || hashSortedKeys(keys) != hash(m.RequiredKeys) {
		return out, rejection("EDB_EXPORT_MANIFEST")
	}
	m.Contracts = m.Contracts[:0]
	for _, b := range contracts {
		m.Contracts = append(m.Contracts, b)
	}
	out = VerifiedExport{path: path, digest: t.ExpectedManifestSHA256, manifest: m}
	return out, nil
}
func eraseSnapshot(s *KeySnapshot) {
	for i := range s.Keys {
		for j := range s.Keys[i].Bytes {
			s.Keys[i].Bytes[j] = 0
		}
	}
}
func hashSortedKeys(keys map[KeyID]bool) string {
	a := make([]KeyID, 0, len(keys))
	for k := range keys {
		a = append(a, k)
	}
	sort.Slice(a, func(i, j int) bool { return a[i].String() < a[j].String() })
	if len(a) == 0 {
		return hash([]KeyID(nil))
	}
	return hash(a)
}
func logicalPathPresent(m map[string]any, path string) bool {
	parts := strings.Split(path, ".")
	for i, name := range parts {
		v, ok := m[name]
		if !ok {
			return false
		}
		if i == len(parts)-1 {
			return true
		}
		m, _ = v.(map[string]any)
	}
	return false
}
func redactedDescriptor(d descriptor, redacted map[string]bool) descriptor {
	var visit func([]fieldDescriptor) []fieldDescriptor
	visit = func(in []fieldDescriptor) []fieldDescriptor {
		out := append([]fieldDescriptor(nil), in...)
		for i := range out {
			if redacted[out[i].Path] {
				out[i].Required = false
			}
			out[i].Children = visit(out[i].Children)
		}
		return out
	}
	d.Fields = visit(d.Fields)
	d.validatorRuntime = nil
	d.Validator = ""
	d.ValidatorVersion = 0
	return d
}
func walkProtectedValues(m map[string]any, fields []fieldDescriptor, fn func(fieldDescriptor, string) (string, error)) error {
	for _, f := range fields {
		name := leaf(f.Path)
		v, ok := m[name]
		if !ok || v == nil {
			continue
		}
		if f.Kind == "protected" {
			wire, ok := v.(string)
			if !ok {
				return rejection("EDB_PROTECTED_ENVELOPE")
			}
			wire, e := fn(f, wire)
			if e != nil {
				return e
			}
			m[name] = wire
		} else if f.Kind == "object" {
			if nested, ok := v.(map[string]any); ok {
				if e := walkProtectedValues(nested, f.Children, fn); e != nil {
					return e
				}
			}
		}
	}
	return nil
}

func validatePortableContract(b catalogCollection) error {
	seen := map[FieldID]bool{}
	count := 0
	if e := visitFields(b.Def.Schema.Fields, func(f fieldDescriptor) error {
		id, ok := b.Fields[f.Path]
		if !ok || !id.Valid() || seen[id] {
			return rejection("EDB_EXPORT_MANIFEST")
		}
		seen[id] = true
		count++
		return nil
	}); e != nil {
		return e
	}
	if count != len(b.Fields) || len(b.Indexes) != len(b.Def.Schema.Indexes) {
		return rejection("EDB_EXPORT_MANIFEST")
	}
	for _, spec := range b.Def.Schema.Indexes {
		x, ok := b.Indexes[spec.Name]
		if !ok || !x.ID.Valid() || x.Physical != "i_"+hex.EncodeToString(x.ID[:]) || hash(x.Spec) != hash(spec) {
			return rejection("EDB_EXPORT_MANIFEST")
		}
	}
	fp := hash(struct {
		Schema descriptor
		ID     SchemaID
		Fields map[string]FieldID
	}{semantic(b.Def.Schema), b.SchemaID, b.Fields})
	if fp != b.Fingerprint {
		return rejection("EDB_EXPORT_MANIFEST")
	}
	return nil
}
