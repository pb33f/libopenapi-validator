// Copyright 2023-2026 Princess Beef Heavy Industries, LLC / Dave Shanley
// SPDX-License-Identifier: MIT

package helpers

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"unicode"

	"github.com/pb33f/jsonschema/v6"
	"github.com/pb33f/testify/assert"
	"github.com/pb33f/testify/require"

	"github.com/pb33f/libopenapi-validator/config"
)

// A few simple JSON Schemas
const stringSchema = `{
  "type": "string",
  "format": "date",
  "minLength": 10
}`

const objectSchema = `{
  "type": "object",
  "title" : "Fish",
  "properties" : {
     "name" : {
	    "type": "string",
        "description": "The given name of the fish"
     },
	"name" : {
	    "type": "string",
		"format": "capital",
        "description": "The given name of the fish"
     },
     "species" : {
		"type" : "string",
		"enum" : [ "OTHER", "GUPPY", "PIKE", "BASS" ]
     }
  }
}`

func Test_SchemaWithNilOptions(t *testing.T) {
	jsch, err := NewCompiledSchema("test", []byte(stringSchema), nil)

	require.NoError(t, err, "Failed to compile Schema")
	require.NotNil(t, jsch, "Did not return a compiled schema")
}

func TestNewCompiledSchemaResourcesWithVersion(t *testing.T) {
	resources := map[string][]byte{
		"https://example.com/root.json": []byte(`{
		  "type": "object",
		  "properties": {
		    "name": { "$ref": "defs.json#/components/schemas/Name" }
		  }
		}`),
		"https://example.com/defs.json": []byte(`{
		  "components": {
		    "schemas": {
		      "Name": { "type": "string" }
		    }
		  }
		}`),
	}

	jsch, err := NewCompiledSchemaResourcesWithVersion(
		"https://example.com/root.json",
		resources,
		config.NewValidationOptions(),
		3.1,
	)

	require.NoError(t, err)
	require.NotNil(t, jsch)
	assert.NoError(t, jsch.Validate(map[string]any{"name": "ok"}))
	assert.Error(t, jsch.Validate(map[string]any{"name": 42}))
}

func TestNewCompiledSchemaResourcesWithVersion_InvalidResourceJSON(t *testing.T) {
	jsch, err := NewCompiledSchemaResourcesWithVersion(
		"https://example.com/root.json",
		map[string][]byte{"https://example.com/root.json": []byte(`{`)},
		config.NewValidationOptions(),
		3.1,
	)

	assert.Nil(t, jsch)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to unmarshal JSON schema resource")
}

func TestNewCompiledSchemaResourcesWithVersion_InvalidResourceName(t *testing.T) {
	jsch, err := NewCompiledSchemaResourcesWithVersion(
		"https://example.com/root.json",
		map[string][]byte{"%zz": []byte(`{}`)},
		config.NewValidationOptions(),
		3.1,
	)

	assert.Nil(t, jsch)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to add resource")
}

func TestNewCompiledSchemaWithVersion_InvalidResourceName(t *testing.T) {
	jsch, err := NewCompiledSchemaWithVersion(
		"%zz",
		[]byte(`{}`),
		config.NewValidationOptions(),
		3.1,
	)

	assert.Nil(t, jsch)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to add resource")
}

func TestNewCompiledSchemaResourcesWithVersion_CompileFailure(t *testing.T) {
	jsch, err := NewCompiledSchemaResourcesWithVersion(
		"https://example.com/root.json#/missing",
		map[string][]byte{"https://example.com/root.json": []byte(`{}`)},
		config.NewValidationOptions(),
		3.1,
	)

	assert.Nil(t, jsch)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "JSON schema compile failed")
}

func Test_SchemaWithDefaultOptions(t *testing.T) {
	valOptions := config.NewValidationOptions()
	jsch, err := NewCompiledSchema("test", []byte(stringSchema), valOptions)

	require.NoError(t, err, "Failed to compile Schema")
	require.NotNil(t, jsch, "Did not return a compiled schema")
}

func Test_SchemaWithOptions(t *testing.T) {
	valOptions := config.NewValidationOptions(
		config.WithFormatAssertions(),
		config.WithContentAssertions(),
		config.WithCustomFormat("capital", func(v any) error {
			s, ok := v.(string)
			if !ok {
				return fmt.Errorf("expected string")
			}

			if s == "" {
				return nil
			}

			r := []rune(s)[0]

			if !unicode.IsUpper(r) {
				return fmt.Errorf("expected first latter to be uppercase")
			}

			return nil
		}),
	)

	jsch, err := NewCompiledSchema("test", []byte(stringSchema), valOptions)

	require.NoError(t, err, "Failed to compile Schema")
	require.NotNil(t, jsch, "Did not return a compiled schema")
}

