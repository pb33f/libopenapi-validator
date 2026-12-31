// Copyright 2023-2026 Princess Beef Heavy Industries, LLC / Dave Shanley
// SPDX-License-Identifier: MIT

package schema_validation

import (
	"fmt"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/pb33f/go-yaml"
	"github.com/pb33f/jsonschema/v6"
	"github.com/pb33f/libopenapi/datamodel/high/base"
	lowbase "github.com/pb33f/libopenapi/datamodel/low/base"
	"github.com/pb33f/libopenapi/index"
	"github.com/pb33f/libopenapi/utils"

	"github.com/pb33f/libopenapi-validator/cache"
	"github.com/pb33f/libopenapi-validator/config"
	"github.com/pb33f/libopenapi-validator/helpers"
)

const syntheticSchemaResourceBase = "https://libopenapi-validator.local/schema/"

// renderSchemaWithRefs keeps fallback rendering testable without depending on libopenapi internals failing.
var renderSchemaWithRefs = func(schema *base.Schema) ([]byte, error) {
	return schema.Render()
}

var renderSchemaForValidation = RenderSchemaForValidation

// documentLoader supplies the parts of a document that the compiler asks for by address: a schema by its $id, or a file
// that only other parts of a registered file refer to, since the compiler goes through the whole of a file for any part
// of it. They come from the index, so nothing is read or requested. Other addresses are left to the caller's loader.
type documentLoader struct {
	index    *index.SpecIndex
	purpose  SchemaValidationPurpose
	version  float32
	options  *config.ValidationOptions
	nodes    map[string]*yaml.Node
	supplied jsonschema.URLLoader
}

func (l *documentLoader) Load(address string) (any, error) {
	if node := l.documentNode(address); node != nil {
		rendered, err := addSchemaDocumentResource(nil, l.nodes, address, node, l.purpose, l.options.SchemaResourceCache)
		if err != nil {
			return nil, err
		}
		return helpers.DecodeSchemaResource(rendered.RenderedJSON, l.options, l.version)
	}
	if l.supplied == nil {
		return nil, helpers.ErrSchemaNotLoaded
	}
	return l.supplied.Load(address)
}

func (l *documentLoader) documentNode(address string) *yaml.Node {
	if entry := l.index.GetSchemaById(address); entry != nil {
		return entry.SchemaNode
	}
	rolodex := l.index.GetRolodex()
	if rolodex == nil {
		return nil
	}
	if entry := rolodex.LookupSchemaById(address); entry != nil {
		return entry.SchemaNode
	}
	for _, file := range rolodex.GetIndexes() {
		if file.GetSpecAbsolutePath() != "" && resourceNameForIndex(file, 0) == address {
			return file.GetRootNode()
		}
	}
	return nil
}

// withDocumentLoader returns a copy of the options that loads the schema's own document from its index. The nodes it
// loads are added to nodes, where failures find their source.
func withDocumentLoader(
	schema *base.Schema,
	purpose SchemaValidationPurpose,
	options *config.ValidationOptions,
	version float32,
	nodes map[string]*yaml.Node,
) *config.ValidationOptions {
	if schema == nil || schema.GoLow() == nil || schema.GoLow().GetIndex() == nil {
		return options
	}
	var loading config.ValidationOptions
	if options != nil {
		loading = *options
	}
	loading.SchemaLoader = &documentLoader{
		index:    schema.GoLow().GetIndex(),
		purpose:  purpose,
		version:  version,
		options:  &loading,
		nodes:    nodes,
		supplied: loading.SchemaLoader,
	}
	return &loading
}

// CompiledValidationSchema contains a schema compiled for validation plus the rendered schema context.
type CompiledValidationSchema struct {
	RenderedInline  []byte
	ReferenceSchema string
	RenderedJSON    []byte
	RenderedNode    *yaml.Node
	ResourceNodes   map[string]*yaml.Node
	CompiledSchema  *jsonschema.Schema
}

// schemaDocumentResourceSet is the in-memory set of JSON Schema resources passed to jsonschema.
type schemaDocumentResourceSet struct {
	resources     map[string][]byte
	resourceNodes map[string]*yaml.Node
	entryName     string
	entryNode     *yaml.Node
}

