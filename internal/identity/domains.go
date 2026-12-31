package identity

// Domain markers are shared by root and the storage engine to avoid cycles.
type DatabaseKind struct{}
type StorageGenerationKind struct{}

type DatabaseID = ID[DatabaseKind]
type StorageGenerationID = ID[StorageGenerationKind]

func NewDatabaseID() (DatabaseID, error)                   { return New[DatabaseKind]() }
func NewStorageGenerationID() (StorageGenerationID, error) { return New[StorageGenerationKind]() }

type NamespaceKind struct{}

type CollectionKind struct{}

type SchemaKind struct{}

type FieldKind struct{}

type RecordKind struct{}

type OperationKind struct{}

type ActorKind struct{}

type IndexKind struct{}