func Test_ObjectSchema(t *testing.T) {
	valOptions := config.NewValidationOptions()
	jsch, err := NewCompiledSchema("test", []byte(objectSchema), valOptions)

	require.NoError(t, err, "Failed to compile Schema")
	require.NotNil(t, jsch, "Did not return a compiled schema")
}

func Test_ValidJSONSchemaWithInvalidContent(t *testing.T) {
	// An example of a dubious JSON Schema
	const badSchema = `{
  "type": "you-dont-know-me",
  "format": "date",
  "minLength": 10
}`

	jsch, err := NewCompiledSchema("test", []byte(badSchema), nil)

	assert.Error(t, err, "Expected an error to be thrown")
	assert.Nil(t, jsch, "invalid schema compiled!")
}

func Test_MalformedSONSchema(t *testing.T) {
	// An example of a JSON schema with malformed JSON
	const badSchema = `{
  "type": "you-dont-know-me",
  "format": "date"
  "minLength": 10
}`

	jsch, err := NewCompiledSchema("test", []byte(badSchema), nil)

	assert.Error(t, err, "Expected an error to be thrown")
	assert.Nil(t, jsch, "invalid schema compiled!")
}

func Test_ValidJSONSchemaWithIncompleteContent(t *testing.T) {
	// An example of a dJSON schema with references to non-existent stuff
	const incompleteSchema = `{
  "type": "object",
  "title" : "unresolvable",
  "properties" : {
     "name" : {
	    "type": "string",
     },
     "species" : {
      "$ref": "#/$defs/speciesEnum"
     }
  }
}`

	jsch, err := NewCompiledSchema("test", []byte(incompleteSchema), nil)

	assert.Error(t, err, "Expected an error to be thrown")
	assert.Nil(t, jsch, "invalid schema compiled!")
}

// Additional comprehensive tests for version-aware schema compilation

func TestNewCompiledSchemaWithVersion_OpenAPIMode_Version30(t *testing.T) {
	schemaJSON := `{
		"type": "string",
		"nullable": true
	}`

	options := config.NewValidationOptions(
		config.WithOpenAPIMode(),
	)

	// Test version 3.0 (< 3.05)
	jsch, err := NewCompiledSchemaWithVersion("test", []byte(schemaJSON), options, 3.0)
	require.NoError(t, err, "Should compile OpenAPI 3.0 schema with nullable")
	require.NotNil(t, jsch, "Should return compiled schema")
}

func TestNewCompiledSchemaWithVersion_OpenAPIMode_Version31(t *testing.T) {
	schemaJSON := `{
		"type": "string"
	}`

	options := config.NewValidationOptions(
		config.WithOpenAPIMode(),
	)

	// Test version 3.1 (>= 3.05)
	jsch, err := NewCompiledSchemaWithVersion("test", []byte(schemaJSON), options, 3.1)
	require.NoError(t, err, "Should compile OpenAPI 3.1 schema")
	require.NotNil(t, jsch, "Should return compiled schema")
}

func TestNewCompiledSchemaWithVersion_OpenAPIMode_Version32(t *testing.T) {
	schemaJSON := `{
		"type": "string"
	}`

	options := config.NewValidationOptions(
		config.WithOpenAPIMode(),
	)

	// Test version 3.2 (>= 3.15)
	jsch, err := NewCompiledSchemaWithVersion("test", []byte(schemaJSON), options, 3.2)
	require.NoError(t, err, "Should compile OpenAPI 3.2 schema")
	require.NotNil(t, jsch, "Should return compiled schema")
}

func TestNewCompiledSchemaWithVersion_OpenAPIMode_Version32_NullableRejected(t *testing.T) {
	schemaJSON := `{
		"type": "string",
		"nullable": true
	}`

	options := config.NewValidationOptions(
		config.WithOpenAPIMode(),
	)

	// Test version 3.2 (>= 3.15) with nullable should fail (same as 3.1+)
	jsch, err := NewCompiledSchemaWithVersion("test", []byte(schemaJSON), options, 3.2)
	assert.Error(t, err, "Should fail for nullable in OpenAPI 3.2")
	assert.Nil(t, jsch, "Should not return compiled schema")
	assert.Contains(t, err.Error(), "The `nullable` keyword is not supported in OpenAPI 3.1+")
}