// schemaResourceBuildState tracks resource identity and recursion guards while walking reachable refs.
type schemaResourceBuildState struct {
	resourceNames map[*index.SpecIndex]string
	seenRefs      map[string]struct{}
	seenNodes     map[*yaml.Node]struct{}
}

// CompileSchemaForValidation compiles a schema for validation while preserving reachable references.
func CompileSchemaForValidation(
	schema *base.Schema,
	purpose SchemaValidationPurpose,
	options *config.ValidationOptions,
	version float32,
) (*CompiledValidationSchema, error) {
	if schema == nil {
		return nil, nil
	}

	rendered, err := renderRootSchemaForValidation(schema, purpose)
	if err != nil {
		return nil, err
	}

	if purpose == SchemaValidationPurposeGeneric && singleSchemaCompilePreferred(rendered) {
		return compileSingleValidationSchema(schema, rendered, purpose, options, version)
	}

	var resourceCache cache.SchemaResourceCache
	if options != nil {
		resourceCache = options.SchemaResourceCache
	}

	resourceSet, err := buildSchemaDocumentResources(schema, purpose, resourceCache)
	if err != nil {
		return nil, err
	}

	if resourceSet == nil || len(resourceSet.resources) == 0 || resourceSet.entryName == "" {
		return compileSingleValidationSchema(schema, rendered, purpose, options, version)
	}

	compiled, compileErr := helpers.NewCompiledSchemaResourcesWithVersion(
		resourceSet.entryName,
		resourceSet.resources,
		withDocumentLoader(schema, purpose, options, version, resourceSet.resourceNodes),
		version,
	)
	if compileErr != nil {
		return nil, compileErr
	}

	return &CompiledValidationSchema{
		RenderedInline:  rendered.RenderedInline,
		ReferenceSchema: rendered.ReferenceSchema,
		RenderedJSON:    rendered.RenderedJSON,
		RenderedNode:    resourceSet.entryNode,
		ResourceNodes:   resourceSet.resourceNodes,
		CompiledSchema:  compiled,
	}, nil
}

// ToCacheEntry converts a compiled validation schema into the shared schema cache shape.
func (c *CompiledValidationSchema) ToCacheEntry(schema *base.Schema) *cache.SchemaCacheEntry {
	if c == nil {
		return nil
	}
	return &cache.SchemaCacheEntry{
		Schema:          schema,
		RenderedInline:  c.RenderedInline,
		ReferenceSchema: c.ReferenceSchema,
		RenderedJSON:    c.RenderedJSON,
		CompiledSchema:  c.CompiledSchema,
		RenderedNode:    c.RenderedNode,
		ResourceNodes:   c.ResourceNodes,
	}
}

// compileSingleValidationSchema compiles one rendered schema document without building a resource graph.
//
// This keeps the no-ref path close to the legacy behavior and avoids the extra
// resource rendering work needed only when reachable refs must stay addressable.
func compileSingleValidationSchema(
	schema *base.Schema,
	rendered *RenderedValidationSchema,
	purpose SchemaValidationPurpose,
	options *config.ValidationOptions,
	version float32,
) (*CompiledValidationSchema, error) {
	schemaName := "schema"
	if schema != nil && schema.GoLow() != nil {
		schemaName = fmt.Sprintf("%x", schema.GoLow().Hash())
	}
	resourceNodes := sourceNodesForRenderedSchema(schemaName, rendered.RenderedNode)
	compiled, compileErr := helpers.NewCompiledSchemaWithVersion(
		schemaName,
		rendered.RenderedJSON,
		withDocumentLoader(schema, purpose, options, version, resourceNodes),
		version,
	)
	if compileErr != nil {
		return nil, compileErr
	}
	return &CompiledValidationSchema{
		RenderedInline:  rendered.RenderedInline,
		ReferenceSchema: rendered.ReferenceSchema,
		RenderedJSON:    rendered.RenderedJSON,
		RenderedNode:    rendered.RenderedNode,
		ResourceNodes:   resourceNodes,
		CompiledSchema:  compiled,
	}, nil
}

