// Copyright 2023-2026 Princess Beef Heavy Industries, LLC / Dave Shanley
// SPDX-License-Identifier: MIT

package schema_validation

import (
	"testing"

	"github.com/pb33f/go-yaml"
	"github.com/pb33f/testify/require"
)

func TestMappingKeyPathOwnsFirstErrorAcrossSiblings(t *testing.T) {
	var doc yaml.Node
	require.NoError(t, yaml.Unmarshal([]byte("valid: [{nested: ok}]\na/b~c: [{ok: yes}, {nested: {42: bad}}]\nlater: {7: bad}\n"), &doc))
	prefix := make([]string, 1, 16)
	prefix[0] = "root"
	found := findNonStringMappingKeyInNode(&doc, prefix)
	require.NotNil(t, found)
	// Overwrite all scratch storage, including the prefix supplied by the caller.
	clear(prefix[:cap(prefix)])
	require.Equal(t, []string{"root", "a/b~c", "1", "nested", "42"}, found.Path)
	require.Equal(t, "42", found.Value)
	require.Equal(t, 2, found.Line)
	require.Equal(t, "/root/a~1b~0c/1/nested/42", buildNonStringMappingKeyError(found).Context)
}

func TestMappingKeyPathThroughMergedAlias(t *testing.T) {
	var doc yaml.Node
	require.NoError(t, yaml.Unmarshal([]byte("defaults: &good {ok: true}\ninvalid: &bad {404: missing}\nresponse: {<<: [*good, *bad]}\n"), &doc))
	mapping := doc.Content[0]
	response := &yaml.Node{Kind: yaml.MappingNode, Content: mapping.Content[4:]}
	found := findNonStringMappingKey(response)
	require.NotNil(t, found)
	require.Equal(t, []string{"response", "404"}, found.Path)
	require.Equal(t, 2, found.Line)
}

func TestMappingKeyPathGrowsBeyondInitialCapacity(t *testing.T) {
	node := &yaml.Node{Kind: yaml.MappingNode, Content: []*yaml.Node{{Kind: yaml.ScalarNode, Tag: "!!int", Value: "200"}, {Kind: yaml.ScalarNode}}}
	for range 64 {
		node = &yaml.Node{Kind: yaml.SequenceNode, Content: []*yaml.Node{node}}
	}
	key := findNonStringMappingKey(node)
	require.NotNil(t, key)
	require.Len(t, key.Path, 65)
	for _, segment := range key.Path[:64] {
		require.Equal(t, "0", segment)
	}
	require.Equal(t, "200", key.Path[64])
}

func BenchmarkFindNonStringMappingKey(b *testing.B) {
	var doc yaml.Node
	require.NoError(b, yaml.Unmarshal([]byte("paths: {'/pets': {get: {responses: {'200': {description: ok}}}}}\n"), &doc))
	b.ReportAllocs()
	for b.Loop() {
		if findNonStringMappingKey(&doc) != nil {
			b.Fatal("unexpected non-string key")
		}
	}
}