func TestNewCompiledSchemaWithVersion_OpenAPIMode_Version31_NullableRejected(t *testing.T) {
	schemaJSON := `{
		"type": "string",
		"nullable": true
	}`

	options := config.NewValidationOptions(
		config.WithOpenAPIMode(),
	)

	// Test version 3.1 (>= 3.05) with nullable should fail
	jsch, err := NewCompiledSchemaWithVersion("test", []byte(schemaJSON), options, 3.1)
	assert.Error(t, err, "Should fail for nullable in OpenAPI 3.1")
	assert.Nil(t, jsch, "Should not return compiled schema")
	assert.Contains(t, err.Error(), "The `nullable` keyword is not supported in OpenAPI 3.1+")
}

func TestNewCompiledSchemaWithVersion_OpenAPIMode_ScalarCoercion(t *testing.T) {
	schemaJSON := `{
		"type": "boolean"
	}`

	options := config.NewValidationOptions(
		config.WithOpenAPIMode(),
		config.WithScalarCoercion(),
	)

	// Test with scalar coercion enabled
	jsch, err := NewCompiledSchemaWithVersion("test", []byte(schemaJSON), options, 3.0)
	require.NoError(t, err, "Should compile with scalar coercion")
	require.NotNil(t, jsch, "Should return compiled schema")

	// Test that coercion works
	err = jsch.Validate("true")
	assert.NoError(t, err, "Should allow string 'true' for boolean with coercion")

	err = jsch.Validate("invalid")
	assert.Error(t, err, "Should reject invalid boolean string")
}

func TestNewCompiledSchemaWithVersion_OpenAPIMode_NoScalarCoercion(t *testing.T) {
	schemaJSON := `{
		"type": "boolean"
	}`

	options := config.NewValidationOptions(
		config.WithOpenAPIMode(),
	)

	// Test with scalar coercion disabled (default)
	jsch, err := NewCompiledSchemaWithVersion("test", []byte(schemaJSON), options, 3.0)
	require.NoError(t, err, "Should compile without scalar coercion")
	require.NotNil(t, jsch, "Should return compiled schema")

	// Test that coercion doesn't work
	err = jsch.Validate("true")
	assert.Error(t, err, "Should reject string 'true' for boolean without coercion")

	err = jsch.Validate(true)
	assert.NoError(t, err, "Should accept actual boolean value")
}

func TestNewCompiledSchemaWithVersion_NonOpenAPIMode(t *testing.T) {
	schemaJSON := `{
		"type": "string",
		"nullable": true
	}`

	options := config.NewValidationOptions()
	// OpenAPIMode is false by default

	// Test that OpenAPI keywords are ignored when not in OpenAPI mode
	jsch, err := NewCompiledSchemaWithVersion("test", []byte(schemaJSON), options, 3.0)
	require.NoError(t, err, "Should compile in non-OpenAPI mode")
	require.NotNil(t, jsch, "Should return compiled schema")

	// String values should pass when OpenAPI mode is disabled
	err = jsch.Validate("test")
	assert.NoError(t, err, "Should accept string values")

	// When OpenAPI mode is disabled, nullable is ignored by JSON Schema
	// The behavior with null depends on the JSON Schema version and mode
}

func TestTransformOpenAPI30Schema_ValidJSON(t *testing.T) {
	input := []byte(`{
		"type": "string",
		"nullable": true
	}`)

	result := transformOpenAPI30Schema(input)

	var schema map[string]interface{}
	err := json.Unmarshal(result, &schema)
	require.NoError(t, err, "Result should be valid JSON")

	// Check that nullable was transformed
	schemaType, ok := schema["type"]
	assert.True(t, ok, "Should have type field")

	typeArray, ok := schemaType.([]interface{})
	assert.True(t, ok, "Type should be an array")
	assert.Contains(t, typeArray, "string")
	assert.Contains(t, typeArray, "null")

	_, hasNullable := schema["nullable"]
	assert.False(t, hasNullable, "Should not have nullable field after transformation")
}

func TestTransformOpenAPI30Schema_InvalidJSON(t *testing.T) {
	input := []byte(`{invalid json}`)

	result := transformOpenAPI30Schema(input)

	// Should return original when invalid
	assert.Equal(t, input, result)
}

func TestTransformNullableInSchema_MapWithNullableTrue(t *testing.T) {
	schema := map[string]interface{}{
		"type":     "string",
		"nullable": true,
	}

	result := transformOAS30Keywords(schema)

	resultMap, ok := result.(map[string]interface{})
	require.True(t, ok)

	schemaType, ok := resultMap["type"]
	require.True(t, ok)

	typeArray, ok := schemaType.([]interface{})
	require.True(t, ok)
	assert.Contains(t, typeArray, "string")
	assert.Contains(t, typeArray, "null")

	_, hasNullable := resultMap["nullable"]
	assert.False(t, hasNullable)
}