// sourceNodesForRenderedSchema builds the source-node lookup for the single-resource compiler path.
//
// The same rendered node is indexed by both the empty resource name and the
// compiler resource name because jsonschema diagnostics can identify the entry
// schema either way depending on the reported location shape.
func sourceNodesForRenderedSchema(resourceName string, renderedNode *yaml.Node) map[string]*yaml.Node {
	if renderedNode == nil {
		return nil
	}

	resourceNodes := map[string]*yaml.Node{
		"": renderedNode,
	}
	if resourceName != "" {
		resourceNodes[resourceName] = renderedNode
	}
	return resourceNodes
}

// renderRootSchemaForValidation renders the entry schema in the best form available for validation.
//
// The normal renderer is preferred because it applies request/response pruning
// consistently. If inline rendering cannot resolve a circular graph, this falls
// back to rendering the schema node with refs intact so the resource compiler can
// preserve those refs.
func renderRootSchemaForValidation(schema *base.Schema, purpose SchemaValidationPurpose) (*RenderedValidationSchema, error) {
	if schema == nil {
		return nil, nil
	}
	if schema.GoLow() == nil || schema.GoLow().GetRootNode() == nil {
		return nil, fmt.Errorf("schema does not have low-level information and cannot be rendered")
	}

	rendered, err := renderSchemaForValidation(schema, purpose)
	if err == nil {
		return rendered, nil
	}

	renderedInline, err := renderSchemaWithRefs(schema)
	if err != nil {
		return nil, err
	}

	return renderSchemaBytesForValidation(renderedInline, purpose)
}

// singleSchemaCompilePreferred reports whether the rendered schema is already self-contained.
//
// Source schemas can contain refs that the inline renderer resolves cheaply. The
// document-resource compiler is needed only when refs survive rendering, usually
// because the schema graph is circular or otherwise must stay addressable.
func singleSchemaCompilePreferred(rendered *RenderedValidationSchema) bool {
	return rendered != nil && !renderedSchemaHasReachableRefs(rendered)
}

func renderedSchemaHasReachableRefs(rendered *RenderedValidationSchema) bool {
	if rendered == nil {
		return false
	}
	if rendered.RenderedNode != nil {
		return hasSchemaRefValue(rendered.RenderedNode)
	}
	if len(rendered.RenderedInline) == 0 {
		return false
	}

	var renderedNode yaml.Node
	if err := yaml.Unmarshal(rendered.RenderedInline, &renderedNode); err != nil {
		// Invalid YAML should fall back to the resource compiler, which returns the real compile error.
		return true
	}
	return hasSchemaRefValue(&renderedNode)
}

// schemaHasReachableRefs checks whether the entry schema tree contains refs that jsonschema must resolve.
func schemaHasReachableRefs(schema *base.Schema) bool {
	if schema == nil || schema.GoLow() == nil {
		return false
	}
	return hasSchemaRefValue(schema.GoLow().GetRootNode())
}

// renderYAMLNodeForValidation renders a YAML node to the YAML and JSON forms used by jsonschema.
//
// The node is always cloned before rendering: request and response validation
// prune directional "required" markers, and yaml.Marshal itself mutates the
// nodes it serializes (github.com/yaml/go-yaml v4 strips resolved tags in place, see
// github.com/yaml/go-yaml/issues/371), which would corrupt nodes shared with the live document
// model. Generic rendered nodes may be cached, so downstream diagnostic code
// must keep treating them as read-only.
func renderYAMLNodeForValidation(node *yaml.Node, purpose SchemaValidationPurpose) (*RenderedValidationSchema, error) {
	if node == nil {
		return nil, nil
	}

	renderedNode := cloneYAMLNode(node)
	if purpose != SchemaValidationPurposeGeneric {
		pruneDirectionalRequiredEverywhere(renderedNode, purpose)
	}

	renderedInline, err := yaml.Marshal(renderedNode)
	if err != nil {
		return nil, fmt.Errorf("schema render encode failed: %w", err)
	}

	renderedJSON, err := utils.ConvertYAMLtoJSON(renderedInline)
	if err != nil {
		return nil, fmt.Errorf("schema render JSON conversion failed: %w", err)
	}

	return &RenderedValidationSchema{
		RenderedInline:  renderedInline,
		ReferenceSchema: string(renderedInline),
		RenderedJSON:    renderedJSON,
		RenderedNode:    renderedNode,
	}, nil
}

