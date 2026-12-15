// Copyright 2023-2026 Princess Beef Heavy Industries, LLC / Dave Shanley
// SPDX-License-Identifier: MIT

package responses

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/pb33f/libopenapi"
	"github.com/pb33f/libopenapi/datamodel/high/base"
	"github.com/pb33f/testify/assert"
	"github.com/pb33f/testify/require"

	"github.com/pb33f/libopenapi-validator/cache"
	"github.com/pb33f/libopenapi-validator/config"
	liberrors "github.com/pb33f/libopenapi-validator/errors"
	validatorhelpers "github.com/pb33f/libopenapi-validator/helpers"
	"github.com/pb33f/libopenapi-validator/schema_validation"
)

func TestValidateResponseSchema(t *testing.T) {
	for name, tc := range map[string]struct {
		request                   *http.Request
		response                  *http.Response
		schemaYAML                string
		version                   float32
		assertValidResponseSchema assert.BoolAssertionFunc
		expectedErrorsCount       int
	}{
		"FailOnBooleanExclusiveMinimum": {
			request:  postRequest(),
			response: responseWithBody(`{"exclusiveNumber": 10}`),
			schemaYAML: `type: object
properties:
  exclusiveNumber:
    type: number
    description: This number starts its journey where most numbers are too scared to begin!
    exclusiveMinimum: true
    minimum: !!float 10`,
			version:                   3.0,
			assertValidResponseSchema: assert.False,
			expectedErrorsCount:       1,
		},
		"PassWithCorrectExclusiveMinimum": {
			request:  postRequest(),
			response: responseWithBody(`{"exclusiveNumber": 15}`),
			schemaYAML: `type: object
properties:
  exclusiveNumber:
    type: number
    description: This number is properly constrained by a numeric exclusive minimum.
    exclusiveMinimum: 12
    minimum: 12`,
			version:                   3.1,
			assertValidResponseSchema: assert.True,
			expectedErrorsCount:       0,
		},
		"PassWithValidStringType": {
			request:  postRequest(),
			response: responseWithBody(`{"greeting": "Hello, world!"}`),
			schemaYAML: `type: object
properties:
  greeting:
    type: string
    description: A simple greeting
    example: "Hello, world!"`,
			version:                   3.1,
			assertValidResponseSchema: assert.True,
			expectedErrorsCount:       0,
		},
		"PassWithNullablePropertyInOpenAPI30": {
			request:  postRequest(),
			response: responseWithBody(`{"name": "John", "middleName": null}`),
			schemaYAML: `type: object
properties:
  name:
    type: string
    description: User's first name
  middleName:
    type: string
    nullable: true
    description: User's middle name (optional)`,
			version:                   3.0,
			assertValidResponseSchema: assert.True,
			expectedErrorsCount:       0,
		},
		"PassWithNullablePropertyInOpenAPI31": {
			request:  postRequest(),
			response: responseWithBody(`{"name": "John", "middleName": null}`),
			schemaYAML: `type: object
properties:
  name:
    type: string
    description: User's first name
  middleName:
    type: string
    nullable: true
    description: User's middle name (optional)`,
			version:                   3.1,
			assertValidResponseSchema: assert.False,
			expectedErrorsCount:       1,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			schema := parseSchemaFromSpec(t, tc.schemaYAML, tc.version)

			valid, errors := ValidateResponseSchema(&ValidateResponseSchemaInput{
				Request:  tc.request,
				Response: tc.response,
				Schema:   schema,
				Version:  tc.version,
			})

			tc.assertValidResponseSchema(t, valid)
			assert.Len(t, errors, tc.expectedErrorsCount)
		})
	}
}