func TestTransformNullableInSchema_MapWithNullableFalse(t *testing.T) {
	schema := map[string]interface{}{
		"type":     "string",
		"nullable": false,
	}

	result := transformOAS30Keywords(schema)

	resultMap, ok := result.(map[string]interface{})
	require.True(t, ok)

	// nullable: false should just remove nullable, keep type as is
	schemaType, ok := resultMap["type"]
	require.True(t, ok)
	assert.Equal(t, "string", schemaType)

	_, hasNullable := resultMap["nullable"]
	assert.False(t, hasNullable)
}

func TestTransformNullableInSchema_Array(t *testing.T) {
	schema := []interface{}{
		map[string]interface{}{
			"type":     "string",
			"nullable": true,
		},
		"other-item",
	}

	result := transformOAS30Keywords(schema)

	resultArray, ok := result.([]interface{})
	require.True(t, ok)
	assert.Len(t, resultArray, 2)

	firstItem, ok := resultArray[0].(map[string]interface{})
	require.True(t, ok)

	schemaType := firstItem["type"].([]interface{})
	assert.Contains(t, schemaType, "string")
	assert.Contains(t, schemaType, "null")

	_, hasNullable := firstItem["nullable"]
	assert.False(t, hasNullable)
}

func TestTransformNullableInSchema_OtherTypes(t *testing.T) {
	stringSchema := "string-value"
	result := transformOAS30Keywords(stringSchema)
	assert.Equal(t, stringSchema, result)

	numberSchema := 123
	result = transformOAS30Keywords(numberSchema)
	assert.Equal(t, numberSchema, result)

	var nilSchema interface{} = nil
	result = transformOAS30Keywords(nilSchema)
	assert.Equal(t, nilSchema, result)
}

func TestTransformExclusiveBound_TrueWithBound(t *testing.T) {
	schema := map[string]interface{}{
		"type":             "number",
		"minimum":          float64(10),
		"exclusiveMinimum": true,
	}
	transformExclusiveBound(schema, "exclusiveMinimum", "minimum")

	assert.Equal(t, float64(10), schema["exclusiveMinimum"])
	_, hasMin := schema["minimum"]
	assert.False(t, hasMin)
}

func TestTransformExclusiveBound_TrueWithoutBound(t *testing.T) {
	schema := map[string]interface{}{
		"type":             "number",
		"exclusiveMinimum": true,
	}
	transformExclusiveBound(schema, "exclusiveMinimum", "minimum")

	_, hasExMin := schema["exclusiveMinimum"]
	assert.False(t, hasExMin)
}

func TestTransformExclusiveBound_False(t *testing.T) {
	schema := map[string]interface{}{
		"type":             "number",
		"minimum":          float64(10),
		"exclusiveMinimum": false,
	}
	transformExclusiveBound(schema, "exclusiveMinimum", "minimum")

	_, hasExMin := schema["exclusiveMinimum"]
	assert.False(t, hasExMin)
	assert.Equal(t, float64(10), schema["minimum"])
}

func TestTransformExclusiveBound_NotPresent(t *testing.T) {
	schema := map[string]interface{}{
		"type":    "number",
		"minimum": float64(10),
	}
	transformExclusiveBound(schema, "exclusiveMinimum", "minimum")

	assert.Equal(t, float64(10), schema["minimum"])
}

func TestTransformExclusiveBound_AlreadyNumeric(t *testing.T) {
	schema := map[string]interface{}{
		"type":             "number",
		"exclusiveMinimum": float64(10),
	}
	transformExclusiveBound(schema, "exclusiveMinimum", "minimum")

	assert.Equal(t, float64(10), schema["exclusiveMinimum"])
}

func TestTransformExclusiveBound_Maximum(t *testing.T) {
	schema := map[string]interface{}{
		"type":             "number",
		"maximum":          float64(100),
		"exclusiveMaximum": true,
	}
	transformExclusiveBound(schema, "exclusiveMaximum", "maximum")

	assert.Equal(t, float64(100), schema["exclusiveMaximum"])
	_, hasMax := schema["maximum"]
	assert.False(t, hasMax)
}

func TestTransformOAS30Keywords_ExclusiveMinMaxRecursive(t *testing.T) {
	schema := map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"price": map[string]interface{}{
				"type":             "number",
				"minimum":          float64(0),
				"exclusiveMinimum": true,
				"maximum":          float64(1000),
				"exclusiveMaximum": true,
			},
		},
	}

	result := transformOAS30Keywords(schema)
	resultMap := result.(map[string]interface{})
	props := resultMap["properties"].(map[string]interface{})
	price := props["price"].(map[string]interface{})

	assert.Equal(t, float64(0), price["exclusiveMinimum"])
	assert.Equal(t, float64(1000), price["exclusiveMaximum"])
	_, hasMin := price["minimum"]
	assert.False(t, hasMin)
	_, hasMax := price["maximum"]
	assert.False(t, hasMax)
}