// buildSchemaDocumentResources builds the resource graph needed for a schema with reachable refs.
//
// The root OpenAPI document is registered as a resource, then only documents
// reachable from schema-keyword refs are added. The entry name points at the
// specific schema node inside the root resource, not necessarily the document root.
func buildSchemaDocumentResources(
	schema *base.Schema,
	purpose SchemaValidationPurpose,
	resourceCache cache.SchemaResourceCache,
) (*schemaDocumentResourceSet, error) {
	if schema == nil || schema.GoLow() == nil {
		return nil, nil
	}

	schemaIndex := schema.GoLow().GetIndex()
	if schemaIndex == nil || schemaIndex.GetRootNode() == nil {
		return nil, nil
	}
	if !schemaHasReachableRefs(schema) {
		return nil, nil
	}

	schemaIndex, schemaPointer, ok := schemaRootLocation(schema.GoLow())
	if !ok {
		return nil, fmt.Errorf("schema node was not found in its root document")
	}

	state := &schemaResourceBuildState{
		resourceNames: make(map[*index.SpecIndex]string),
		seenRefs:      make(map[string]struct{}),
		seenNodes:     make(map[*yaml.Node]struct{}),
	}
	rootResourceName := resourceNameForIndex(schemaIndex, schema.GoLow().Hash())
	state.resourceNames[schemaIndex] = rootResourceName
	resourceSet := &schemaDocumentResourceSet{
		resources:     make(map[string][]byte),
		resourceNodes: make(map[string]*yaml.Node),
	}
	rootRendered, err := addSchemaDocumentResource(
		resourceSet.resources,
		resourceSet.resourceNodes,
		rootResourceName,
		schemaIndex.GetRootNode(),
		purpose,
		resourceCache,
	)
	if err != nil {
		return nil, err
	}

	if err := addReachableSchemaResources(
		resourceSet,
		state,
		schemaIndex,
		schema.GoLow().GetRootNode(),
		purpose,
		resourceCache,
	); err != nil {
		return nil, err
	}

	resourceSet.entryName = rootResourceName + "#" + schemaPointer
	if rootRendered != nil {
		resourceSet.entryNode = rootRendered.RenderedNode
	}
	return resourceSet, nil
}

// addReachableSchemaResources recursively adds resources referenced by schema-keyword refs.
//
// seenNodes prevents circular schema graphs from recursing forever, while
// seenRefs prevents repeatedly visiting the same resolved definition through
// different local paths.
func addReachableSchemaResources(
	resourceSet *schemaDocumentResourceSet,
	state *schemaResourceBuildState,
	currentIndex *index.SpecIndex,
	node *yaml.Node,
	purpose SchemaValidationPurpose,
	resourceCache cache.SchemaResourceCache,
) error {
	if resourceSet == nil || state == nil || currentIndex == nil || node == nil {
		return nil
	}
	if _, seen := state.seenNodes[node]; seen {
		return nil
	}
	state.seenNodes[node] = struct{}{}

	for _, refValue := range collectSchemaRefValues(node) {
		foundRef, foundIndex := currentIndex.SearchIndexForReference(refValue)
		if foundRef == nil {
			continue
		}
		foundIndex = schemaResourceIndex(foundRef, foundIndex)
		if foundIndex != nil && foundIndex.GetRootNode() != nil {
			resourceName := ensureSchemaResourceName(state, foundIndex, uint64(len(resourceSet.resources)+1))
			refKey := resourceName + "|" + foundRef.FullDefinition
			if _, seen := state.seenRefs[refKey]; seen {
				continue
			}
			state.seenRefs[refKey] = struct{}{}

			if _, exists := resourceSet.resources[resourceName]; !exists {
				if _, err := addSchemaDocumentResource(
					resourceSet.resources,
					resourceSet.resourceNodes,
					resourceName,
					foundIndex.GetRootNode(),
					purpose,
					resourceCache,
				); err != nil {
					return err
				}
			}

			if err := addReachableSchemaResources(resourceSet, state, foundIndex, foundRef.Node, purpose, resourceCache); err != nil {
				return err
			}
		}
	}
	return nil
}

