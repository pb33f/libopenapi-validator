// Copyright 2023-2026 Princess Beef Heavy Industries, LLC / Dave Shanley
// SPDX-License-Identifier: MIT

package config

import (
	"context"
	"log/slog"
	"sync"
	"testing"

	"github.com/pb33f/jsonschema/v6"
	"github.com/pb33f/libopenapi/datamodel/high/base"
	"github.com/pb33f/testify/assert"
	"github.com/pb33f/testify/require"

	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"

	validatorcache "github.com/pb33f/libopenapi-validator/cache"
	"github.com/pb33f/libopenapi-validator/content"
	"github.com/pb33f/libopenapi-validator/radix"
)

func TestNewValidationOptions_Defaults(t *testing.T) {
	opts := NewValidationOptions()

	assert.NotNil(t, opts)
	assert.False(t, opts.FormatAssertions)
	assert.False(t, opts.ContentAssertions)
	assert.True(t, opts.SecurityValidation)
	assert.True(t, opts.OpenAPIMode)                    // Default is true
	assert.False(t, opts.AllowScalarCoercion)           // Default is false
	assert.False(t, opts.AllowXMLBodyValidation)        // Default is false
	assert.False(t, opts.AllowURLEncodedBodyValidation) // Default is false
	assert.False(t, opts.ValidateContentParameters)
	assert.Nil(t, opts.RegexEngine)
	assert.Nil(t, opts.RegexCache)
	assert.NotNil(t, opts.SchemaCache)
	assert.NotNil(t, opts.SchemaResourceCache)
}

func TestNewValidationOptions_WithNilOption(t *testing.T) {
	opts := NewValidationOptions(nil)

	assert.NotNil(t, opts)
	assert.False(t, opts.FormatAssertions)
	assert.False(t, opts.ContentAssertions)
	assert.True(t, opts.SecurityValidation)
	assert.True(t, opts.OpenAPIMode)             // Default is true
	assert.False(t, opts.AllowScalarCoercion)    // Default is false
	assert.False(t, opts.AllowXMLBodyValidation) // Default is false
	assert.Nil(t, opts.RegexEngine)
	assert.Nil(t, opts.RegexCache)
	assert.NotNil(t, opts.SchemaResourceCache)
}

func TestWithFormatAssertions(t *testing.T) {
	opts := NewValidationOptions(WithFormatAssertions())

	assert.True(t, opts.FormatAssertions)
	assert.False(t, opts.ContentAssertions)
	assert.True(t, opts.SecurityValidation)
	assert.True(t, opts.OpenAPIMode)             // Default is true
	assert.False(t, opts.AllowScalarCoercion)    // Default is false
	assert.False(t, opts.AllowXMLBodyValidation) // Default is false
	assert.Nil(t, opts.RegexEngine)
	assert.Nil(t, opts.RegexCache)
}

func TestWithContentAssertions(t *testing.T) {
	opts := NewValidationOptions(WithContentAssertions())

	assert.False(t, opts.FormatAssertions)
	assert.True(t, opts.ContentAssertions)
	assert.True(t, opts.SecurityValidation)
	assert.True(t, opts.OpenAPIMode)             // Default is true
	assert.False(t, opts.AllowScalarCoercion)    // Default is false
	assert.False(t, opts.AllowXMLBodyValidation) // Default is false
	assert.Nil(t, opts.RegexEngine)
	assert.Nil(t, opts.RegexCache)
}

func TestWithoutSecurityValidation(t *testing.T) {
	opts := NewValidationOptions(WithoutSecurityValidation())

	assert.False(t, opts.FormatAssertions)
	assert.False(t, opts.ContentAssertions)
	assert.False(t, opts.SecurityValidation)
	assert.True(t, opts.OpenAPIMode)          // Default is true
	assert.False(t, opts.AllowScalarCoercion) // Default is false
	assert.Nil(t, opts.RegexEngine)
	assert.Nil(t, opts.RegexCache)
}