func TestBooleanExclusiveMin_ValidValue(t *testing.T) {
	openAPIVersion := float32(3.0)
	schema := parseSchemaFromSpec(t, `type: object
properties:
  exclusiveNumber:
    type: number
    description: This number starts its journey where most numbers are too scared to begin!
    exclusiveMinimum: true
    minimum: 10`, openAPIVersion)

	valid, errors := ValidateResponseSchema(&ValidateResponseSchemaInput{
		Request:  postRequest(),
		Response: responseWithBody(`{"exclusiveNumber": 13}`),
		Schema:   schema,
		Version:  openAPIVersion,
	})

	assert.True(t, valid)
	assert.Empty(t, errors)
}

func TestValidateResponseSchema_CachePopulation(t *testing.T) {
	schema := parseSchemaFromSpec(t, `type: object
properties:
  name:
    type: string`, 3.1)

	// Create options with a cache
	opts := config.NewValidationOptions()
	require.NotNil(t, opts.SchemaCache)

	// First call should populate the cache
	valid, errors := ValidateResponseSchema(&ValidateResponseSchemaInput{
		Request:  postRequest(),
		Response: responseWithBody(`{"name": "test"}`),
		Schema:   schema,
		Version:  3.1,
		Options:  []config.Option{config.WithExistingOpts(opts)},
	})

	assert.True(t, valid)
	assert.Len(t, errors, 0)

	// Verify cache was populated
	hash := schema_validation.SchemaCacheKey(schema.GoLow().Hash(), 3.1,
		schema_validation.SchemaValidationPurposeResponseBody)
	cached, ok := opts.SchemaCache.Load(hash)
	assert.True(t, ok, "Schema should be in cache")
	assert.NotNil(t, cached, "Cached entry should not be nil")
	assert.NotNil(t, cached.CompiledSchema, "Compiled schema should be cached")
	assert.NotNil(t, cached.RenderedInline, "Rendered schema should be cached")
	assert.NotNil(t, cached.RenderedJSON, "JSON schema should be cached")
}

func TestValidateResponseSchema_WriteOnlyRequiredIgnored(t *testing.T) {
	schema := parseSchemaFromSpec(t, `type: object
required:
  - password
  - name
properties:
  name:
    type: string
  password:
    type: string
    writeOnly: true`, 3.1)

	valid, errors := ValidateResponseSchema(&ValidateResponseSchemaInput{
		Request:  postRequest(),
		Response: responseWithBody(`{"name":"John"}`),
		Schema:   schema,
		Version:  3.1,
	})

	assert.True(t, valid)
	assert.Empty(t, errors)
}

func TestValidateResponseSchema_ReadOnlyRequiredStillApplies(t *testing.T) {
	schema := parseSchemaFromSpec(t, `type: object
required:
  - id
properties:
  id:
    type: string
    readOnly: true`, 3.1)

	valid, errors := ValidateResponseSchema(&ValidateResponseSchemaInput{
		Request:  postRequest(),
		Response: responseWithBody(`{}`),
		Schema:   schema,
		Version:  3.1,
	})

	assert.False(t, valid)
	require.Len(t, errors, 1)
	require.Len(t, errors[0].SchemaValidationErrors, 1)
	assert.Equal(t, "missing property 'id'", errors[0].SchemaValidationErrors[0].Reason)
}

func TestValidateResponseSchema_NestedWriteOnlyRequiredIgnored(t *testing.T) {
	schema := parseSchemaFromSpec(t, `type: object
required:
  - profile
properties:
  profile:
    type: object
    required:
      - password
      - email
    properties:
      password:
        type: string
        writeOnly: true
      email:
        type: string`, 3.1)

	valid, errors := ValidateResponseSchema(&ValidateResponseSchemaInput{
		Request:  postRequest(),
		Response: responseWithBody(`{"profile":{"email":"john@example.com"}}`),
		Schema:   schema,
		Version:  3.1,
	})

	assert.True(t, valid)
	assert.Empty(t, errors)
}