func TestTransformNullableSchema_ArrayType(t *testing.T) {
	schema := map[string]interface{}{
		"type":     []interface{}{"string", "number"},
		"nullable": true,
	}

	result := transformNullableSchema(schema)

	schemaType, ok := result["type"]
	require.True(t, ok)

	typeArray, ok := schemaType.([]interface{})
	require.True(t, ok)
	assert.Contains(t, typeArray, "string")
	assert.Contains(t, typeArray, "number")
	assert.Contains(t, typeArray, "null")

	_, hasNullable := result["nullable"]
	assert.False(t, hasNullable)
}

func TestTransformNullableSchema_ArrayTypeWithNull(t *testing.T) {
	schema := map[string]interface{}{
		"type":     []interface{}{"string", "null"},
		"nullable": true,
	}

	result := transformNullableSchema(schema)

	schemaType, ok := result["type"]
	require.True(t, ok)

	typeArray, ok := schemaType.([]interface{})
	require.True(t, ok)
	assert.Contains(t, typeArray, "string")
	assert.Contains(t, typeArray, "null")
	// Should not have duplicate "null"
	nullCount := 0
	for _, item := range typeArray {
		if item == "null" {
			nullCount++
		}
	}
	assert.Equal(t, 1, nullCount)

	_, hasNullable := result["nullable"]
	assert.False(t, hasNullable)
}

func TestTransformNullableSchema_NullableAllOf(t *testing.T) {
	schema := map[string]interface{}{
		"type": []interface{}{"object"},
		"allOf": []interface{}{
			map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"id": map[string]interface{}{
						"type": "string",
					},
				},
			},
		},
		"nullable": true,
	}

	result := transformNullableSchema(schema)

	schemaType, ok := result["type"]
	require.True(t, ok)

	typeArray, ok := schemaType.([]interface{})
	require.True(t, ok)
	assert.Contains(t, typeArray, "object")
	assert.Contains(t, typeArray, "null")

	oneOf, ok := result["oneOf"]
	require.True(t, ok)

	oneOfSlice, ok := oneOf.([]interface{})
	require.True(t, ok)

	assert.Len(t, oneOfSlice, 2)
	assert.Contains(t, oneOfSlice, map[string]interface{}{
		"allOf": []interface{}{
			map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"id": map[string]interface{}{
						"type": "string",
					},
				},
			},
		},
	})
	assert.Contains(t, oneOfSlice, map[string]interface{}{
		"type": "null",
	})

	_, hasNullable := result["nullable"]
	assert.False(t, hasNullable)
}

func TestTransformNullableSchema_NullableAllOfWithExistingOneOf(t *testing.T) {
	schema := map[string]interface{}{
		"type": []interface{}{"object"},
		"allOf": []interface{}{
			map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"id": map[string]interface{}{
						"type": "string",
					},
				},
			},
		},
		"oneOf": []interface{}{
			map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"id": map[string]interface{}{
						"type":  "string",
						"const": []any{"val"},
					},
				},
			},
		},
		"nullable": true,
	}

	result := transformNullableSchema(schema)

	schemaType, ok := result["type"]
	require.True(t, ok)

	typeArray, ok := schemaType.([]interface{})
	require.True(t, ok)
	assert.Contains(t, typeArray, "object")
	assert.Contains(t, typeArray, "null")

	oneOf, ok := result["oneOf"]
	require.True(t, ok)

	oneOfSlice, ok := oneOf.([]interface{})
	require.True(t, ok)

	assert.Len(t, oneOfSlice, 3)
	assert.Contains(t, oneOfSlice, map[string]interface{}{
		"allOf": []interface{}{
			map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"id": map[string]interface{}{
						"type": "string",
					},
				},
			},
		},
	})
	assert.Contains(t, oneOfSlice, map[string]interface{}{
		"type": "null",
	})
	assert.Contains(t, oneOfSlice, map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"id": map[string]interface{}{
				"type":  "string",
				"const": []any{"val"},
			},
		},
	})

	_, hasNullable := result["nullable"]
	assert.False(t, hasNullable)
}

func TestTransformSchemaForCoercion_ValidJSON(t *testing.T) {
	input := []byte(`{
		"type": "boolean"
	}`)

	result := transformSchemaForCoercion(input)

	var schema map[string]interface{}
	err := json.Unmarshal(result, &schema)
	require.NoError(t, err, "Result should be valid JSON")

	// Check that type was transformed to include string
	schemaType, ok := schema["type"]
	assert.True(t, ok, "Should have type field")

	typeArray, ok := schemaType.([]interface{})
	assert.True(t, ok, "Type should be an array")
	assert.Contains(t, typeArray, "boolean")
	assert.Contains(t, typeArray, "string")
}