func TestWithAuthenticationFunc(t *testing.T) {
	called := false
	authFn := func(ctx context.Context, input *AuthenticationInput) error {
		called = true
		assert.NotNil(t, ctx)
		assert.Equal(t, "ApiKeyAuth", input.SecuritySchemeName)
		return nil
	}

	opts := NewValidationOptions(WithAuthenticationFunc(authFn))

	assert.True(t, opts.SecurityValidation)
	assert.NotNil(t, opts.AuthenticationFunc)
	assert.NoError(t, opts.AuthenticationFunc(context.Background(), &AuthenticationInput{
		SecuritySchemeName: "ApiKeyAuth",
	}))
	assert.True(t, called)
}

func TestWithRegexEngine(t *testing.T) {
	// Test with nil regex engine (valid)
	var mockEngine jsonschema.RegexpEngine = nil

	opts := NewValidationOptions(WithRegexEngine(mockEngine))

	assert.False(t, opts.FormatAssertions)
	assert.False(t, opts.ContentAssertions)
	assert.True(t, opts.SecurityValidation)
	assert.True(t, opts.OpenAPIMode)          // Default is true
	assert.False(t, opts.AllowScalarCoercion) // Default is false
	assert.Nil(t, opts.RegexEngine)
	assert.Nil(t, opts.RegexCache)
}

func TestWithExistingOpts(t *testing.T) {
	// Create original options with all settings enabled
	var testEngine jsonschema.RegexpEngine = nil
	schemaCache := validatorcache.NewDefaultCache()
	schemaResourceCache := validatorcache.NewDefaultSchemaResourceCache()
	original := &ValidationOptions{
		RegexEngine:                   testEngine,
		RegexCache:                    &sync.Map{},
		SchemaCache:                   schemaCache,
		SchemaResourceCache:           schemaResourceCache,
		FormatAssertions:              true,
		AllowXMLBodyValidation:        true,
		AllowURLEncodedBodyValidation: true,
		ContentAssertions:             true,
		SecurityValidation:            false,
	}

	// Create new options using existing options
	opts := NewValidationOptions(WithExistingOpts(original))

	assert.Nil(t, opts.RegexEngine) // Both should be nil
	assert.NotNil(t, opts.RegexCache)
	assert.Equal(t, original.AllowXMLBodyValidation, opts.AllowXMLBodyValidation)
	assert.Equal(t, original.AllowURLEncodedBodyValidation, opts.AllowURLEncodedBodyValidation)
	assert.Equal(t, original.FormatAssertions, opts.FormatAssertions)
	assert.Equal(t, original.ContentAssertions, opts.ContentAssertions)
	assert.Equal(t, original.SecurityValidation, opts.SecurityValidation)
	assert.Same(t, schemaCache, opts.SchemaCache)
	assert.Same(t, schemaResourceCache, opts.SchemaResourceCache)
}

func TestValidationOptions_Release(t *testing.T) {
	schemaCache := validatorcache.NewDefaultCache()
	schemaCache.Store(1, &validatorcache.SchemaCacheEntry{RenderedInline: []byte("schema")})

	schemaResourceCache := validatorcache.NewDefaultSchemaResourceCache()
	schemaResourceCache.Store("resource", &validatorcache.SchemaResourceCacheEntry{RenderedInline: []byte("resource")})

	pathTree := radix.NewPathTree()
	pathTree.Insert("/pets", &v3.PathItem{})

	opts := NewValidationOptions(
		WithSchemaCache(schemaCache),
		WithSchemaResourceCache(schemaResourceCache),
		WithPathTree(pathTree),
		WithRegexCache(&sync.Map{}),
		WithCustomFormat("custom", func(v any) error { return nil }),
		WithStrictIgnorePaths("$.body.internal"),
		WithStrictIgnoredHeaders("X-Internal"),
		WithLogger(slog.Default()),
	)

	opts.Release()

	assert.Nil(t, opts.RegexEngine)
	assert.Nil(t, opts.RegexCache)
	assert.Nil(t, opts.AuthenticationFunc)
	assert.Nil(t, opts.Formats)
	assert.Nil(t, opts.SchemaCache)
	assert.Nil(t, opts.SchemaResourceCache)
	assert.Nil(t, opts.PathTree)
	assert.Nil(t, opts.Logger)
	assert.Nil(t, opts.StrictIgnorePaths)
	assert.Nil(t, opts.StrictIgnoredHeaders)

	_, schemaFound := schemaCache.Load(1)
	assert.False(t, schemaFound)

	_, resourceFound := schemaResourceCache.Load("resource")
	assert.False(t, resourceFound)
	assert.Equal(t, 0, pathTree.Size())

	opts.Release()

	var nilOptions *ValidationOptions
	nilOptions.Release()
}

