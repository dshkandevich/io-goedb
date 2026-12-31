// Package identity provides the shared UUIDv7 representation for service IDs.
package identity

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"
)

var ErrInvalid = errors.New("ioedb: invalid UUIDv7")

// ID is an RFC 9562 UUIDv7 in standard binary order. K distinguishes domains.
// Its timestamp is neither commit ordering nor an authorization credential.
type ID[K any] [16]byte

// New uses CSPRNG entropy and the current Unix millisecond timestamp.
func New[K any]() (ID[K], error) {
	var id ID[K]
	if _, err := rand.Read(id[:]); err != nil {
		return id, err
	}
	ms := time.Now().UnixMilli()
	if ms < 0 || ms >= 1<<48 {
		return ID[K]{}, ErrInvalid
	}
	for i := 5; i >= 0; i-- {
		id[i] = byte(ms)
		ms >>= 8
	}
	id[6] = id[6]&15 | 0x70
	id[8] = id[8]&63 | 0x80
	return id, nil
}

func (id ID[K]) Valid() bool { return id[6]>>4 == 7 && id[8]>>6 == 2 }

func (id ID[K]) String() string {
	var b [36]byte
	hex.Encode(b[0:8], id[0:4])
	b[8] = '-'
	hex.Encode(b[9:13], id[4:6])
	b[13] = '-'
	hex.Encode(b[14:18], id[6:8])
	b[18] = '-'
	hex.Encode(b[19:23], id[8:10])
	b[23] = '-'
	hex.Encode(b[24:36], id[10:16])
	return string(b[:])
}

func Parse[K any](s string) (ID[K], error) {
	var id ID[K]
	if len(s) != 36 || s[8] != '-' || s[13] != '-' || s[18] != '-' || s[23] != '-' {
		return id, ErrInvalid
	}
	var raw [32]byte
	j := 0
	for i := range s {
		if i != 8 && i != 13 && i != 18 && i != 23 {
			raw[j] = s[i]
			j++
		}
	}
	if _, err := hex.Decode(id[:], raw[:]); err != nil || !id.Valid() {
		return ID[K]{}, ErrInvalid
	}
	return id, nil
}

func (id ID[K]) MarshalText() ([]byte, error) {
	if !id.Valid() {
		return nil, ErrInvalid
	}
	return []byte(id.String()), nil
}
func (id *ID[K]) UnmarshalText(b []byte) error {
	v, e := Parse[K](string(b))
	if e == nil {
		*id = v
	}
	return e
}
func (id ID[K]) MarshalJSON() ([]byte, error) {
	b, e := id.MarshalText()
	if e != nil {
		return nil, e
	}
	return json.Marshal(string(b))
}
func (id *ID[K]) UnmarshalJSON(b []byte) error {
	var s string
	if json.Unmarshal(b, &s) != nil {
		return ErrInvalid
	}
	return id.UnmarshalText([]byte(s))
}
func (id ID[K]) MarshalBinary() ([]byte, error) {
	if !id.Valid() {
		return nil, ErrInvalid
	}
	return append([]byte(nil), id[:]...), nil
}
func (id *ID[K]) UnmarshalBinary(b []byte) error {
	if len(b) != 16 {
		return ErrInvalid
	}
	var v ID[K]
	copy(v[:], b)
	if !v.Valid() {
		return ErrInvalid
	}
	*id = v
	return nil
}
