// Copyright 2023-2026 Princess Beef Heavy Industries, LLC / Dave Shanley
// SPDX-License-Identifier: MIT

package schema_validation

import (
	"testing"

	"github.com/pb33f/go-yaml"
	"github.com/pb33f/testify/assert"
	"github.com/pb33f/testify/require"
)

func TestLocateSchemaPropertyNodeByJSONPath_BadNode(t *testing.T) {
	assert.Nil(t, LocateSchemaPropertyNodeByJSONPath(nil, ""))
	assert.Nil(t, LocateSchemaPropertyNodeByJSONPath(nil, "/components"))
}

func TestLocateSchemaPropertyNode_EmptyPath(t *testing.T) {
	assert.Nil(t, locateSchemaPropertyNode(nil, ""))
}

func TestLocateSchemaPropertyNodeByJSONPathFallback_AbsoluteKeywordLocation(t *testing.T) {
	var root yaml.Node
	require.NoError(t, yaml.Unmarshal([]byte(`components:
  schemas:
    Pet:
      type: object
      properties:
        id:
          type: integer`), &root))

	located := LocateSchemaPropertyNodeByJSONPathFallback(
		root.Content[0],
		"/items/$ref/properties/id/type",
		"https://libopenapi-validator.local/schema/root.json#/components/schemas/Pet/properties/id/type",
	)

	require.NotNil(t, located)
	assert.Equal(t, "integer", located.Value)
}

func TestLocateSchemaPropertyNodeByJSONPath_PreservesHashInLocalPointerNames(t *testing.T) {
	var root yaml.Node
	require.NoError(t, yaml.Unmarshal([]byte(`components:
  schemas:
    Model#v1#beta:
      type: object
      properties:
        id#value:
          type: string`), &root))

	located := LocateSchemaPropertyNodeByJSONPath(
		root.Content[0],
		"/components/schemas/Model#v1#beta/properties/id#value/type",
	)

	require.NotNil(t, located)
	assert.Equal(t, "string", located.Value)
}

// Names in a document reach the locator inside a location. They are keys to look up, whatever they contain.
func TestLocateSchemaPropertyNodeByJSONPath_NamesAreNotQueries(t *testing.T) {
	var root yaml.Node
	require.NoError(t, yaml.Unmarshal([]byte(`paths:
  /x: {get: decoy}
  "/x']..*['get": {get: injected}
  "/it's": {get: quote}
  /~user: {get: tilde}
  /100%: {get: percent}
  /a b+c: {get: space and plus}
  "": {get: empty}
responses:
  '5': number
list: [zero, one]`), &root))
	many := &yaml.Node{Kind: yaml.SequenceNode}
	for range 150 {
		many.Content = append(many.Content, &yaml.Node{Kind: yaml.ScalarNode, Value: "many"})
	}
	root.Content[0].Content = append(root.Content[0].Content, &yaml.Node{Kind: yaml.ScalarNode, Value: "many"}, many)

	for location, expected := range map[string]string{
		"/paths/~1x']..*['get/get":            "injected",
		"#/paths/~1x%27%5D..%2A%5B%27get/get": "injected",
		"/paths/~1it's/get":                   "quote",
		"/paths/~1~0user/get":                 "tilde",
		"/paths/~1100%/get":                   "percent",
		"#/paths/~1100%25/get":                "percent",
		"#/paths/~1a%20b+c/get":               "space and plus",
		"/paths//get":                         "empty",
		"/responses/5":                        "number",
		"/list/1":                             "one",
		"list/1":                              "one",
		"/many/149":                           "many",
		"/list/2":                             "",
		"/list/-1":                            "",
		"/list/one":                           "",
		"/list/1/none":                        "",
		"/paths/~1x']..*":                     "",
		"/paths/*/get":                        "",
		"#":                                   "",
		"#/":                                  "",
	} {
		// the document node and the node inside it are both accepted.
		for _, doc := range []*yaml.Node{&root, root.Content[0]} {
			located := LocateSchemaPropertyNodeByJSONPath(doc, location)
			if expected == "" {
				assert.Nil(t, located, location)
			} else if assert.NotNil(t, located, location) {
				assert.Equal(t, expected, located.Value, location)
			}
		}
	}
}

