package runtime

import (
	"errors"
	edb "github.com/dshkandevich/io-goedb"
	config "gitlab.p0w.ru/adm/go-libs/go-ioconfig"
	"path/filepath"
)

// Settings is an application composition example, never root discovery.
// Manifest, registry and key provider are explicit independent application inputs.
type Settings struct {
	Path    string `yaml:"path"`
	Readers int    `yaml:"readers"`
}

func MapSnapshot(s *config.Snapshot[Settings], base edb.Options) (string, edb.Options, error) {
	if s == nil {
		return "", edb.Options{}, errors.New("missing configuration snapshot")
	}
	v := s.Value()
	if v.Readers == 0 {
		v.Readers = 2
	}
	if !filepath.IsAbs(v.Path) || filepath.Clean(v.Path) != v.Path || v.Readers < 1 || v.Readers > 8 || base.Readers != 0 && base.Readers != v.Readers || base.Resources.Profile != "" && base.Resources.Profile != "Balanced" && base.Resources.Profile != "Custom" {
		return "", edb.Options{}, errors.New("invalid or conflicting database settings")
	}
	base.Readers = v.Readers
	return v.Path, base, nil
}

// SameSettings classifies this example's effective settings. Every change needs
// restart; schema/crypto/durability replacement separately requires maintenance.
func SameSettings(a, b *config.Snapshot[Settings]) bool {
	pa, oa, ea := MapSnapshot(a, edb.Options{})
	pb, ob, eb := MapSnapshot(b, edb.Options{})
	return ea == nil && eb == nil && pa == pb && oa.Readers == ob.Readers
}