func TestWithExistingOpts_NilSource(t *testing.T) {
	// Test with nil source options
	opts := NewValidationOptions(WithExistingOpts(nil))

	assert.NotNil(t, opts)
	// Should not panic and should have default values
	assert.False(t, opts.FormatAssertions)
	assert.False(t, opts.ContentAssertions)
	assert.True(t, opts.SecurityValidation)
	assert.True(t, opts.OpenAPIMode)             // Default is true
	assert.False(t, opts.AllowScalarCoercion)    // Default is false
	assert.False(t, opts.AllowXMLBodyValidation) // Default is false
	assert.Nil(t, opts.RegexEngine)
	assert.Nil(t, opts.RegexCache)
	assert.NotNil(t, opts.SchemaResourceCache)
}

func TestWithSchemaResourceCache(t *testing.T) {
	schemaResourceCache := validatorcache.NewDefaultSchemaResourceCache()
	opts := NewValidationOptions(WithSchemaResourceCache(schemaResourceCache))

	assert.Same(t, schemaResourceCache, opts.SchemaResourceCache)

	opts = NewValidationOptions(WithSchemaResourceCache(nil))
	assert.Nil(t, opts.SchemaResourceCache)
}

func TestMultipleOptions(t *testing.T) {
	opts := NewValidationOptions(
		WithFormatAssertions(),
		WithContentAssertions(),
		WithXmlBodyValidation(),
	)

	assert.True(t, opts.FormatAssertions)
	assert.True(t, opts.ContentAssertions)
	assert.True(t, opts.SecurityValidation)
	assert.True(t, opts.AllowXMLBodyValidation)
	assert.True(t, opts.OpenAPIMode)          // Default is true
	assert.False(t, opts.AllowScalarCoercion) // Default is false
	assert.Nil(t, opts.RegexEngine)
	assert.Nil(t, opts.RegexCache)
}

func TestOptionOverride(t *testing.T) {
	// Test that later options override earlier ones
	// First set format assertions, then turn them off by not setting them again
	opts := NewValidationOptions(
		WithFormatAssertions(),
		WithContentAssertions(),
	)

	assert.True(t, opts.FormatAssertions)
	assert.True(t, opts.ContentAssertions)
	assert.True(t, opts.SecurityValidation)
	assert.True(t, opts.OpenAPIMode)          // Default is true
	assert.False(t, opts.AllowScalarCoercion) // Default is false
	assert.Nil(t, opts.RegexEngine)
	assert.Nil(t, opts.RegexCache)
}

func TestWithExistingOpts_PartialOverride(t *testing.T) {
	// Create original options
	var testEngine jsonschema.RegexpEngine = nil
	original := &ValidationOptions{
		RegexEngine:        testEngine,
		FormatAssertions:   true,
		ContentAssertions:  true,
		SecurityValidation: false,
	}

	// Create new options using existing options, then override one setting
	opts := NewValidationOptions(
		WithExistingOpts(original),
		WithContentAssertions(), // This should still be true (no change)
	)

	assert.Nil(t, opts.RegexEngine) // Both should be nil
	assert.Nil(t, opts.RegexCache)
	assert.True(t, opts.FormatAssertions)    // From original
	assert.True(t, opts.ContentAssertions)   // Reapplied, but same value
	assert.False(t, opts.SecurityValidation) // From original
}

func TestWithUrlEncodedBodyValidation(t *testing.T) {
	opts := NewValidationOptions(
		WithURLEncodedBodyValidation(),
	)

	assert.True(t, opts.AllowURLEncodedBodyValidation)
}