func TestValidateResponseSchema_AllOfWriteOnlyRequiredIgnored(t *testing.T) {
	schema := parseSchemaFromSpec(t, `allOf:
  - type: object
    required:
      - password
      - name
    properties:
      password:
        type: string
        writeOnly: true
      name:
        type: string`, 3.1)

	valid, errors := ValidateResponseSchema(&ValidateResponseSchemaInput{
		Request:  postRequest(),
		Response: responseWithBody(`{"name":"John"}`),
		Schema:   schema,
		Version:  3.1,
	})

	assert.True(t, valid)
	assert.Empty(t, errors)
}

func postRequest() *http.Request {
	req, _ := http.NewRequest(http.MethodPost, "/test", io.NopCloser(strings.NewReader("")))
	return req
}

func responseWithBody(payload string) *http.Response {
	return &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(bytes.NewReader([]byte(payload))),
		Header:     http.Header{"Content-Type": []string{"application/json"}},
	}
}

// parseSchemaFromSpec creates a base.Schema from an OpenAPI spec YAML string.
// This ensures that we're using the native libopenapi logic for generating the schema.
func parseSchemaFromSpec(t *testing.T, schemaYAML string, version float32) *base.Schema {
	// Convert version to API version string (3.0 -> "3.0.0", 3.1 -> "3.1.0")
	apiVersion := fmt.Sprintf("%.1f.0", version)

	spec := fmt.Sprintf(`openapi: %s
info:
  title: Test
  version: 1.0.0
components:
  schemas:
    TestSchema:
%s`, apiVersion, indentLines(schemaYAML, "      "))

	doc, err := libopenapi.NewDocument([]byte(spec))
	require.NoError(t, err)
	model, errs := doc.BuildV3Model()
	require.Empty(t, errs)
	schema := model.Model.Components.Schemas.GetOrZero("TestSchema")
	require.NotNil(t, schema)
	return schema.Schema()
}

// indentLines adds the specified indentation to each line of the input string
func indentLines(s string, indent string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	for i, line := range lines {
		if line != "" {
			lines[i] = indent + line
		}
	}
	return strings.Join(lines, "\n")
}

func TestValidateResponseSchema_NilSchema(t *testing.T) {
	// Test when schema is nil
	valid, errors := ValidateResponseSchema(&ValidateResponseSchemaInput{
		Request:  postRequest(),
		Response: responseWithBody(`{"name": "test"}`),
		Schema:   nil,
		Version:  3.1,
	})

	assert.False(t, valid)
	require.Len(t, errors, 1)
	assert.Equal(t, "schema is nil", errors[0].Message)
	assert.Equal(t, "The schema to validate against is nil", errors[0].Reason)
}

func TestValidateResponseSchema_NilSchemaGoLow(t *testing.T) {
	// Test when schema.GoLow() is nil by creating a schema without low-level data
	schema := &base.Schema{} // Empty schema without GoLow() data

	valid, errors := ValidateResponseSchema(&ValidateResponseSchemaInput{
		Request:  postRequest(),
		Response: responseWithBody(`{"name": "test"}`),
		Schema:   schema,
		Version:  3.1,
	})

	assert.False(t, valid)
	require.Len(t, errors, 1)
	assert.Equal(t, "schema cannot be rendered", errors[0].Message)
	assert.Contains(t, errors[0].Reason, "does not have low-level information")
}

func TestValidateResponseSchema_CircularReference(t *testing.T) {
	spec := `openapi: 3.1.0
info:
  title: Test
  version: 1.0.0
components:
  schemas:
    Error:
      type: object
      properties:
        code:
          type: string
        details:
          type: array
          items:
            $ref: '#/components/schemas/Error'`

	doc, err := libopenapi.NewDocument([]byte(spec))
	require.NoError(t, err)
	model, errs := doc.BuildV3Model()
	require.Empty(t, errs)

	// Verify circular reference was detected
	require.Len(t, model.Index.GetCircularReferences(), 1)

	schema := model.Model.Components.Schemas.GetOrZero("Error")
	require.NotNil(t, schema)

	valid, errors := ValidateResponseSchema(&ValidateResponseSchemaInput{
		Request:  postRequest(),
		Response: responseWithBody(`{"code": "abc", "details": [{"code": "def"}]}`),
		Schema:   schema.Schema(),
		Version:  3.1,
	})

	assert.True(t, valid)
	assert.Empty(t, errors)

	valid, errors = ValidateResponseSchema(&ValidateResponseSchemaInput{
		Request:  postRequest(),
		Response: responseWithBody(`{"code": "abc", "details": [{"code": 42}]}`),
		Schema:   schema.Schema(),
		Version:  3.1,
	})

	assert.False(t, valid)
	require.Len(t, errors, 1)
	require.NotEmpty(t, errors[0].SchemaValidationErrors)
	assert.Contains(t, errors[0].SchemaValidationErrors[0].Reason, "got number")
}

