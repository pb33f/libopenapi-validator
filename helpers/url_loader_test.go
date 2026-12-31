// Copyright 2023-2024 Princess Beef Heavy Industries, LLC / Dave Shanley
// https://pb33f.io

package helpers

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/pb33f/testify/require"

	"github.com/pb33f/libopenapi-validator/config"
)

// Test the Load function for a successful case
func TestHTTPURLLoader_Load_Success(t *testing.T) {
	// Create a mock HTTP server that returns a 200 response
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, `{"success": true}`)
	}))
	defer server.Close()

	loader := NewHTTPURLLoader(false)

	// Test the Load function
	_, err := loader.Load(server.URL)
	require.NoError(t, err)
}

// Test the Load function when the server returns a non-200 response
func TestHTTPURLLoader_Load_NonOKStatus(t *testing.T) {
	// Create a mock HTTP server that returns a 404 response
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "not found", http.StatusNotFound)
	}))
	defer server.Close()

	loader := NewHTTPURLLoader(false)

	// Test the Load function
	_, err := loader.Load(server.URL)
	require.Error(t, err)
	require.Contains(t, err.Error(), "returned status code 404")
}

// Test the Load function when the server returns an error
func TestHTTPURLLoader_Load_Error(t *testing.T) {
	loader := NewHTTPURLLoader(false)

	// Test the Load function with an invalid URL
	_, err := loader.Load("http://invalid-url")
	require.Error(t, err)
}

// Test the Load function with an insecure TLS config
func TestHTTPURLLoader_Load_Insecure(t *testing.T) {
	// Create a mock HTTPS server
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, `{"secure": true}`)
	}))
	defer server.Close()

	loader := NewHTTPURLLoader(true)

	// Test the Load function
	_, err := loader.Load(server.URL)
	require.NoError(t, err)
}

// Test the NewHTTPURLLoader function with insecure set to false
func TestNewHTTPURLLoader_Secure(t *testing.T) {
	loader := NewHTTPURLLoader(false)
	require.NotNil(t, loader)

	// Assert that the loader has the correct timeout and secure transport
	client := (*http.Client)(loader)
	require.Equal(t, 15*time.Second, client.Timeout)
	require.Nil(t, client.Transport) // Transport should be nil when secure
}

// Test the NewHTTPURLLoader function with insecure set to true
func TestNewHTTPURLLoader_Insecure(t *testing.T) {
	loader := NewHTTPURLLoader(true)
	require.NotNil(t, loader)

	// Assert that the loader has an insecure transport configuration
	client := (*http.Client)(loader)
	transport, ok := client.Transport.(*http.Transport)
	require.True(t, ok)
	require.NotNil(t, transport.TLSClientConfig)
	require.True(t, transport.TLSClientConfig.InsecureSkipVerify)
}

// Test the NewCompilerLoader function
func TestNewCompilerLoader(t *testing.T) {
	loader := NewCompilerLoader()
	require.NotNil(t, loader)

	// Assert that the loader contains the correct schemes
	require.NotNil(t, loader["http"])
	require.NotNil(t, loader["https"])
	require.NotNil(t, loader["file"])
}

type loaderFunc func(url string) (any, error)

func (f loaderFunc) Load(url string) (any, error) { return f(url) }

func TestNewCompiledSchema_MetaschemasNeedNoLoader(t *testing.T) {
	options := config.NewValidationOptions(config.WithSchemaLoader(loaderFunc(func(url string) (any, error) {
		t.Errorf("asked to load %s", url)
		return nil, ErrSchemaNotLoaded
	})))
	for _, metaschema := range []string{
		"http://json-schema.org/draft-04/schema#",
		"http://json-schema.org/draft-07/schema#",
		"https://json-schema.org/draft/2019-09/schema",
		"https://json-schema.org/draft/2020-12/schema",
		"https://spec.openapis.org/oas/3.1/dialect/base",
		"https://spec.openapis.org/oas/3.1/dialect/2024-11-10",
		"https://spec.openapis.org/oas/3.2/dialect/2025-09-17",
	} {
		schema, err := NewCompiledSchema("test", []byte(`{"$schema":"`+metaschema+`","type":"object","properties":{"a":{"type":"string"}}}`), options)
		require.NoError(t, err, metaschema)
		require.NoError(t, schema.Validate(map[string]any{"a": "x"}), metaschema)
		require.Error(t, schema.Validate(map[string]any{"a": true}), metaschema)

		// schemas are still checked against the metaschema.
		_, err = NewCompiledSchema("test", []byte(`{"$schema":"`+metaschema+`","type":"nothing"}`), options)
		require.ErrorContains(t, err, "not valid against metaschema", metaschema)
	}
}

func TestNewCompiledSchema_LoadsOnlyWithSuppliedLoader(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		fmt.Fprintln(w, `{"$schema":"https://json-schema.org/draft/2020-12/schema","const":"loaded"}`)
	}))
	defer server.Close()
	schema := []byte(`{"properties":{"a":{"$dynamicRef":"` + server.URL + `/schema.json"}}}`)

	for _, options := range []*config.ValidationOptions{nil, config.NewValidationOptions()} {
		_, err := NewCompiledSchema("test", schema, options)
		require.ErrorContains(t, err, ErrSchemaNotLoaded.Error())
	}
	require.Zero(t, requests)

	compiled, err := NewCompiledSchema("test", schema, config.NewValidationOptions(config.WithSchemaLoader(NewCompilerLoader())))
	require.NoError(t, err)
	require.Equal(t, 1, requests)
	require.NoError(t, compiled.Validate(map[string]any{"a": "loaded"}))
	require.Error(t, compiled.Validate(map[string]any{"a": "other"}))
}
