// Copyright 2023-2026 Princess Beef Heavy Industries, LLC / Dave Shanley
// SPDX-License-Identifier: MIT

package schema_validation

import (
	"net/url"
	"strconv"
	"strings"

	"github.com/go-openapi/jsonpointer"
	"github.com/pb33f/go-yaml"
)

// LocateSchemaPropertyNodeByJSONPath will locate a schema property node by its location, a JSON Pointer such as
// #/components/schemas/MySchema/properties/MyProperty
func LocateSchemaPropertyNodeByJSONPath(doc *yaml.Node, JSONPath string) *yaml.Node {
	return locateSchemaPropertyNode(rootContentNode(doc), normalizeKeywordLocation(JSONPath))
}

// LocateSchemaPropertyNodeByJSONPathFallback locates a schema node using a primary and fallback keyword location.
func LocateSchemaPropertyNodeByJSONPathFallback(doc *yaml.Node, primaryLocation, fallbackLocation string) *yaml.Node {
	return LocateSchemaPropertyNodeByJSONPathWithResources(doc, nil, primaryLocation, fallbackLocation)
}

// LocateSchemaPropertyNodeByJSONPathWithResources locates a schema node, selecting external resource nodes when available.
func LocateSchemaPropertyNodeByJSONPathWithResources(
	doc *yaml.Node,
	resourceNodes map[string]*yaml.Node,
	primaryLocation, fallbackLocation string,
) *yaml.Node {
	located := locateSchemaPropertyNodeByKeywordLocation(doc, resourceNodes, primaryLocation)
	if located != nil || fallbackLocation == "" {
		return located
	}
	return locateSchemaPropertyNodeByKeywordLocation(doc, resourceNodes, fallbackLocation)
}

func normalizeKeywordLocation(location string) string {
	_, pointer := splitKeywordLocation(location)
	return pointer
}

func locateSchemaPropertyNodeByKeywordLocation(
	doc *yaml.Node,
	resourceNodes map[string]*yaml.Node,
	location string,
) *yaml.Node {
	resourceName, pointer := splitKeywordLocation(location)
	sourceNode := doc
	if resourceNodes != nil {
		if resourceName != "" {
			if resourceNode := lookupResourceNode(resourceNodes, resourceName); resourceNode != nil {
				sourceNode = resourceNode
			}
		} else if strings.HasPrefix(location, "#") {
			if resourceNode := resourceNodes[""]; resourceNode != nil {
				sourceNode = resourceNode
			}
		}
	}
	return LocateSchemaPropertyNodeByJSONPath(rootContentNode(sourceNode), pointer)
}

func lookupResourceNode(resourceNodes map[string]*yaml.Node, resourceName string) *yaml.Node {
	if resourceNode := resourceNodes[resourceName]; resourceNode != nil {
		return resourceNode
	}
	if !strings.HasPrefix(resourceName, "file:") {
		return resourceNodes[canonicalResourceName(resourceName)]
	}

	parsedURL, err := url.Parse(resourceName)
	if err != nil || parsedURL.Scheme != "file" || parsedURL.Path == "" {
		return nil
	}

	if resourceNode := resourceNodes[parsedURL.String()]; resourceNode != nil {
		return resourceNode
	}
	filePath, _ := url.PathUnescape(parsedURL.Path)
	if resourceNode := resourceNodes[filePath]; resourceNode != nil {
		return resourceNode
	}
	return resourceNodes[canonicalResourceName(filePath)]
}

func splitKeywordLocation(location string) (string, string) {
	if location == "" || strings.HasPrefix(location, "#") || strings.HasPrefix(location, "/") {
		return "", location
	}

	hashIndex := strings.Index(location, "#")
	if hashIndex < 0 {
		return "", location
	}
	return location[:hashIndex], location[hashIndex:]
}

func rootContentNode(node *yaml.Node) *yaml.Node {
	if node != nil && node.Kind == yaml.DocumentNode && len(node.Content) > 0 {
		return node.Content[0]
	}
	return node
}

// locateSchemaPropertyNode follows a JSON Pointer down from a node. The names in it come from the document, so they
// are only ever compared with keys. Written into a JSONPath, a name can hold a query of its own, and one that never ends.
func locateSchemaPropertyNode(node *yaml.Node, pointer string) *yaml.Node {
	pointer = strings.TrimPrefix(strings.TrimPrefix(pointer, "#"), "/")
	if pointer == "" {
		return nil
	}
	for segment := range strings.SplitSeq(pointer, "/") {
		if node = locateChildNode(node, segment); node == nil {
			return nil
		}
	}
	return node
}

func locateChildNode(node *yaml.Node, segment string) *yaml.Node {
	if node == nil {
		return nil
	}
	switch node.Kind {
	case yaml.MappingNode:
		if child := mappingValue(node, jsonpointer.Unescape(segment)); child != nil {
			return child
		}
		// Absolute keyword locations are URLs, with their names percent-encoded.
		if decoded, err := url.PathUnescape(segment); err == nil && decoded != segment {
			return mappingValue(node, jsonpointer.Unescape(decoded))
		}
	case yaml.SequenceNode:
		if i, err := strconv.Atoi(segment); err == nil && i >= 0 && i < len(node.Content) {
			return node.Content[i]
		}
	}
	return nil
}
