package inmemory

import (
	"testing"

	"github.com/FriedJannik/json-versioner/go/persistence"
	"github.com/FriedJannik/json-versioner/go/persistence/InMemory/errs"
)

func TestCreateNewDocument(t *testing.T) {
	backend := setUp()
	demoData := generateDemoData()
	identifier := "my-identifier"
	err := backend.CreateNewDocument(identifier, demoData, "author", "message")
	if err != nil {
		t.Errorf("Error while creating Document caused Test to fail; %s", err.Error())
	}

	want := 1

	versions, err := backend.GetActiveVersionList(identifier)
	if err != nil {
		t.Errorf("Error while getting Document Versions caused Test to fail; %s", err.Error())
	}
	have := len(versions)

	if want != have {
		t.Errorf("Want: %d but got %d", want, have)
	}
}

func TestGetCurrentActiveVersion(t *testing.T) {
	backend := setUp()
	identifier := "my-identifier"
	demoData := generateDemoData()

	err := backend.CreateNewDocument(identifier, demoData, "author", "message")
	if err != nil {
		t.Fatalf("create document failed: %s", err.Error())
	}

	current, err := backend.GetCurrentActiveVersion(identifier)
	if err != nil {
		t.Fatalf("get current active version failed: %s", err.Error())
	}

	have, ok := current.(string)
	if !ok {
		t.Fatalf("expected current version to be string but got %T", current)
	}

	if have != demoData {
		t.Fatalf("want %s but got %s", demoData, have)
	}
}

func TestStoreNewVersionCreatesSecondVersion(t *testing.T) {
	backend := setUp()
	identifier := "my-identifier"

	err := backend.CreateNewDocument(identifier, generateDemoData(), "author", "message")
	if err != nil {
		t.Fatalf("create document failed: %s", err.Error())
	}

	updatedData := "{'test':'updated'}"
	err = backend.StoreNewVersion(identifier, updatedData)
	if err != nil {
		t.Fatalf("store new version failed: %s", err.Error())
	}

	versions, err := backend.GetActiveVersionList(identifier)
	if err != nil {
		t.Fatalf("get active versions failed: %s", err.Error())
	}

	if len(versions) != 2 {
		t.Fatalf("want 2 versions but got %d", len(versions))
	}

	current, err := backend.GetCurrentActiveVersion(identifier)
	if err != nil {
		t.Fatalf("get current active version failed: %s", err.Error())
	}

	have, ok := current.(string)
	if !ok {
		t.Fatalf("expected current version to be string but got %T", current)
	}

	if have != updatedData {
		t.Fatalf("want %s but got %s", updatedData, have)
	}
}

func TestArchiveAndRetrieveArchivedVersions(t *testing.T) {
	backend := setUp()
	identifier := "my-identifier"

	err := backend.CreateNewDocument(identifier, generateDemoData(), "author", "message")
	if err != nil {
		t.Fatalf("create document failed: %s", err.Error())
	}

	err = backend.StoreNewVersion(identifier, "{'test':'updated'}")
	if err != nil {
		t.Fatalf("store new version failed: %s", err.Error())
	}

	versions, err := backend.GetActiveVersionList(identifier)
	if err != nil {
		t.Fatalf("get active versions failed: %s", err.Error())
	}

	archiveVersionID := versions[1].VersionID
	err = backend.MarkVersionAsDeleted(identifier, archiveVersionID)
	if err != nil {
		t.Fatalf("mark version as deleted failed: %s", err.Error())
	}

	_, err = backend.GetCurrentActiveVersion(identifier)
	if err == nil || !errs.IsErrNotFound(err) {
		t.Fatalf("expected not found error for active version after archive")
	}

	archivedMetadata, err := backend.GetArchivedVersions(identifier)
	if err != nil {
		t.Fatalf("get archived versions failed: %s", err.Error())
	}
	if len(archivedMetadata) != 2 {
		t.Fatalf("want 2 archived metadata entries but got %d", len(archivedMetadata))
	}

	archivedSpecific, err := backend.GetSpecificArchivedVersion(identifier, archiveVersionID)
	if err != nil {
		t.Fatalf("get specific archived version failed: %s", err.Error())
	}

	have, ok := archivedSpecific.(string)
	if !ok {
		t.Fatalf("expected specific archived version to be string but got %T", archivedSpecific)
	}
	if have != "{'test':'updated'}" {
		t.Fatalf("want %s but got %s", "{'test':'updated'}", have)
	}

	archivedAll, err := backend.GetAllArchivedVersions(identifier)
	if err != nil {
		t.Fatalf("get all archived versions failed: %s", err.Error())
	}
	if len(archivedAll) != 2 {
		t.Fatalf("want 2 archived versions but got %d", len(archivedAll))
	}
}

func setUp() persistence.IBackend {
	return NewInMemoryBackend()
}

func generateDemoData() string {
	return "{'test':'test'}"
}