func TestTransformSchemaForCoercion_InvalidJSON(t *testing.T) {
	input := []byte(`{invalid json}`)

	result := transformSchemaForCoercion(input)

	// Should return original when invalid
	assert.Equal(t, input, result)
}

func TestTransformOpenAPI30Schema_MarshalError(t *testing.T) {
	// Create a transformation that could potentially cause marshal issues
	// This is hard to test because Go's json.Marshal rarely fails
	// The error path exists for defensive programming
	input := []byte(`{
		"type": "string",
		"nullable": true
	}`)

	result := transformOpenAPI30Schema(input)

	// Should return valid transformed JSON even if marshal could theoretically fail
	var schema map[string]interface{}
	err := json.Unmarshal(result, &schema)
	assert.NoError(t, err)
}

func TestTransformSchemaForCoercion_MarshalError(t *testing.T) {
	// Create a transformation that could potentially cause marshal issues
	// This is hard to test because Go's json.Marshal rarely fails
	// The error path exists for defensive programming
	input := []byte(`{
		"type": "boolean"
	}`)

	result := transformSchemaForCoercion(input)

	// Should return valid transformed JSON even if marshal could theoretically fail
	var schema map[string]interface{}
	err := json.Unmarshal(result, &schema)
	assert.NoError(t, err)
}

func TestTransformCoercionInSchema_Array(t *testing.T) {
	schema := []interface{}{
		map[string]interface{}{
			"type": "number",
		},
		"other-item",
	}

	result := transformCoercionInSchema(schema)

	resultArray, ok := result.([]interface{})
	require.True(t, ok)
	assert.Len(t, resultArray, 2)

	firstItem, ok := resultArray[0].(map[string]interface{})
	require.True(t, ok)

	schemaType := firstItem["type"].([]interface{})
	assert.Contains(t, schemaType, "number")
	assert.Contains(t, schemaType, "string")
}

func TestTransformCoercionInSchema_OtherTypes(t *testing.T) {
	stringSchema := "string-value"
	result := transformCoercionInSchema(stringSchema)
	assert.Equal(t, stringSchema, result)
}

func TestTransformTypeForCoercion_ArrayWithNonStringItems(t *testing.T) {
	input := []interface{}{"boolean", 123, "null"}

	result := transformTypeForCoercion(input)

	typeArray, ok := result.([]interface{})
	require.True(t, ok)
	assert.Contains(t, typeArray, "boolean")
	assert.Contains(t, typeArray, 123)
	assert.Contains(t, typeArray, "null")
	assert.Contains(t, typeArray, "string")
}

func TestTransformTypeForCoercion_OtherTypes(t *testing.T) {
	result := transformTypeForCoercion(123)
	assert.Equal(t, 123, result)

	result = transformTypeForCoercion(nil)
	assert.Equal(t, nil, result)

	result = transformTypeForCoercion(map[string]interface{}{})
	assert.Equal(t, map[string]interface{}{}, result)
}

func TestTransformTypeForCoercion_EdgeCases(t *testing.T) {
	result := transformTypeForCoercion("fudge")
	assert.Equal(t, "fudge", result)

	result = transformTypeForCoercion([]interface{}{"string"})
	assert.Equal(t, []interface{}{"string"}, result)
}

func TestTransformNullableSchema_EnumWithoutNull(t *testing.T) {
	// Test case: nullable: true with enum that doesn't contain null
	// Expected: null should be automatically added to the enum
	schema := map[string]interface{}{
		"type": "string",
		"enum": []interface{}{
			"active",
			"inactive",
			"pending",
			"archived",
		},
		"nullable": true,
	}

	result := transformNullableSchema(schema)

	// nullable keyword should be removed
	_, hasNullable := result["nullable"]
	assert.False(t, hasNullable)

	// type should be converted to array including null
	schemaType, ok := result["type"]
	require.True(t, ok)

	typeArray, ok := schemaType.([]interface{})
	require.True(t, ok)
	assert.Contains(t, typeArray, "string")
	assert.Contains(t, typeArray, "null")

	// enum should contain null
	enum, ok := result["enum"]
	require.True(t, ok)

	enumSlice, ok := enum.([]interface{})
	require.True(t, ok)
	assert.Len(t, enumSlice, 5) // original 4 values + null
	assert.Contains(t, enumSlice, "active")
	assert.Contains(t, enumSlice, "inactive")
	assert.Contains(t, enumSlice, "pending")
	assert.Contains(t, enumSlice, "archived")
	assert.Contains(t, enumSlice, nil)
}