func TestComplexScenario(t *testing.T) {
	// Test a complex real-world scenario
	var mockEngine jsonschema.RegexpEngine = nil

	// Start with some base options
	baseOpts := &ValidationOptions{
		FormatAssertions:   true,
		SecurityValidation: false,
		// RegexEngine and ContentAssertions are defaults (nil/false)
	}

	// Create new options building on the base
	opts := NewValidationOptions(
		WithExistingOpts(baseOpts),
		WithContentAssertions(),
		WithRegexEngine(mockEngine),
	)

	// Verify all settings are as expected
	assert.True(t, opts.FormatAssertions)    // From base
	assert.True(t, opts.ContentAssertions)   // Added
	assert.False(t, opts.SecurityValidation) // From base
	assert.Nil(t, opts.RegexEngine)          // Should be nil
	assert.Nil(t, opts.RegexCache)
}

func TestMultipleOptionsWithSecurityDisabled(t *testing.T) {
	opts := NewValidationOptions(
		WithFormatAssertions(),
		WithContentAssertions(),
		WithoutSecurityValidation(),
	)

	assert.True(t, opts.FormatAssertions)
	assert.True(t, opts.ContentAssertions)
	assert.False(t, opts.SecurityValidation)
	assert.Nil(t, opts.RegexEngine)
	assert.Nil(t, opts.RegexCache)
}

func TestWithExistingOpts_SecurityValidationCopied(t *testing.T) {
	// Test that SecurityValidation is properly copied
	original := &ValidationOptions{
		SecurityValidation: false,
	}

	opts := NewValidationOptions(WithExistingOpts(original))

	assert.False(t, opts.SecurityValidation)

	// Test the opposite
	original2 := &ValidationOptions{
		SecurityValidation: true,
	}

	opts2 := NewValidationOptions(WithExistingOpts(original2))

	assert.True(t, opts2.SecurityValidation)
}

func TestWithExistingOpts_AuthenticationFuncCopied(t *testing.T) {
	called := false
	authFn := func(context.Context, *AuthenticationInput) error {
		called = true
		return nil
	}

	original := &ValidationOptions{
		AuthenticationFunc: authFn,
	}

	opts := NewValidationOptions(WithExistingOpts(original))

	assert.NotNil(t, opts.AuthenticationFunc)
	assert.NoError(t, opts.AuthenticationFunc(context.Background(), &AuthenticationInput{}))
	assert.True(t, called)
}

func TestBodyCodecAndParityOptions(t *testing.T) {
	decoder := content.DecoderFunc(func(*content.DecodeInput) (any, error) { return "custom", nil })
	encoder := content.EncoderFunc(func(*content.EncodeInput) ([]byte, error) { return []byte("custom"), nil })
	zipLimits := content.ZipLimits{CompressedSize: 1024, ExpandedSize: 2048, Entries: 4, ExpansionRatio: 10}
	opts := NewValidationOptions(
		WithBodyDecoder("application/custom", decoder),
		WithBodyEncoder("application/custom", encoder),
		WithStandardBodyDecoders(),
		WithZipBodyDecoder(zipLimits),
		WithRejectUnsupportedBodyContent(),
		WithRejectUndeclaredRequestBody(),
		WithoutRequestQueryParameterValidation(),
		WithoutRequestBodyValidation(),
		WithoutResponseBodyValidation(),
		WithoutResponseStatusValidation(),
		WithRequestDefaults(),
		WithStrictServerMatching(),
	)
	assert.True(t, opts.RejectUnsupportedBodyContent)
	assert.True(t, opts.RejectUndeclaredRequestBody)
	assert.False(t, opts.ValidateRequestQuery)
	assert.False(t, opts.ValidateRequestBody)
	assert.False(t, opts.ValidateResponseBody)
	assert.False(t, opts.ValidateResponseStatus)
	assert.True(t, opts.RequestDefaults)
	assert.True(t, opts.StrictServerMatching)
	resolved, _, _ := opts.BodyRegistry.Decoder("application/custom")
	require.NotNil(t, resolved)
	value, err := resolved.Decode(nil)
	require.NoError(t, err)
	assert.Equal(t, "custom", value)
	resolvedEncoder, _, _ := opts.BodyRegistry.Encoder("application/custom")
	require.NotNil(t, resolvedEncoder)
	encoded, err := resolvedEncoder.Encode(nil)
	require.NoError(t, err)
	assert.Equal(t, "custom", string(encoded))
	for _, mediaType := range []string{"application/yaml", "application/xml", "multipart/form-data", "text/plain", "application/zip"} {
		resolved, _, _ = opts.BodyRegistry.Decoder(mediaType)
		assert.NotNil(t, resolved, mediaType)
	}
}

