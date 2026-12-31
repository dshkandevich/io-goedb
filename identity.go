package ioedb

import "github.com/dshkandevich/io-goedb/internal/identity"

type databaseIDKind = identity.DatabaseKind
type storageGenerationKind = identity.StorageGenerationKind

// DatabaseID identifies a database independently of its location.
type DatabaseID = identity.ID[databaseIDKind]

// StorageGenerationID fences a future authorized restore activation.
type StorageGenerationID = identity.ID[storageGenerationKind]

// NewDatabaseID generates a database identity using CSPRNG-backed UUIDv7.
func NewDatabaseID() (DatabaseID, error) { return identity.New[databaseIDKind]() }

// ParseDatabaseID validates RFC version/variant and parses UUID text.
func ParseDatabaseID(s string) (DatabaseID, error) { return identity.Parse[databaseIDKind](s) }

// NewStorageGenerationID generates a new storage generation identity.
func NewStorageGenerationID() (StorageGenerationID, error) {
	return identity.New[storageGenerationKind]()
}

// ParseStorageGenerationID validates and parses a storage generation identity.
func ParseStorageGenerationID(s string) (StorageGenerationID, error) {
	return identity.Parse[storageGenerationKind](s)
}
