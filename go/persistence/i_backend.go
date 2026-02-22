package persistence

import "github.com/FriedJannik/json-versioner/go/types"

type IBackend interface {
	CreateNewDocument(identifier string, document any, author string, message string) error // Creates a new document with the given identifier
	GetCurrentActiveVersion(identifier string) (any, error)                                 // Retrieves the current active version of the document with the given identifier
	GetActiveVersionList(identifier string) ([]types.VersionMetadata, error)                // Retrieves the list of active versions for the document with the given identifier
	StoreNewVersion(identifier string, document any) error                                  // Stores a new version of the document with the given identifier
	MarkVersionAsDeleted(identifier string, versionID string) error                         // Marks a specific version of the document as deleted
	GetArchivedVersions(identifier string) ([]types.VersionMetadata, error)                 // Retrieves the list of archived versions for the document with the given identifier
	GetAllArchivedVersions(identifier string) ([]any, error)                                // Retrieves all archived version of the document with the given identifier
	GetSpecificArchivedVersion(identifier string, versionID string) (any, error)            // Retrieves a specific archived version of the document with the given identifier
}