func TestCompatibilityCodecAliasesAndContentParameterDecoder(t *testing.T) {
	parameterDecoder := func(context.Context, *ContentParameterInput) (any, *base.Schema, error) {
		return "value", nil, nil
	}
	opts := NewValidationOptions(WithXmlBodyValidation(), WithURLEncodedBodyValidation(), WithContentParameterDecoder(parameterDecoder))
	assert.True(t, opts.AllowXMLBodyValidation)
	assert.True(t, opts.AllowURLEncodedBodyValidation)
	assert.NotNil(t, opts.ContentParameterDecoder)
	assert.True(t, opts.ValidateContentParameters)
	for _, mediaType := range []string{"application/xml", "text/xml", "application/x-www-form-urlencoded"} {
		decoder, _, _ := opts.BodyRegistry.Decoder(mediaType)
		assert.NotNil(t, decoder, mediaType)
	}
}

func TestContentParameterValidationOptionsAndDecoderPrecedence(t *testing.T) {
	opts := NewValidationOptions(WithContentParameterValidation())
	assert.True(t, opts.ValidateContentParameters)
	assert.Nil(t, opts.ContentParameterDecoder)
	opts = NewValidationOptions(WithContentParameterDecoder(nil))
	assert.False(t, opts.ValidateContentParameters)

	opts = NewValidationOptions(WithXmlBodyValidation(), WithStandardBodyDecoders())
	_, genericWins := opts.BodyRegistry.ExactDecoder("application/xml").(content.CompatibilityDecoder)
	assert.False(t, genericWins)
	opts = NewValidationOptions(WithStandardBodyDecoders(), WithXmlBodyValidation())
	marker, compatibilityWins := opts.BodyRegistry.ExactDecoder("application/xml").(content.CompatibilityDecoder)
	require.True(t, compatibilityWins)
	assert.Equal(t, "xml", marker.CompatibilityKind())
}

func TestWithExistingOptsCopiesParityStateAndRegistry(t *testing.T) {
	decoder := content.DecoderFunc(func(*content.DecodeInput) (any, error) { return true, nil })
	parameterDecoder := func(context.Context, *ContentParameterInput) (any, *base.Schema, error) { return nil, nil, nil }
	original := NewValidationOptions(
		WithBodyDecoder("application/custom", decoder), WithRejectUnsupportedBodyContent(),
		WithRejectUndeclaredRequestBody(), WithoutRequestQueryParameterValidation(), WithoutRequestBodyValidation(),
		WithoutResponseBodyValidation(), WithoutResponseStatusValidation(), WithRequestDefaults(),
		WithContentParameterDecoder(parameterDecoder),
		WithStrictServerMatching(),
	)
	copied := NewValidationOptions(WithExistingOpts(original))
	assert.Same(t, original.BodyRegistry, copied.BodyRegistry)
	assert.Equal(t, original.RejectUnsupportedBodyContent, copied.RejectUnsupportedBodyContent)
	assert.Equal(t, original.RejectUndeclaredRequestBody, copied.RejectUndeclaredRequestBody)
	assert.Equal(t, original.ValidateRequestQuery, copied.ValidateRequestQuery)
	assert.Equal(t, original.ValidateRequestBody, copied.ValidateRequestBody)
	assert.Equal(t, original.ValidateResponseBody, copied.ValidateResponseBody)
	assert.Equal(t, original.ValidateResponseStatus, copied.ValidateResponseStatus)
	assert.Equal(t, original.RequestDefaults, copied.RequestDefaults)
	assert.Equal(t, original.StrictServerMatching, copied.StrictServerMatching)
	assert.NotNil(t, copied.ContentParameterDecoder)
	assert.True(t, copied.ValidateContentParameters)
	original.Release()
	assert.Nil(t, original.BodyRegistry)
	assert.Nil(t, original.ContentParameterDecoder)
	assert.False(t, original.ValidateContentParameters)
}