func schemaResourceIndex(foundRef *index.Reference, foundIndex *index.SpecIndex) *index.SpecIndex {
	if foundIndex != nil {
		return foundIndex
	}
	if foundRef == nil {
		return nil
	}
	return foundRef.Index
}

// ensureSchemaResourceName returns the stable compiler resource name for a parsed document.
func ensureSchemaResourceName(state *schemaResourceBuildState, schemaIndex *index.SpecIndex, fallback uint64) string {
	if state == nil || schemaIndex == nil {
		return ""
	}
	if resourceName, exists := state.resourceNames[schemaIndex]; exists {
		return resourceName
	}
	resourceName := resourceNameForIndex(schemaIndex, fallback)
	state.resourceNames[schemaIndex] = resourceName
	return resourceName
}

// addSchemaDocumentResource renders and registers a document-level JSON Schema resource.
func addSchemaDocumentResource(
	resources map[string][]byte,
	resourceNodes map[string]*yaml.Node,
	resourceName string,
	rootNode *yaml.Node,
	purpose SchemaValidationPurpose,
	resourceCache cache.SchemaResourceCache,
) (*RenderedValidationSchema, error) {
	if resourceName == "" || rootNode == nil {
		return nil, nil
	}
	cacheKey := schemaResourceCacheKey(rootNode, purpose)
	if resourceCache != nil && cacheKey != "" {
		if cached, ok := resourceCache.Load(cacheKey); ok && cached != nil {
			rendered := renderedSchemaFromResourceCache(cached)
			registerSchemaDocumentResource(resources, resourceNodes, resourceName, rendered)
			return rendered, nil
		}
	}

	rendered, err := renderYAMLNodeForValidation(rootNode, purpose)
	if err != nil {
		return nil, fmt.Errorf("schema resource %q render failed: %w", resourceName, err)
	}
	if resourceCache != nil && cacheKey != "" {
		resourceCache.Store(cacheKey, resourceCacheEntryFromRenderedSchema(rendered, rootNode))
	}
	registerSchemaDocumentResource(resources, resourceNodes, resourceName, rendered)
	return rendered, nil
}

func registerSchemaDocumentResource(
	resources map[string][]byte,
	resourceNodes map[string]*yaml.Node,
	resourceName string,
	rendered *RenderedValidationSchema,
) {
	if rendered == nil {
		return
	}
	if resources != nil {
		resources[resourceName] = rendered.RenderedJSON
	}
	if resourceNodes != nil {
		resourceNodes[resourceName] = rendered.RenderedNode
	}
}

func schemaResourceCacheKey(rootNode *yaml.Node, purpose SchemaValidationPurpose) string {
	if rootNode == nil {
		return ""
	}
	// Cache entries retain rootNode, so this parsed-document identity key cannot
	// be reused by another document while the entry remains cached.
	return fmt.Sprintf("%p:%d", rootNode, purpose)
}

func resourceCacheEntryFromRenderedSchema(rendered *RenderedValidationSchema, sourceRootNode *yaml.Node) *cache.SchemaResourceCacheEntry {
	if rendered == nil {
		return nil
	}
	return &cache.SchemaResourceCacheEntry{
		RenderedInline:  rendered.RenderedInline,
		ReferenceSchema: rendered.ReferenceSchema,
		RenderedJSON:    rendered.RenderedJSON,
		RenderedNode:    rendered.RenderedNode,
		SourceRootNode:  sourceRootNode,
	}
}

func renderedSchemaFromResourceCache(cached *cache.SchemaResourceCacheEntry) *RenderedValidationSchema {
	if cached == nil {
		return nil
	}
	return &RenderedValidationSchema{
		RenderedInline:  cached.RenderedInline,
		ReferenceSchema: cached.ReferenceSchema,
		RenderedJSON:    cached.RenderedJSON,
		RenderedNode:    cached.RenderedNode,
	}
}

// resourceNameForIndex returns the canonical resource URI for an indexed document.
//
// File-backed specs use a canonical file URI so jsonschema absolute keyword
// locations line up with source-node lookup. Memory-only specs get deterministic
// synthetic HTTPS names scoped to this validator package.
func resourceNameForIndex(schemaIndex *index.SpecIndex, fallback uint64) string {
	if schemaIndex != nil && schemaIndex.GetSpecAbsolutePath() != "" {
		return canonicalResourceName(schemaIndex.GetSpecAbsolutePath())
	}
	return syntheticSchemaResourceBase + strconv.FormatUint(fallback, 16) + ".json"
}