func TestValidateResponseSchema_ResponseMissing(t *testing.T) {
	schema := parseSchemaFromSpec(t, `type: object
properties:
  name:
    type: string`, 3.1)

	// Response body missing (NoBody) for a non-HEAD request should error
	valid, errs := ValidateResponseSchema(&ValidateResponseSchemaInput{
		Request:  postRequest(),
		Response: &http.Response{StatusCode: http.StatusOK, Body: http.NoBody},
		Schema:   schema,
		Version:  3.1,
	})

	assert.False(t, valid)
	require.Len(t, errs, 1)
	assert.Contains(t, errs[0].Message, "response object is missing")
}

func TestValidateResponseSchema_HeadEmptySkipsValidation(t *testing.T) {
	schema := parseSchemaFromSpec(t, `type: object`, 3.1)

	req, _ := http.NewRequest(http.MethodHead, "/test", nil)
	resp := &http.Response{StatusCode: http.StatusOK, Body: http.NoBody}

	valid, errs := ValidateResponseSchema(&ValidateResponseSchemaInput{
		Request:  req,
		Response: resp,
		Schema:   schema,
		Version:  3.1,
	})

	assert.True(t, valid)
	assert.Len(t, errs, 0)
}

func TestValidateResponseSchema_HeadWithBodyFails(t *testing.T) {
	schema := parseSchemaFromSpec(t, `type: object`, 3.1)

	req, _ := http.NewRequest(http.MethodHead, "/test", nil)

	valid, errs := ValidateResponseSchema(&ValidateResponseSchemaInput{
		Request:  req,
		Response: responseWithBody(`{"name":"bob"}`),
		Schema:   schema,
		Version:  3.1,
	})

	assert.False(t, valid)
	require.Len(t, errs, 1)
	assert.Contains(t, errs[0].Reason, "must not contain a body")
}

func TestValidateResponseSchema_EmptyBodyFailsValidation(t *testing.T) {
	schema := parseSchemaFromSpec(t, `type: object`, 3.1)

	valid, errs := ValidateResponseSchema(&ValidateResponseSchemaInput{
		Request:  postRequest(),
		Response: responseWithBody(""),
		Schema:   schema,
		Version:  3.1,
	})

	assert.False(t, valid)
	require.Len(t, errs, 1)
	assert.Contains(t, errs[0].Message, "response body is empty")
}

func TestValidateResponseSchema_UnreadableBodyReturnsStructuredError(t *testing.T) {
	schema := parseSchemaFromSpec(t, `type: object`, 3.1)

	valid, errs := ValidateResponseSchema(&ValidateResponseSchemaInput{
		Request:  postRequest(),
		Response: &http.Response{StatusCode: http.StatusOK, Body: &errorReader{}},
		Schema:   schema,
		Version:  3.1,
	})

	assert.False(t, valid)
	require.Len(t, errs, 1)
	assert.Equal(t, validatorhelpers.ResponseBodyValidation, errs[0].ValidationType)
	assert.Equal(t, validatorhelpers.Schema, errs[0].ValidationSubType)
	assert.Contains(t, errs[0].Message, "response body for '/test' cannot be read")
	assert.Equal(t, "The response body cannot be decoded: some io error", errs[0].Reason)
	assert.Equal(t, "ensure body is not empty", errs[0].HowToFix)
	assert.Same(t, schema, errs[0].Context)
}