func TestWithExistingOptsBorrowsSharedReleaseState(t *testing.T) {
	schemaCache := validatorcache.NewDefaultCache()
	schemaCache.Store(1, &validatorcache.SchemaCacheEntry{RenderedInline: []byte("schema")})
	pathTree := radix.NewPathTree()
	pathTree.Insert("/pets", &v3.PathItem{})
	original := NewValidationOptions(WithSchemaCache(schemaCache), WithPathTree(pathTree))
	borrowed := NewValidationOptions(WithExistingOpts(original))
	borrowed.Release()
	_, found := schemaCache.Load(1)
	assert.True(t, found)
	assert.Equal(t, 1, pathTree.Size())
	original.Release()
	_, found = schemaCache.Load(1)
	assert.False(t, found)
	assert.Equal(t, 0, pathTree.Size())
}

// Tests for new OpenAPI and scalar coercion configuration options

func TestWithOpenAPIMode(t *testing.T) {
	opts := NewValidationOptions(WithOpenAPIMode())

	assert.True(t, opts.OpenAPIMode)
	assert.False(t, opts.AllowScalarCoercion) // Should be default false
	assert.False(t, opts.FormatAssertions)    // Should be default false
	assert.False(t, opts.ContentAssertions)   // Should be default false
	assert.True(t, opts.SecurityValidation)   // Should be default true
}

func TestWithoutOpenAPIMode(t *testing.T) {
	opts := NewValidationOptions(WithoutOpenAPIMode())

	assert.False(t, opts.OpenAPIMode)
	assert.False(t, opts.AllowScalarCoercion) // Should be default false
	assert.False(t, opts.FormatAssertions)    // Should be default false
	assert.False(t, opts.ContentAssertions)   // Should be default false
	assert.True(t, opts.SecurityValidation)   // Should be default true
}

func TestWithScalarCoercion(t *testing.T) {
	opts := NewValidationOptions(WithScalarCoercion())

	assert.True(t, opts.AllowScalarCoercion)
	assert.True(t, opts.OpenAPIMode)        // Should be default true
	assert.False(t, opts.FormatAssertions)  // Should be default false
	assert.False(t, opts.ContentAssertions) // Should be default false
	assert.True(t, opts.SecurityValidation) // Should be default true
}

func TestWithOpenAPIModeAndScalarCoercion(t *testing.T) {
	opts := NewValidationOptions(
		WithOpenAPIMode(),
		WithScalarCoercion(),
	)

	assert.True(t, opts.OpenAPIMode)
	assert.True(t, opts.AllowScalarCoercion)
	assert.False(t, opts.FormatAssertions)  // Should be default false
	assert.False(t, opts.ContentAssertions) // Should be default false
	assert.True(t, opts.SecurityValidation) // Should be default true
}

func TestWithOpenAPIModeOverride(t *testing.T) {
	// Test that WithoutOpenAPIMode can override WithOpenAPIMode
	opts := NewValidationOptions(
		WithOpenAPIMode(),
		WithoutOpenAPIMode(),
	)

	assert.False(t, opts.OpenAPIMode) // Should be false (last option wins)
	assert.False(t, opts.AllowScalarCoercion)
}

func TestComplexOpenAPIScenario(t *testing.T) {
	// Test a complex scenario with OpenAPI mode and other options
	opts := NewValidationOptions(
		WithFormatAssertions(),
		WithOpenAPIMode(),
		WithScalarCoercion(),
		WithContentAssertions(),
		WithoutSecurityValidation(),
	)

	assert.True(t, opts.OpenAPIMode)
	assert.True(t, opts.AllowScalarCoercion)
	assert.True(t, opts.FormatAssertions)
	assert.True(t, opts.ContentAssertions)
	assert.False(t, opts.SecurityValidation)
	assert.Nil(t, opts.RegexEngine)
	assert.Nil(t, opts.RegexCache)
}

