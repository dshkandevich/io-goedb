package identity

import (
	"encoding/json"
	"strings"
	"testing"
)

type testKind struct{}

func TestUUIDv7(t *testing.T) {
	seen := map[ID[testKind]]bool{}
	for range 256 {
		id, e := New[testKind]()
		if e != nil || !id.Valid() || seen[id] {
			t.Fatalf("generation: %v", e)
		}
		seen[id] = true
		parsed, e := Parse[testKind](strings.ToUpper(id.String()))
		if e != nil || parsed != id {
			t.Fatal("text roundtrip")
		}
		b, e := json.Marshal(id)
		if e != nil {
			t.Fatal(e)
		}
		var other ID[testKind]
		if e = json.Unmarshal(b, &other); e != nil || other != id {
			t.Fatal("JSON roundtrip")
		}
		raw, e := id.MarshalBinary()
		if e != nil || len(raw) != 16 {
			t.Fatal("binary")
		}
		if e = other.UnmarshalBinary(raw); e != nil || other != id {
			t.Fatal("binary roundtrip")
		}
	}
	for _, s := range []string{"", "00000000-0000-0000-0000-000000000000", "019b0000-0000-4000-8000-000000000000", "019b0000-0000-7000-c000-000000000000", "019b0000_0000-7000-8000-000000000000", "019b0000-0000-7000-8000-00000000000z"} {
		if _, e := Parse[testKind](s); e == nil {
			t.Fatal("accepted invalid ID")
		}
	}
	var id ID[testKind]
	if id.UnmarshalBinary(make([]byte, 16)) == nil || id.UnmarshalBinary(make([]byte, 15)) == nil {
		t.Fatal("invalid binary accepted")
	}
	for _, b := range []string{"null", "123", "\"bad\""} {
		if json.Unmarshal([]byte(b), &id) == nil {
			t.Fatal("invalid JSON accepted")
		}
	}
}
