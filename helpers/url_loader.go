// Copyright 2023-2026 Princess Beef Heavy Industries, LLC / Dave Shanley
// https://pb33f.io

package helpers

import (
	"crypto/tls"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"time"

	"github.com/pb33f/jsonschema/v6"

	"github.com/pb33f/libopenapi-validator/config"
)

// HTTPURLLoader is a type that implements the Loader interface for loading schemas from HTTP URLs.
// this change was made in jsonschema v6. The httploader package was removed and the HTTPURLLoader
// type was introduced.
// https://github.com/santhosh-tekuri/jsonschema/blob/boon/example_http_test.go
// TODO: make all this stuff configurable, right now it's all hard wired and not very flexible.
//
//	use interfaces and abstractions on all this.
type HTTPURLLoader http.Client

func (l *HTTPURLLoader) Load(url string) (any, error) {
	client := (*http.Client)(l)
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		_ = resp.Body.Close()
		return nil, fmt.Errorf("%s returned status code %d", url, resp.StatusCode)
	}
	defer resp.Body.Close()

	return jsonschema.UnmarshalJSON(resp.Body)
}

func NewHTTPURLLoader(insecure bool) *HTTPURLLoader {
	httpLoader := HTTPURLLoader(http.Client{
		Timeout: 15 * time.Second,
	})
	if insecure {
		httpLoader.Transport = &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		}
	}
	return &httpLoader
}

// NewCompilerLoader returns a loader that reads any file and requests any HTTP address a schema names. Schemas are
// compiled without it unless it is supplied through config.WithSchemaLoader.
func NewCompilerLoader() jsonschema.SchemeURLLoader {
	return jsonschema.SchemeURLLoader{
		"file":  jsonschema.FileLoader{},
		"http":  NewHTTPURLLoader(false),
		"https": NewHTTPURLLoader(false),
	}
}

// ErrSchemaNotLoaded is the reason a schema does not compile when it names an address that is neither part of the
// document nor supplied by a loader.
var ErrSchemaNotLoaded = errors.New("schemas are not loaded from other addresses, unless config.WithSchemaLoader supplies a loader")

// openAPIDialect matches the addresses of the Schema Object dialects, such as https://spec.openapis.org/oas/3.1/dialect/base
var openAPIDialect = regexp.MustCompile(`^https://spec\.openapis\.org/oas/3\.\d+/dialect/[\w.-]+$`)

// schemaLoader decides what a schema gets for an address it names that is not among its resources. The author of a
// document chooses those addresses, so they are only loaded with a loader that the caller supplied.
// The compiler has the JSON Schema metaschemas built in and never asks for them.
type schemaLoader struct {
	supplied jsonschema.URLLoader
}

func newSchemaLoader(options *config.ValidationOptions) schemaLoader {
	if options == nil {
		return schemaLoader{}
	}
	return schemaLoader{supplied: options.SchemaLoader}
}

func (l schemaLoader) Load(url string) (any, error) {
	if openAPIDialect.MatchString(url) {
		// An OpenAPI dialect is JSON Schema 2020-12 with one more vocabulary, which validators may ignore.
		const draft = "https://json-schema.org/draft/2020-12/schema"
		return map[string]any{"$id": url, "$schema": draft, "$dynamicAnchor": "meta", "$ref": draft}, nil
	}
	if l.supplied == nil {
		return nil, ErrSchemaNotLoaded
	}
	return l.supplied.Load(url)
}