// canonicalResourceName normalizes resource names into the URI form used by jsonschema diagnostics.
func canonicalResourceName(resourceName string) string {
	if resourceName == "" {
		return ""
	}
	parsed, err := url.Parse(resourceName)
	if err == nil && parsed.Scheme != "" {
		return parsed.String()
	}
	absPath := resourceName
	if !filepath.IsAbs(absPath) {
		if resolved, err := filepath.Abs(absPath); err == nil {
			absPath = resolved
		}
	}
	return (&url.URL{Scheme: "file", Path: filepath.ToSlash(absPath)}).String()
}

// collectSchemaRefValues returns refs from schema-keyword positions in a YAML tree.
func collectSchemaRefValues(node *yaml.Node) []string {
	var refs []string
	collectSchemaRefValuesInto(node, "", &refs)
	return refs
}

func hasSchemaRefValue(node *yaml.Node) bool {
	return hasSchemaRefValueIn(node, "")
}

func hasSchemaRefValueIn(node *yaml.Node, parentKey string) bool {
	if node == nil {
		return false
	}

	switch node.Kind {
	case yaml.DocumentNode:
		for _, child := range node.Content {
			if hasSchemaRefValueIn(child, parentKey) {
				return true
			}
		}
	case yaml.MappingNode:
		for i := 0; i+1 < len(node.Content); i += 2 {
			keyNode := node.Content[i]
			valueNode := node.Content[i+1]
			key := ""
			if keyNode != nil {
				key = keyNode.Value
			}
			if isSchemaRefPair(key, parentKey, valueNode) {
				return true
			}
			if hasSchemaRefValueIn(valueNode, key) {
				return true
			}
		}
	case yaml.SequenceNode:
		for _, child := range node.Content {
			if hasSchemaRefValueIn(child, parentKey) {
				return true
			}
		}
	}

	return false
}

// collectSchemaRefValuesInto walks a YAML tree and records only real schema $ref keywords.
//
// OpenAPI schema maps can legally contain schema names or property names called
// "$ref"; those names are not references and must not pull unrelated resources
// into the compiler graph.
func collectSchemaRefValuesInto(node *yaml.Node, parentKey string, refs *[]string) {
	if node == nil {
		return
	}

	switch node.Kind {
	case yaml.DocumentNode:
		for _, child := range node.Content {
			collectSchemaRefValuesInto(child, parentKey, refs)
		}
	case yaml.MappingNode:
		for i := 0; i+1 < len(node.Content); i += 2 {
			keyNode := node.Content[i]
			valueNode := node.Content[i+1]
			key := ""
			if keyNode != nil {
				key = keyNode.Value
			}
			if isSchemaRefPair(key, parentKey, valueNode) {
				*refs = append(*refs, valueNode.Value)
				continue
			}
			collectSchemaRefValuesInto(valueNode, key, refs)
		}
	case yaml.SequenceNode:
		for _, child := range node.Content {
			collectSchemaRefValuesInto(child, parentKey, refs)
		}
	}
}

// isSchemaNameMap reports whether a mapping value is keyed by user-defined schema names.
func isSchemaNameMap(parentKey string) bool {
	switch parentKey {
	case "properties", "patternProperties", "$defs", "definitions", "dependentSchemas":
		return true
	default:
		return false
	}
}

func isSchemaRefPair(key, parentKey string, valueNode *yaml.Node) bool {
	return key == "$ref" && !isSchemaNameMap(parentKey) &&
		valueNode != nil && valueNode.Kind == yaml.ScalarNode
}

// cloneYAMLNode deep-copies a YAML node tree before validation-specific pruning mutates it.
func cloneYAMLNode(node *yaml.Node) *yaml.Node {
	if node == nil {
		return nil
	}

	cloned := *node
	if len(node.Content) > 0 {
		cloned.Content = make([]*yaml.Node, len(node.Content))
		for i, child := range node.Content {
			cloned.Content[i] = cloneYAMLNode(child)
		}
	}
	return &cloned
}

