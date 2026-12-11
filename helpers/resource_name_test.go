// Copyright 2023-2026 Princess Beef Heavy Industries, LLC / Dave Shanley
// SPDX-License-Identifier: MIT

package helpers

import (
	"bytes"
	"errors"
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

// When the working directory cannot be read, the name is passed through and the compiler reports the problem.
func TestAbsoluteResourceName_KeepsNameWhenPathFails(t *testing.T) {
	original := absolutePath
	absolutePath = func(string) (string, error) { return "", errors.New("no working directory") }
	defer func() { absolutePath = original }()
	assert.Equal(t, "schema.json", absoluteResourceName("schema.json"))
}