func TestTransformNullableSchema_EnumWithNull(t *testing.T) {
	// Test case: nullable: true with enum that already contains null
	// Expected: null should NOT be added twice
	schema := map[string]interface{}{
		"type": "string",
		"enum": []interface{}{
			"active",
			"inactive",
			"pending",
			"archived",
			nil,
		},
		"nullable": true,
	}

	result := transformNullableSchema(schema)

	// nullable keyword should be removed
	_, hasNullable := result["nullable"]
	assert.False(t, hasNullable)

	// type should be converted to array including null
	schemaType, ok := result["type"]
	require.True(t, ok)

	typeArray, ok := schemaType.([]interface{})
	require.True(t, ok)
	assert.Contains(t, typeArray, "string")
	assert.Contains(t, typeArray, "null")

	// enum should still contain only one null (not duplicated)
	enum, ok := result["enum"]
	require.True(t, ok)

	enumSlice, ok := enum.([]interface{})
	require.True(t, ok)
	assert.Len(t, enumSlice, 5) // original 5 values (no duplication)
	assert.Contains(t, enumSlice, "active")
	assert.Contains(t, enumSlice, "inactive")
	assert.Contains(t, enumSlice, "pending")
	assert.Contains(t, enumSlice, "archived")

	// Count how many nulls are in the enum
	nullCount := 0
	for _, v := range enumSlice {
		if v == nil {
			nullCount++
		}
	}
	assert.Equal(t, 1, nullCount, "enum should contain exactly one null value")
}

func TestNewCompiledSchema_OpenAPIIntegerFormats(t *testing.T) {
	schema := []byte(`{"type": "object", "properties": {"small": {"format": "int32"}, "large": {"format": "int64"}}}`)

	asserting, err := NewCompiledSchema("formats", schema, config.NewValidationOptions(config.WithFormatAssertions()))
	require.NoError(t, err)
	annotating, err := NewCompiledSchema("formats", schema, config.NewValidationOptions())
	require.NoError(t, err)

	for _, test := range []struct {
		property string
		value    any
		valid    bool
	}{
		{"small", int64(math.MaxInt32), true},
		{"small", int64(math.MaxInt32) + 1, false},
		{"small", float64(math.MinInt32), true},
		{"small", float64(math.MinInt32) - 1, false},
		{"small", 1.5, false},
		{"small", json.Number("7.0"), true},
		{"small", json.Number("2147483648"), false},
		{"small", "not a number", true},
		{"large", int64(math.MaxInt64), true},
		{"large", json.Number("9223372036854775807"), true},
		{"large", json.Number("9223372036854775808"), false},
		{"large", json.Number("9223372036854775808.0"), false},
		{"large", float64(1 << 63), false},
		{"large", float64(math.MinInt64), true},
		{"large", json.Number("1e19"), false},
		{"large", json.Number("not-a-number"), false},
	} {
		t.Run(fmt.Sprintf("%s=%v", test.property, test.value), func(t *testing.T) {
			instance := map[string]any{test.property: test.value}
			assert.Equal(t, test.valid, asserting.Validate(instance) == nil)
			assert.NoError(t, annotating.Validate(instance), "formats are annotations unless asserted")
		})
	}
}

func TestNewCompiledSchema_CustomFormatReplacesOpenAPIFormat(t *testing.T) {
	schema := []byte(`{"format": "int32"}`)
	options := config.NewValidationOptions(config.WithFormatAssertions(),
		config.WithCustomFormat("int32", func(any) error { return nil }))

	compiled, err := NewCompiledSchema("custom", schema, options)
	require.NoError(t, err)
	assert.NoError(t, compiled.Validate(int64(math.MaxInt64)))
}

