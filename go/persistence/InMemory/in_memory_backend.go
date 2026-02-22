package inmemory

import (
	"encoding/json"

	"github.com/FriedJannik/json-versioner/go/persistence"
	"github.com/FriedJannik/json-versioner/go/persistence/InMemory/errs"
	"github.com/FriedJannik/json-versioner/go/types"
)

const (
	InitialVersionDiffPlaceholder = "INITIAL_DIFF_PLACEHOLDER"
	UpdateVersionDiffPlaceholder  = "UPDATE_DIFF_PLACEHOLDER"
	UnknownAuthorPlaceholder      = "unknown"
	UpdateMessagePlaceholder      = "updated"
)

type DeletedObjects struct {
	BaseVersions    map[string]any
	Versions        map[string][]types.Version
	VersionContents map[string]map[string]any
}

type InMemoryBackend struct {
	// Add fields as necessary for in-memory storage
	BaseVersions    map[string]any
	Versions        map[string][]types.Version
	VersionContents map[string]map[string]any
	Deleted         *DeletedObjects
}

func NewInMemoryBackend() persistence.IBackend {
	return &InMemoryBackend{
		BaseVersions:    make(map[string]any),
		Versions:        make(map[string][]types.Version),
		VersionContents: make(map[string]map[string]any),
		Deleted: &DeletedObjects{
			BaseVersions:    make(map[string]any),
			Versions:        make(map[string][]types.Version),
			VersionContents: make(map[string]map[string]any),
		},
	}
}

func (b *InMemoryBackend) CreateNewDocument(identifier string, document any, author string, message string) error {
	if _, exists := b.BaseVersions[identifier]; exists {
		return errs.NewErrorDuplicate(identifier)
	}
	if _, exists := b.Deleted.BaseVersions[identifier]; exists {
		return errs.NewErrorDuplicate(identifier)
	}
	b.BaseVersions[identifier] = cloneAny(document)

	version := types.NewVersion(author, message, InitialVersionDiffPlaceholder)
	b.Versions[identifier] = []types.Version{version}
	b.VersionContents[identifier] = map[string]any{
		version.Metadata.VersionID: cloneAny(document),
	}

	return nil
}

func (b *InMemoryBackend) GetCurrentActiveVersion(identifier string) (any, error) {
	version, exists := b.BaseVersions[identifier]
	if !exists {
		return nil, errs.NewErrorNotFound(identifier)
	}

	return cloneAny(version), nil
}

func (b *InMemoryBackend) GetActiveVersionList(identifier string) ([]types.VersionMetadata, error) {
	if _, exists := b.BaseVersions[identifier]; !exists {
		return nil, errs.NewErrorNotFound(identifier)
	}

	versionHistory, exists := b.Versions[identifier]
	if !exists || len(versionHistory) == 0 {
		return nil, errs.NewErrorNotFound(identifier)
	}

	versions := make([]types.VersionMetadata, 0, len(versionHistory))
	for _, version := range versionHistory {
		versions = append(versions, version.Metadata)
	}

	return versions, nil
}

func (b *InMemoryBackend) StoreNewVersion(identifier string, document any) error {
	return b.StoreNewVersionWithMetadata(identifier, document, UnknownAuthorPlaceholder, UpdateMessagePlaceholder)
}

func (b *InMemoryBackend) StoreNewVersionWithMetadata(identifier string, document any, author string, message string) error {
	if _, exists := b.BaseVersions[identifier]; !exists {
		return errs.NewErrorNotFound(identifier)
	}

	b.BaseVersions[identifier] = cloneAny(document)

	newVersion := types.NewVersion(author, message, UpdateVersionDiffPlaceholder)
	b.Versions[identifier] = append(b.Versions[identifier], newVersion)

	if _, exists := b.VersionContents[identifier]; !exists {
		b.VersionContents[identifier] = make(map[string]any)
	}
	b.VersionContents[identifier][newVersion.Metadata.VersionID] = cloneAny(document)

	return nil
}

func (b *InMemoryBackend) MarkVersionAsDeleted(identifier string, versionID string) error {
	base, exists := b.BaseVersions[identifier]
	if !exists {
		return errs.NewErrorNotFound(identifier)
	}

	versions, exists := b.Versions[identifier]
	if !exists || len(versions) == 0 {
		return errs.NewErrorNotFound(identifier)
	}

	if versionID != "" {
		if !containsVersionID(versions, versionID) {
			return errs.NewErrorNotFound(versionID)
		}
	}

	b.Deleted.BaseVersions[identifier] = cloneAny(base)
	b.Deleted.Versions[identifier] = cloneVersionSlice(versions)
	b.Deleted.VersionContents[identifier] = cloneVersionContentMap(b.VersionContents[identifier])

	delete(b.BaseVersions, identifier)
	delete(b.Versions, identifier)
	delete(b.VersionContents, identifier)

	return nil
}

func (b *InMemoryBackend) GetArchivedVersions(identifier string) ([]types.VersionMetadata, error) {
	versions, exists := b.Deleted.Versions[identifier]
	if !exists || len(versions) == 0 {
		return nil, errs.NewErrorNotFound(identifier)
	}

	metadata := make([]types.VersionMetadata, 0, len(versions))
	for _, version := range versions {
		metadata = append(metadata, version.Metadata)
	}

	return metadata, nil
}

func (b *InMemoryBackend) GetAllArchivedVersions(identifier string) ([]any, error) {
	versions, exists := b.Deleted.Versions[identifier]
	if !exists || len(versions) == 0 {
		return nil, errs.NewErrorNotFound(identifier)
	}

	contentsByVersionID, exists := b.Deleted.VersionContents[identifier]
	if !exists {
		return nil, errs.NewErrorNotFound(identifier)
	}

	allVersions := make([]any, 0, len(versions))
	for _, version := range versions {
		content, exists := contentsByVersionID[version.Metadata.VersionID]
		if !exists {
			continue
		}
		allVersions = append(allVersions, cloneAny(content))
	}

	if len(allVersions) == 0 {
		return nil, errs.NewErrorNotFound(identifier)
	}

	return allVersions, nil
}

func (b *InMemoryBackend) GetSpecificArchivedVersion(identifier string, versionID string) (any, error) {
	contentsByVersionID, exists := b.Deleted.VersionContents[identifier]
	if !exists {
		return nil, errs.NewErrorNotFound(identifier)
	}

	content, exists := contentsByVersionID[versionID]
	if !exists {
		return nil, errs.NewErrorNotFound(versionID)
	}

	return cloneAny(content), nil
}

func containsVersionID(versions []types.Version, versionID string) bool {
	for _, version := range versions {
		if version.Metadata.VersionID == versionID {
			return true
		}
	}

	return false
}

func cloneVersionSlice(source []types.Version) []types.Version {
	cloned := make([]types.Version, len(source))
	copy(cloned, source)
	return cloned
}

func cloneVersionContentMap(source map[string]any) map[string]any {
	cloned := make(map[string]any, len(source))
	for versionID, content := range source {
		cloned[versionID] = cloneAny(content)
	}

	return cloned
}

func cloneAny(value any) any {
	if value == nil {
		return nil
	}

	bytes, err := json.Marshal(value)
	if err != nil {
		return value
	}

	var cloned any
	if err := json.Unmarshal(bytes, &cloned); err != nil {
		return value
	}

	return cloned
}