func TestLocateSchemaPropertyNodeByJSONPathWithResources_UsesExternalResourceNode(t *testing.T) {
	var entry yaml.Node
	require.NoError(t, yaml.Unmarshal([]byte(`components:
  schemas:
    Entry:
      $ref: './models.yaml#/components/schemas/Model#v1#beta'`), &entry))

	var external yaml.Node
	require.NoError(t, yaml.Unmarshal([]byte(`components:
  schemas:
    Model#v1#beta:
      type: object
      properties:
        id:
          type: integer`), &external))

	located := LocateSchemaPropertyNodeByJSONPathWithResources(
		entry.Content[0],
		map[string]*yaml.Node{"/tmp/models.yaml": &external},
		"/components/schemas/Entry/$ref/properties/id/type",
		"file:///tmp/models.yaml#/components/schemas/Model#v1#beta/properties/id/type",
	)

	require.NotNil(t, located)
	assert.Equal(t, "integer", located.Value)
}

func TestLocateSchemaPropertyNodeByJSONPathWithResources_UsesEntryResourceForLocalPointer(t *testing.T) {
	var entry yaml.Node
	require.NoError(t, yaml.Unmarshal([]byte(`components:
  schemas:
    Entry:
      type: object
      properties:
        id:
          type: string`), &entry))

	var fallback yaml.Node
	require.NoError(t, yaml.Unmarshal([]byte(`components:
  schemas:
    Entry:
      type: object
      properties:
        id:
          type: integer`), &fallback))

	located := LocateSchemaPropertyNodeByJSONPathWithResources(
		fallback.Content[0],
		map[string]*yaml.Node{"": entry.Content[0]},
		"/components/schemas/Missing/properties/id/type",
		"#/components/schemas/Entry/properties/id/type",
	)

	require.NotNil(t, located)
	assert.Equal(t, "string", located.Value)
}

func TestSplitKeywordLocation_DoesNotTreatLocalPointerHashAsResource(t *testing.T) {
	resourceName, pointer := splitKeywordLocation("/components/schemas/Model#v1#beta/properties/id/type")

	assert.Empty(t, resourceName)
	assert.Equal(t, "/components/schemas/Model#v1#beta/properties/id/type", pointer)

	resourceName, pointer = splitKeywordLocation("https://example.com/models.yaml#/components/schemas/Model#v1#beta")

	assert.Equal(t, "https://example.com/models.yaml", resourceName)
	assert.Equal(t, "#/components/schemas/Model#v1#beta", pointer)

	resourceName, pointer = splitKeywordLocation("schema")

	assert.Empty(t, resourceName)
	assert.Equal(t, "schema", pointer)
}

func TestLookupResourceNode_EdgeCases(t *testing.T) {
	assert.Nil(t, lookupResourceNode(nil, "https://example.com/models.yaml"))
	assert.Nil(t, lookupResourceNode(nil, "file:///tmp/%zz"))

	escapedPathNode := &yaml.Node{Kind: yaml.MappingNode}
	located := lookupResourceNode(
		map[string]*yaml.Node{"/tmp/models with space.yaml": escapedPathNode},
		"file:///tmp/models%20with%20space.yaml",
	)

	assert.Same(t, escapedPathNode, located)

	canonicalPathNode := &yaml.Node{Kind: yaml.MappingNode}
	located = lookupResourceNode(
		map[string]*yaml.Node{"file:///tmp/models.yaml": canonicalPathNode},
		"file://localhost/tmp/models.yaml",
	)

	assert.Same(t, canonicalPathNode, located)

	parsedStringNode := &yaml.Node{Kind: yaml.MappingNode}
	located = lookupResourceNode(
		map[string]*yaml.Node{"file:///tmp/models%20with%20space.yaml": parsedStringNode},
		"file:///tmp/models with space.yaml",
	)

	assert.Same(t, parsedStringNode, located)
}
