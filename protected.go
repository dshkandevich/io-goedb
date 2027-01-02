package ioedb

import (
	"encoding/base64"
	"encoding/json"
	"reflect"
)

// Protected is an opaque authenticated value. Its zero value is explicitly
// uninitialized. Only Seal constructs it; Reveal is deliberate application access.
// Formatting and ordinary JSON never include ciphertext, keys or plaintext.
type Protected[T any] struct{ wire string }

func (p Protected[T]) Initialized() bool { return p.wire != "" }
func (p Protected[T]) String() string {
	if !p.Initialized() {
		return "Protected[uninitialized]"
	}
	return "Protected[opaque]"
}
func (p Protected[T]) GoString() string { return p.String() }
func (p Protected[T]) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Protected   bool `json:"protected"`
		Initialized bool `json:"initialized"`
	}{true, p.Initialized()})
}
func (*Protected[T]) UnmarshalJSON([]byte) error     { return rejection("EDB_PROTECTED_INPUT") }
func (Protected[T]) protectedLogical() reflect.Type  { return reflect.TypeFor[T]() }
func (p Protected[T]) protectedWire() string         { return p.wire }
func (p *Protected[T]) setProtectedWire(wire string) { p.wire = wire }

type protectedValue interface {
	protectedLogical() reflect.Type
	protectedWire() string
}

var protectedType = reflect.TypeFor[protectedValue]()

type protectedSpec struct {
	Version            uint32
	Algorithm, Purpose string
	Logical            fieldDescriptor
}

func validProtectedSpec(p *protectedSpec) bool {
	return p != nil && p.Version == 1 && p.Algorithm == "AES-256-GCM" && validKey(p.Purpose) && p.Logical.Kind != "protected"
}

// Ciphertext is a bounded base64 wire envelope; it is never ordinary public JSON.
func protectedEnvelope(wire any) ([]byte, error) {
	s, ok := wire.(string)
	if !ok || len(s) > MaxDocumentBytes {
		return nil, rejection("EDB_PROTECTED_ENVELOPE")
	}
	b, e := base64.StdEncoding.Strict().DecodeString(s)
	if e != nil || base64.StdEncoding.EncodeToString(b) != s || len(b) < 1+16+12+16 || len(b) > MaxDocumentBytes || b[0] != 1 {
		return nil, rejection("EDB_PROTECTED_ENVELOPE")
	}
	return b, nil
}