func TestNewCompiledSchema_DefaultSchemaURLLoader(t *testing.T) {
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.URL.Path == "/meta.json" {
			_, _ = w.Write([]byte(`{"$schema": "https://json-schema.org/draft/2020-12/schema"}`))
			return
		}
		_, _ = w.Write([]byte(`{"type": "string"}`))
	}))
	defer server.Close()

	dir := t.TempDir()
	path := filepath.Join(dir, "name.json")
	require.NoError(t, os.WriteFile(path, []byte(`{"type": "string"}`), 0o600))
	metaPath := filepath.Join(dir, "meta.json")
	require.NoError(t, os.WriteFile(metaPath, []byte(`{"$schema": "https://json-schema.org/draft/2020-12/schema"}`), 0o600))

	schema := fmt.Appendf(nil, `{
	  "$schema": %q,
	  "type": "object",
	  "properties": {
	    "remote": { "$ref": %q },
	    "file": { "$ref": %q },
	    "remoteDynamic": { "$dynamicRef": %q },
	    "fileDynamic": { "$dynamicRef": %q }
	  }
	}`, server.URL+"/meta.json",
		server.URL+"/name.json", (&url.URL{Scheme: "file", Path: filepath.ToSlash(path)}).String(),
		server.URL+"/dynamic.json", (&url.URL{Scheme: "file", Path: filepath.ToSlash(path)}).String())

	compiled, err := NewCompiledSchema("schema", schema, config.NewValidationOptions())
	require.NoError(t, err)
	assert.NoError(t, compiled.Validate(map[string]any{
		"remote": "fish", "file": "fish", "remoteDynamic": "fish", "fileDynamic": "fish",
	}))
	assert.Error(t, compiled.Validate(map[string]any{"remote": 1}))
	assert.Error(t, compiled.Validate(map[string]any{"file": 1}))
	assert.Error(t, compiled.Validate(map[string]any{"remoteDynamic": 1}))
	assert.Error(t, compiled.Validate(map[string]any{"fileDynamic": 1}))
	assert.Equal(t, int32(3), hits.Load())

	fileMetaSchema := fmt.Appendf(nil, `{
	  "$schema": %q,
	  "type": "string"
	}`, (&url.URL{Scheme: "file", Path: filepath.ToSlash(metaPath)}).String())

	compiled, err = NewCompiledSchema("schema", fileMetaSchema, config.NewValidationOptions())
	require.NoError(t, err)
	assert.NoError(t, compiled.Validate("fish"))
	assert.Error(t, compiled.Validate(1))
}

func TestNewCompiledSchema_FileOnlySchemaURLLoader(t *testing.T) {
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.URL.Path == "/meta.json" {
			_, _ = w.Write([]byte(`{"$schema": "https://json-schema.org/draft/2020-12/schema"}`))
			return
		}
		_, _ = w.Write([]byte(`{"type": "string"}`))
	}))
	defer server.Close()

	dir := t.TempDir()
	path := filepath.Join(dir, "name.json")
	require.NoError(t, os.WriteFile(path, []byte(`{"type": "string"}`), 0o600))
	metaPath := filepath.Join(dir, "meta.json")
	require.NoError(t, os.WriteFile(metaPath, []byte(`{"$schema": "https://json-schema.org/draft/2020-12/schema"}`), 0o600))

	options := config.NewValidationOptions(config.WithSchemaURLLoader(
		jsonschema.SchemeURLLoader{"file": jsonschema.FileLoader{}},
	))

	fileSchema := fmt.Appendf(nil, `{
	  "$schema": %q,
	  "type": "object",
	  "properties": {
	    "file": { "$ref": %q },
	    "fileDynamic": { "$dynamicRef": %q }
	  }
	}`, (&url.URL{Scheme: "file", Path: filepath.ToSlash(metaPath)}).String(),
		(&url.URL{Scheme: "file", Path: filepath.ToSlash(path)}).String(),
		(&url.URL{Scheme: "file", Path: filepath.ToSlash(path)}).String())

	compiled, err := NewCompiledSchema("schema", fileSchema, options)
	require.NoError(t, err)
	assert.NoError(t, compiled.Validate(map[string]any{"file": "fish", "fileDynamic": "fish"}))
	assert.Error(t, compiled.Validate(map[string]any{"file": 1}))
	assert.Error(t, compiled.Validate(map[string]any{"fileDynamic": 1}))

	remoteSchema := fmt.Appendf(nil, `{
	  "type": "object",
	  "properties": {
	    "remote": { "$ref": %q }
	  }
	}`, server.URL+"/name.json")

	_, err = NewCompiledSchema("schema", remoteSchema, options)
	require.Error(t, err)
	assert.Contains(t, err.Error(), server.URL+"/name.json")

	remoteDynamicSchema := fmt.Appendf(nil, `{
	  "type": "object",
	  "properties": {
	    "remoteDynamic": { "$dynamicRef": %q }
	  }
	}`, server.URL+"/dynamic.json")

	_, err = NewCompiledSchema("schema", remoteDynamicSchema, options)
	require.Error(t, err)
	assert.Contains(t, err.Error(), server.URL+"/dynamic.json")

	remoteMetaSchema := fmt.Appendf(nil, `{
	  "$schema": %q,
	  "type": "string"
	}`, server.URL+"/meta.json")

	_, err = NewCompiledSchema("schema", remoteMetaSchema, options)
	require.Error(t, err)
	assert.Contains(t, err.Error(), server.URL+"/meta.json")
	assert.Zero(t, hits.Load())
}
