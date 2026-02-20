package codexsdk

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestCreateOutputSchemaFile_NilSchema(t *testing.T) {
	path, cleanup, err := createOutputSchemaFile(nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer cleanup()
	if path != "" {
		t.Fatalf("expected empty path, got %q", path)
	}
}

func TestCreateOutputSchemaFile_WritesSchemaJSON(t *testing.T) {
	schema := map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"name": map[string]interface{}{"type": "string"},
		},
	}

	path, cleanup, err := createOutputSchemaFile(schema)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer cleanup()

	if path == "" {
		t.Fatal("expected non-empty path")
	}

	if filepath.Base(path) != "schema.json" {
		t.Fatalf("expected schema.json, got %s", filepath.Base(path))
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read schema file: %v", err)
	}

	var parsed map[string]interface{}
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("failed to parse schema JSON: %v", err)
	}

	if parsed["type"] != "object" {
		t.Fatalf("expected type=object, got %v", parsed["type"])
	}
}

func TestCreateOutputSchemaFile_CleanupRemovesDir(t *testing.T) {
	schema := map[string]interface{}{"type": "string"}

	path, cleanup, err := createOutputSchemaFile(schema)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	dir := filepath.Dir(path)
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		t.Fatal("temp dir should exist before cleanup")
	}

	cleanup()

	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatal("temp dir should not exist after cleanup")
	}
}

func TestCreateOutputSchemaFile_RejectsNonObject(t *testing.T) {
	_, _, err := createOutputSchemaFile("not an object")
	if err == nil {
		t.Fatal("expected error for non-object schema")
	}
	if err.Error() != "outputSchema must be a plain JSON object" {
		t.Fatalf("unexpected error message: %v", err)
	}
}

func TestCreateOutputSchemaFile_RejectsArray(t *testing.T) {
	_, _, err := createOutputSchemaFile([]interface{}{"a", "b"})
	if err == nil {
		t.Fatal("expected error for array schema")
	}
}

func TestCreateOutputSchemaFile_AcceptsTypedMap(t *testing.T) {
	schema := map[string]string{
		"type": "object",
	}
	path, cleanup, err := createOutputSchemaFile(schema)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer cleanup()
	if path == "" {
		t.Fatal("expected non-empty path")
	}
}

func TestCreateOutputSchemaFile_NilCleanupIsSafe(t *testing.T) {
	_, cleanup, _ := createOutputSchemaFile(nil)
	// Should not panic
	cleanup()
	cleanup()
}
