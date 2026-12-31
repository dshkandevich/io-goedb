package ioedb

import "github.com/dshkandevich/io-goedb/internal/identity"

type databaseIDKind struct{}
type storageGenerationKind struct{}

// DatabaseID identifies a database independently of its location.
type DatabaseID = identity.ID[databaseIDKind]

// StorageGenerationID fences a future authorized restore activation.
type StorageGenerationID = identity.ID[storageGenerationKind]

func NewDatabaseID() (DatabaseID, error)           { return identity.New[databaseIDKind]() }
func ParseDatabaseID(s string) (DatabaseID, error) { return identity.Parse[databaseIDKind](s) }
func NewStorageGenerationID() (StorageGenerationID, error) {
	return identity.New[storageGenerationKind]()
}
func ParseStorageGenerationID(s string) (StorageGenerationID, error) {
	return identity.Parse[storageGenerationKind](s)
}