func TestWithExistingOpts_OpenAPIFields(t *testing.T) {
	// Test that OpenAPI fields are properly copied from existing options
	original := &ValidationOptions{
		OpenAPIMode:         true,
		AllowScalarCoercion: true,
		FormatAssertions:    false,
		ContentAssertions:   false,
		SecurityValidation:  true,
	}

	opts := NewValidationOptions(WithExistingOpts(original))

	assert.True(t, opts.OpenAPIMode)
	assert.True(t, opts.AllowScalarCoercion)
	assert.False(t, opts.FormatAssertions)
	assert.False(t, opts.ContentAssertions)
	assert.True(t, opts.SecurityValidation)
}

func TestWithCustomFormat(t *testing.T) {
	// Test WithCustomFormat option
	testFormatFunc := func(v any) error {
		return nil // Simple test format function
	}

	opts := NewValidationOptions(WithCustomFormat("test-format", testFormatFunc))

	assert.NotNil(t, opts.Formats)
	assert.Contains(t, opts.Formats, "test-format")
	assert.NotNil(t, opts.Formats["test-format"])
}

func TestWithSchemaCache(t *testing.T) {
	// Test with nil cache (disables caching)
	opts := NewValidationOptions(WithSchemaCache(nil))
	assert.Nil(t, opts.SchemaCache)

	// Test with default cache by creating a new options object
	optsDefault := NewValidationOptions()
	assert.NotNil(t, optsDefault.SchemaCache, "Default options should have a cache")

	// Test setting a custom cache
	customCache := optsDefault.SchemaCache // Use default cache as custom
	optsCustom := NewValidationOptions(WithSchemaCache(customCache))
	assert.Equal(t, customCache, optsCustom.SchemaCache)
}

func TestWithRegexpCache(t *testing.T) {
	syncMap := &sync.Map{}

	opts := NewValidationOptions(WithRegexCache(syncMap))

	assert.NotNil(t, opts.RegexCache)
}

// Tests for strict mode configuration options

func TestWithStrictMode(t *testing.T) {
	opts := NewValidationOptions(WithStrictMode())

	assert.True(t, opts.StrictMode)
	assert.Nil(t, opts.StrictIgnorePaths)
	assert.Nil(t, opts.StrictIgnoredHeaders)
}

func TestWithStrictIgnorePaths(t *testing.T) {
	paths := []string{"$.body.metadata.*", "$.headers.X-*"}
	opts := NewValidationOptions(WithStrictIgnorePaths(paths...))

	assert.Equal(t, paths, opts.StrictIgnorePaths)
	assert.False(t, opts.StrictMode) // Not enabled by default
}

func TestWithStrictIgnoredHeaders(t *testing.T) {
	headers := []string{"x-custom-header", "x-another-header"}
	opts := NewValidationOptions(WithStrictIgnoredHeaders(headers...))

	assert.Equal(t, headers, opts.StrictIgnoredHeaders)
	assert.False(t, opts.strictIgnoredHeadersMerge)
}

func TestWithStrictIgnoredHeadersExtra(t *testing.T) {
	headers := []string{"x-extra-header"}
	opts := NewValidationOptions(WithStrictIgnoredHeadersExtra(headers...))

	assert.Equal(t, headers, opts.StrictIgnoredHeaders)
	assert.True(t, opts.strictIgnoredHeadersMerge)
}

func TestGetEffectiveStrictIgnoredHeaders_Default(t *testing.T) {
	opts := NewValidationOptions()

	headers := opts.GetEffectiveStrictIgnoredHeaders()

	assert.NotNil(t, headers)
	assert.Contains(t, headers, "content-type")
	assert.Contains(t, headers, "authorization")
}

func TestGetEffectiveStrictIgnoredHeaders_Replace(t *testing.T) {
	customHeaders := []string{"x-only-this"}
	opts := NewValidationOptions(WithStrictIgnoredHeaders(customHeaders...))

	headers := opts.GetEffectiveStrictIgnoredHeaders()

	assert.Equal(t, customHeaders, headers)
	assert.NotContains(t, headers, "content-type") // Default headers are replaced
}