func TestValidateResponseSchema_MalformedJSONReturnsStructuredErrorAndRestoresBody(t *testing.T) {
	schema := parseSchemaFromSpec(t, `type: object`, 3.1)
	const malformed = `{"name":`
	response := responseWithBody(malformed)

	valid, errs := ValidateResponseSchema(&ValidateResponseSchemaInput{
		Request:  postRequest(),
		Response: response,
		Schema:   schema,
		Version:  3.1,
	})

	assert.False(t, valid)
	require.Len(t, errs, 1)
	assert.Equal(t, validatorhelpers.ResponseBodyValidation, errs[0].ValidationType)
	assert.Equal(t, validatorhelpers.Schema, errs[0].ValidationSubType)
	assert.Contains(t, errs[0].Message, "response body for '/test' failed to validate schema")
	assert.Contains(t, errs[0].Reason, "The response body cannot be decoded: unexpected end of JSON input")
	assert.Equal(t, liberrors.HowToFixInvalidSchema, errs[0].HowToFix)
	assert.Same(t, schema, errs[0].Context)

	replayed, err := io.ReadAll(response.Body)
	require.NoError(t, err)
	assert.Equal(t, malformed, string(replayed))
}

func TestValidateResponseSchema_CachedSchemaWithoutRenderedNodeFallsBackToRenderedBytes(t *testing.T) {
	schema := parseSchemaFromSpec(t, `anyOf:
  - type: string
  - type: integer`, 3.1)

	opts := config.NewValidationOptions()
	compiled, err := schema_validation.CompileSchemaForValidation(
		schema,
		schema_validation.SchemaValidationPurposeResponseBody,
		opts,
		3.1,
	)
	require.NoError(t, err)

	hash := schema_validation.SchemaCacheKey(
		schema.GoLow().Hash(),
		3.1,
		schema_validation.SchemaValidationPurposeResponseBody,
	)
	entry := compiled.ToCacheEntry(schema)
	entry.RenderedNode = nil
	opts.SchemaCache.Store(hash, entry)

	valid, errors := ValidateResponseSchema(&ValidateResponseSchemaInput{
		Request:  postRequest(),
		Response: responseWithBody(`true`),
		Schema:   schema,
		Version:  3.1,
		Options: []config.Option{
			config.WithExistingOpts(opts),
		},
	})

	assert.False(t, valid)
	require.Len(t, errors, 1)
	assert.Len(t, errors[0].SchemaValidationErrors, 2)
	assert.Contains(t, errors[0].SchemaValidationErrors[0].Reason, "got boolean")
}

func TestValidateResponseSchema_IgnoresEmptyKeywordLocationErrors(t *testing.T) {
	schema := parseSchemaFromSpec(t, `type: object`, 3.1)
	opts := config.NewValidationOptions()
	compiledSchema, err := validatorhelpers.NewCompiledSchemaWithVersion(
		"schema",
		[]byte(`false`),
		opts,
		3.1,
	)
	require.NoError(t, err)

	hash := schema_validation.SchemaCacheKey(
		schema.GoLow().Hash(),
		3.1,
		schema_validation.SchemaValidationPurposeResponseBody,
	)
	opts.SchemaCache.Store(hash, &cache.SchemaCacheEntry{
		Schema:          schema,
		RenderedInline:  []byte("false"),
		ReferenceSchema: "false",
		RenderedJSON:    []byte("false"),
		CompiledSchema:  compiledSchema,
	})

	valid, errors := ValidateResponseSchema(&ValidateResponseSchemaInput{
		Request:  postRequest(),
		Response: responseWithBody(`{"name":"test"}`),
		Schema:   schema,
		Version:  3.1,
		Options: []config.Option{
			config.WithExistingOpts(opts),
		},
	})

	assert.False(t, valid)
	require.Len(t, errors, 1)
	assert.Empty(t, errors[0].SchemaValidationErrors)
}

