package codexsdk

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// createOutputSchemaFile writes a JSON schema to a temporary file and returns
// the file path and a cleanup function. If schema is nil, it returns an empty
// path and a no-op cleanup.
func createOutputSchemaFile(schema interface{}) (path string, cleanup func(), err error) {
	noop := func() {}

	if schema == nil {
		return "", noop, nil
	}

	if !isPlainObject(schema) {
		return "", noop, fmt.Errorf("outputSchema must be a plain JSON object")
	}

	schemaDir, err := os.MkdirTemp("", "codex-output-schema-")
	if err != nil {
		return "", noop, fmt.Errorf("failed to create temp directory: %w", err)
	}

	cleanup = func() {
		_ = os.RemoveAll(schemaDir)
	}

	schemaPath := filepath.Join(schemaDir, "schema.json")
	data, err := json.Marshal(schema)
	if err != nil {
		cleanup()
		return "", noop, fmt.Errorf("failed to marshal schema: %w", err)
	}

	if err := os.WriteFile(schemaPath, data, 0o644); err != nil {
		cleanup()
		return "", noop, fmt.Errorf("failed to write schema file: %w", err)
	}

	return schemaPath, cleanup, nil
}