func TestGetEffectiveStrictIgnoredHeaders_Merge(t *testing.T) {
	extraHeaders := []string{"x-extra-header"}
	opts := NewValidationOptions(WithStrictIgnoredHeadersExtra(extraHeaders...))

	headers := opts.GetEffectiveStrictIgnoredHeaders()

	// Should have both defaults and extras
	assert.Contains(t, headers, "content-type")   // From defaults
	assert.Contains(t, headers, "x-extra-header") // From extras
	assert.Contains(t, headers, "authorization")  // From defaults
}

func TestWithLogger(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(nil, nil))
	opts := NewValidationOptions(WithLogger(logger))

	assert.Equal(t, logger, opts.Logger)
}

func TestWithExistingOpts_StrictFields(t *testing.T) {
	original := &ValidationOptions{
		StrictMode:                true,
		StrictRejectReadOnly:      true,
		StrictRejectWriteOnly:     true,
		StrictIgnorePaths:         []string{"$.body.*"},
		StrictIgnoredHeaders:      []string{"x-custom"},
		strictIgnoredHeadersMerge: true,
		Logger:                    slog.New(slog.NewTextHandler(nil, nil)),
	}

	opts := NewValidationOptions(WithExistingOpts(original))

	assert.True(t, opts.StrictMode)
	assert.True(t, opts.StrictRejectReadOnly)
	assert.True(t, opts.StrictRejectWriteOnly)
	assert.Equal(t, original.StrictIgnorePaths, opts.StrictIgnorePaths)
	assert.Equal(t, original.StrictIgnoredHeaders, opts.StrictIgnoredHeaders)
	assert.True(t, opts.strictIgnoredHeadersMerge)
	assert.Equal(t, original.Logger, opts.Logger)
}

func TestWithStrictRejectReadOnly(t *testing.T) {
	opts := NewValidationOptions(WithStrictRejectReadOnly())
	assert.True(t, opts.StrictRejectReadOnly)
}

func TestWithStrictRejectWriteOnly(t *testing.T) {
	opts := NewValidationOptions(WithStrictRejectWriteOnly())
	assert.True(t, opts.StrictRejectWriteOnly)
}

func TestStrictModeWithIgnorePaths(t *testing.T) {
	paths := []string{"$.body.metadata.*"}
	opts := NewValidationOptions(
		WithStrictMode(),
		WithStrictIgnorePaths(paths...),
	)

	assert.True(t, opts.StrictMode)
	assert.Equal(t, paths, opts.StrictIgnorePaths)
}

func TestWithPathTree(t *testing.T) {
	// Use a mock/nil path tree — WithPathTree just sets the field
	opts := NewValidationOptions(WithPathTree(nil))
	assert.Nil(t, opts.PathTree)

	// TestWithPathTree with a real value — use a custom implementation
	// We can verify the field is set using a simple check
	opts2 := &ValidationOptions{}
	WithPathTree(nil)(opts2)
	assert.Nil(t, opts2.PathTree)
}

func TestDisablePathTree(t *testing.T) {
	opts := NewValidationOptions(DisablePathTree())
	assert.True(t, opts.IsPathTreeDisabled())
}

func TestIsPathTreeDisabled_Default(t *testing.T) {
	opts := NewValidationOptions()
	assert.False(t, opts.IsPathTreeDisabled())
}

func TestWithExistingOpts_PathTreeFields(t *testing.T) {
	original := NewValidationOptions(DisablePathTree())

	opts := NewValidationOptions(WithExistingOpts(original))

	assert.True(t, opts.IsPathTreeDisabled())
	assert.Nil(t, opts.PathTree)
}

func TestWithSchemaURLLoader(t *testing.T) {
	loader := jsonschema.SchemeURLLoader{}
	opts := NewValidationOptions(WithSchemaURLLoader(loader))
	assert.Equal(t, loader, opts.SchemaURLLoader)

	opts = NewValidationOptions(WithSchemaURLLoader(loader), WithSchemaURLLoader(nil))
	assert.Nil(t, opts.SchemaURLLoader)
}

func TestWithExistingOpts_SchemaURLLoader(t *testing.T) {
	original := NewValidationOptions(WithSchemaURLLoader(jsonschema.SchemeURLLoader{}))
	opts := NewValidationOptions(WithExistingOpts(original))
	assert.Equal(t, original.SchemaURLLoader, opts.SchemaURLLoader)
}