func TestValidateResponseSchema_NullBodyValidatedAgainstSchema(t *testing.T) {
	t.Run("non-nullable 3.1 object rejects literal null", func(t *testing.T) {
		schema := parseSchemaFromSpec(t, `type: object
properties:
  id:
    type: string`, 3.1)

		valid, errs := ValidateResponseSchema(&ValidateResponseSchemaInput{
			Request:  postRequest(),
			Response: responseWithBody(`null`),
			Schema:   schema,
			Version:  3.1,
		})

		assert.False(t, valid)
		require.Len(t, errs, 1)
		require.NotEmpty(t, errs[0].SchemaValidationErrors)
		assert.Contains(t, errs[0].SchemaValidationErrors[0].Reason, "got null")
	})

	t.Run("nullable 3.1 schema accepts literal null", func(t *testing.T) {
		schema := parseSchemaFromSpec(t, `type:
  - object
  - "null"`, 3.1)

		valid, errs := ValidateResponseSchema(&ValidateResponseSchemaInput{
			Request:  postRequest(),
			Response: responseWithBody(`null`),
			Schema:   schema,
			Version:  3.1,
		})

		assert.True(t, valid)
		assert.Empty(t, errs)
	})

	t.Run("nullable 3.0 schema accepts literal null", func(t *testing.T) {
		schema := parseSchemaFromSpec(t, `type: object
nullable: true`, 3.0)

		valid, errs := ValidateResponseSchema(&ValidateResponseSchemaInput{
			Request:  postRequest(),
			Response: responseWithBody(`null`),
			Schema:   schema,
			Version:  3.0,
		})

		assert.True(t, valid)
		assert.Empty(t, errs)
	})

	t.Run("ambiguous oneOf with two nullable branches rejects literal null", func(t *testing.T) {
		schema := parseSchemaFromSpec(t, `oneOf:
  - type: [string, "null"]
  - type: [integer, "null"]`, 3.1)

		valid, errs := ValidateResponseSchema(&ValidateResponseSchemaInput{
			Request:  postRequest(),
			Response: responseWithBody(`null`),
			Schema:   schema,
			Version:  3.1,
		})

		assert.False(t, valid)
		require.Len(t, errs, 1)
	})

	t.Run("ValueDecoded nil with omitted RawBody validates against schema", func(t *testing.T) {
		nullableSchema := parseSchemaFromSpec(t, `type:
  - object
  - "null"`, 3.1)

		valid, errs := ValidateResponseSchema(&ValidateResponseSchemaInput{
			Request:      postRequest(),
			Response:     &http.Response{StatusCode: http.StatusOK},
			Schema:       nullableSchema,
			Version:      3.1,
			DecodedValue: nil,
			ValueDecoded: true,
		})
		assert.True(t, valid)
		assert.Empty(t, errs)

		nonNullableSchema := parseSchemaFromSpec(t, `type: object`, 3.1)
		valid, errs = ValidateResponseSchema(&ValidateResponseSchemaInput{
			Request:      postRequest(),
			Response:     &http.Response{StatusCode: http.StatusOK},
			Schema:       nonNullableSchema,
			Version:      3.1,
			DecodedValue: nil,
			ValueDecoded: true,
		})
		assert.False(t, valid)
		require.Len(t, errs, 1)
		require.NotEmpty(t, errs[0].SchemaValidationErrors)
		assert.Contains(t, errs[0].SchemaValidationErrors[0].Reason, "got null")
	})
}

func TestValidateResponseSchema_HeadWithEmptyReaderSkipsValidation(t *testing.T) {
	schema := parseSchemaFromSpec(t, `type: object`, 3.1)
	req, _ := http.NewRequest(http.MethodHead, "/test", nil)

	valid, errs := ValidateResponseSchema(&ValidateResponseSchemaInput{
		Request:  req,
		Response: responseWithBody(""),
		Schema:   schema,
		Version:  3.1,
	})

	assert.True(t, valid)
	assert.Empty(t, errs)
}