// pruneDirectionalRequiredEverywhere removes request-only or response-only required markers recursively.
func pruneDirectionalRequiredEverywhere(node *yaml.Node, purpose SchemaValidationPurpose) {
	if node == nil {
		return
	}
	if node.Kind == yaml.MappingNode {
		pruneRequiredAtSchema(node, purpose)
	}
	for _, child := range node.Content {
		pruneDirectionalRequiredEverywhere(child, purpose)
	}
}

// schemaRootLocation returns the index whose document holds the schema's root node, and the node's JSON pointer
// in that document. A schema built from a $ref reports the index of the file its content came from (libopenapi
// v0.39 and later), while its root node stays the authored $ref node, in the file of its parent proxy.
func schemaRootLocation(lowSchema *lowbase.Schema) (*index.SpecIndex, string, bool) {
	rootNode := lowSchema.GetRootNode()
	candidates := []*index.SpecIndex{lowSchema.GetIndex()}
	if lowSchema.ParentProxy != nil {
		candidates = append(candidates, lowSchema.ParentProxy.GetIndex())
	}
	for _, idx := range candidates {
		if idx == nil {
			continue
		}
		if pointer, ok := jsonPointerForNode(idx.GetRootNode(), rootNode); ok {
			return idx, pointer, true
		}
	}
	return nil, "", false
}

// jsonPointerForNode returns the RFC 6901 pointer to targetNode relative to rootNode.
func jsonPointerForNode(rootNode, targetNode *yaml.Node) (string, bool) {
	if rootNode == nil || targetNode == nil {
		return "", false
	}
	if rootNode == targetNode {
		return "", true
	}
	if rootNode.Kind == yaml.DocumentNode && len(rootNode.Content) > 0 {
		return jsonPointerForNode(rootNode.Content[0], targetNode)
	}
	if targetNode.Kind == yaml.DocumentNode && len(targetNode.Content) > 0 {
		return jsonPointerForNode(rootNode, targetNode.Content[0])
	}

	var tokens []string
	ok := appendJSONPointerTokensForNode(rootNode, targetNode, &tokens)
	if !ok {
		return "", false
	}
	return "/" + strings.Join(tokens, "/"), true
}

// jsonPointerTokensForNode returns the unjoined pointer tokens for targetNode relative to currentNode.
func jsonPointerTokensForNode(currentNode, targetNode *yaml.Node) ([]string, bool) {
	var tokens []string
	ok := appendJSONPointerTokensForNode(currentNode, targetNode, &tokens)
	return tokens, ok
}

// appendJSONPointerTokensForNode depth-first searches a YAML tree while maintaining the current pointer path.
//
// The path is pushed and popped in place so deep schemas avoid the O(depth^2)
// allocations that come from prepending tokens during recursive unwind.
func appendJSONPointerTokensForNode(currentNode, targetNode *yaml.Node, tokens *[]string) bool {
	if currentNode == nil {
		return false
	}
	if currentNode == targetNode {
		return true
	}

	switch currentNode.Kind {
	case yaml.DocumentNode:
		if len(currentNode.Content) == 0 {
			return false
		}
		return appendJSONPointerTokensForNode(currentNode.Content[0], targetNode, tokens)
	case yaml.MappingNode:
		for i := 0; i+1 < len(currentNode.Content); i += 2 {
			keyNode := currentNode.Content[i]
			valueNode := currentNode.Content[i+1]
			token := ""
			if keyNode != nil {
				token = escapeJSONPointerToken(keyNode.Value)
			}
			*tokens = append(*tokens, token)
			if appendJSONPointerTokensForNode(valueNode, targetNode, tokens) {
				return true
			}
			*tokens = (*tokens)[:len(*tokens)-1]
		}
	case yaml.SequenceNode:
		for i, valueNode := range currentNode.Content {
			*tokens = append(*tokens, strconv.Itoa(i))
			if appendJSONPointerTokensForNode(valueNode, targetNode, tokens) {
				return true
			}
			*tokens = (*tokens)[:len(*tokens)-1]
		}
	}

	return false
}

// escapeJSONPointerToken escapes a single token according to RFC 6901.
func escapeJSONPointerToken(token string) string {
	token = strings.ReplaceAll(token, "~", "~0")
	return strings.ReplaceAll(token, "/", "~1")
}
