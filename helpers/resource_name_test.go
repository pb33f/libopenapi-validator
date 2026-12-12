// Copyright 2023-2026 Princess Beef Heavy Industries, LLC / Dave Shanley
// SPDX-License-Identifier: MIT

package helpers

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/pb33f/jsonschema/v6"
	"github.com/pb33f/testify/assert"
	"github.com/pb33f/testify/require"
)

// The derived name must be the URL the compiler derives itself, so schema locations and errors do not change.
func TestAbsoluteResourceName_MatchesCompilerDerivation(t *testing.T) {
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader([]byte(`{"type": "string"}`)))
	require.NoError(t, err)
	compiler := jsonschema.NewCompiler()
	require.NoError(t, compiler.AddResource("schema.json", doc))
	derived, err := compiler.Compile("schema.json")
	require.NoError(t, err)

	compiled, err := NewCompiledSchemaWithVersion("schema.json", []byte(`{"type": "string"}`), nil, 3.1)
	require.NoError(t, err)
	assert.Equal(t, derived.Location, compiled.Location)

	err = compiled.Validate(1)
	require.Error(t, err)
	assert.Equal(t, derived.Validate(1).Error(), err.Error())
}

func TestAbsoluteResourceName_LeavesQualifiedNamesUnchanged(t *testing.T) {
	for _, name := range []string{"", "https://example.com/schema.json", "schema.json#/defs/a", "urn:example:schema"} {
		assert.Equal(t, name, absoluteResourceName(name))
	}
	abs := absoluteResourceName("schema.json")
	assert.Contains(t, abs, "file://")
	path := abs[len("file://"):]
	assert.Equal(t, path, absoluteResourceName(path), "an absolute path is returned unchanged")
}

func TestAbsoluteResourceName_NetworkShare(t *testing.T) {
	const path = `\\server\share\dir\schema.json`
	original := absolutePath
	absolutePath = func(string) (string, error) { return path, nil }
	t.Cleanup(func() { absolutePath = original })

	// On Windows the two separators after file:/// identify the network share.
	assert.Equal(t, "file:///"+filepath.ToSlash(path), absoluteResourceName("schema.json"))
}

// When the working directory cannot be read, the name is passed through and the compiler reports the problem.
func TestAbsoluteResourceName_KeepsNameWhenPathFails(t *testing.T) {
	original := absolutePath
	absolutePath = func(string) (string, error) { return "", errors.New("no working directory") }
	defer func() { absolutePath = original }()
	assert.Equal(t, "schema.json", absoluteResourceName("schema.json"))
}

// chdirInto makes dir/name the working directory for the rest of the test.
func chdirInto(t *testing.T, name string) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), name)
	require.NoError(t, os.Mkdir(dir, 0o755))
	t.Chdir(dir)
}

// The compiler splits a URL at '#', so a working directory that holds one must keep the compiler's own derivation.
func TestNewCompiledSchema_WorkingDirectoryWithHash(t *testing.T) {
	chdirInto(t, "with#hash")

	assert.Equal(t, "schema.json", absoluteResourceName("schema.json"))

	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader([]byte(`{"type": "string"}`)))
	require.NoError(t, err)
	compiler := jsonschema.NewCompiler()
	require.NoError(t, compiler.AddResource("schema.json", doc))
	derived, err := compiler.Compile("schema.json")
	require.NoError(t, err)

	compiled, err := NewCompiledSchemaWithVersion("schema.json", []byte(`{"type": "string"}`), nil, 3.1)
	require.NoError(t, err)
	assert.Equal(t, derived.Location, compiled.Location)
	require.Error(t, compiled.Validate(1))
}

// A name the compiler cannot parse must reach the compiler unchanged, so it fails as it does without the derivation.
func TestNewCompiledSchema_InvalidEscapeStillFails(t *testing.T) {
	name := "invalid%zz/../schema.json"
	assert.Equal(t, name, absoluteResourceName(name))

	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader([]byte(`{"type": "string"}`)))
	require.NoError(t, err)
	baseErr := jsonschema.NewCompiler().AddResource(name, doc)
	require.Error(t, baseErr)

	_, err = NewCompiledSchemaWithVersion(name, []byte(`{"type": "string"}`), nil, 3.1)
	require.Error(t, err)
	assert.Contains(t, err.Error(), baseErr.Error())
}

// A working directory that does not form a valid URL leaves the name to the compiler, which reports it.
func TestNewCompiledSchema_WorkingDirectoryWithInvalidEscape(t *testing.T) {
	chdirInto(t, "pct%zz")

	assert.Equal(t, "schema.json", absoluteResourceName("schema.json"))

	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader([]byte(`{"type": "string"}`)))
	require.NoError(t, err)
	baseErr := jsonschema.NewCompiler().AddResource("schema.json", doc)
	require.Error(t, baseErr)

	_, err = NewCompiledSchemaWithVersion("schema.json", []byte(`{"type": "string"}`), nil, 3.1)
	require.Error(t, err)
	assert.Contains(t, err.Error(), baseErr.Error())
}
