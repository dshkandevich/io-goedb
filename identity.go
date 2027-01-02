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

// NamespaceID is a typed UUIDv7 service identity.
type NamespaceID = identity.ID[identity.NamespaceKind]

// NewNamespaceID generates a CSPRNG-backed UUIDv7.
func NewNamespaceID() (NamespaceID, error) { return identity.New[identity.NamespaceKind]() }

// ParseNamespaceID validates and parses a UUIDv7.
func ParseNamespaceID(s string) (NamespaceID, error) {
	return identity.Parse[identity.NamespaceKind](s)
}

// CollectionID is a typed UUIDv7 service identity.
type CollectionID = identity.ID[identity.CollectionKind]

// NewCollectionID generates a CSPRNG-backed UUIDv7.
func NewCollectionID() (CollectionID, error) { return identity.New[identity.CollectionKind]() }

// ParseCollectionID validates and parses a UUIDv7.
func ParseCollectionID(s string) (CollectionID, error) {
	return identity.Parse[identity.CollectionKind](s)
}

// SchemaID is a typed UUIDv7 service identity.
type SchemaID = identity.ID[identity.SchemaKind]

// NewSchemaID generates a CSPRNG-backed UUIDv7.
func NewSchemaID() (SchemaID, error) { return identity.New[identity.SchemaKind]() }

// ParseSchemaID validates and parses a UUIDv7.
func ParseSchemaID(s string) (SchemaID, error) { return identity.Parse[identity.SchemaKind](s) }

// FieldID is a typed UUIDv7 service identity.
type FieldID = identity.ID[identity.FieldKind]

// NewFieldID generates a CSPRNG-backed UUIDv7.
func NewFieldID() (FieldID, error) { return identity.New[identity.FieldKind]() }

// ParseFieldID validates and parses a UUIDv7.
func ParseFieldID(s string) (FieldID, error) { return identity.Parse[identity.FieldKind](s) }

// RecordID is a typed UUIDv7 service identity.
type RecordID = identity.ID[identity.RecordKind]

// NewRecordID generates a CSPRNG-backed UUIDv7.
func NewRecordID() (RecordID, error) { return identity.New[identity.RecordKind]() }

// ParseRecordID validates and parses a UUIDv7.
func ParseRecordID(s string) (RecordID, error) { return identity.Parse[identity.RecordKind](s) }

// OperationID is a typed UUIDv7 service identity.
type OperationID = identity.ID[identity.OperationKind]

// NewOperationID generates a CSPRNG-backed UUIDv7.
func NewOperationID() (OperationID, error) { return identity.New[identity.OperationKind]() }

// ParseOperationID validates and parses a UUIDv7.
func ParseOperationID(s string) (OperationID, error) {
	return identity.Parse[identity.OperationKind](s)
}

// IndexID identifies one declared native index.
type IndexID = identity.ID[identity.IndexKind]

func NewIndexID() (IndexID, error)           { return identity.New[identity.IndexKind]() }
func ParseIndexID(s string) (IndexID, error) { return identity.Parse[identity.IndexKind](s) }

type backupKind struct{}

// BackupID identifies an immutable artifact and publication reconciliation.
type BackupID = identity.ID[backupKind]

func NewBackupID() (BackupID, error) { return identity.New[backupKind]() }
