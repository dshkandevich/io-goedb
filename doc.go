// Package ioedb is an experimental embedded document database for Go, using owned
// SQLite storage, explicit typed schemas, bounded queries and guarded mutations.
// Protected fields use opaque values and explicit Seal/Reveal with an injected,
// independently accountable key policy. The application owns authorization and
// production key provisioning. No release stability or security certification is
// implied; see the current task reports for verified scope and limitations.
package ioedb
