// Copyright 2023-2026 Princess Beef Heavy Industries, LLC / Dave Shanley
// SPDX-License-Identifier: MIT

package strict

import (
	"context"

	"github.com/pb33f/go-yaml"
	"github.com/pb33f/libopenapi/datamodel/high/base"
	"github.com/pb33f/libopenapi/datamodel/low"
	lowbase "github.com/pb33f/libopenapi/datamodel/low/base"
	"github.com/pb33f/libopenapi/index"
	"github.com/pb33f/libopenapi/orderedmap"
	"github.com/pb33f/libopenapi/utils"
)

const (
	// maxRefChainDepth bounds chained $ref resolution to guard against pathological cycles.
	maxRefChainDepth = 64

	// maxSchemaMergeDepth bounds recursive merging of colliding property schemas.
	maxSchemaMergeDepth = 16
)

// isTransformedSiblingRefView reports whether schema is the sibling-only view
// returned by SchemaProxy.Schema() for an OpenAPI 3.1+ $ref with sibling keywords.
func isTransformedSiblingRefView(schema *base.Schema) bool {
	if schema == nil || schema.ParentProxy == nil || !schema.ParentProxy.IsTransformedRefWithSiblings() {
		return false
	}
	lowProxy := schema.ParentProxy.GoLow()
	if lowProxy == nil {
		return false
	}
	lowSchema := schema.GoLow()
	if lowSchema == nil {
		return false
	}
	if siblingNode := lowProxy.GetTransformedRefSiblingSchema(); siblingNode != nil && lowSchema.RootNode == siblingNode {
		return true
	}
	allOfNode := lowProxy.GetTransformedRefAllOfSchema()
	return allOfNode != nil && lowSchema.RootNode != allOfNode
}

// schemaHash computes a stable hash for schema that distinguishes different $ref
// targets even when their sibling annotations are identical.
func schemaHash(schema *base.Schema) uint64 {
	if schema == nil {
		return 0
	}
	if isTransformedSiblingRefView(schema) {
		if lowProxy := schema.ParentProxy.GoLow(); lowProxy != nil {
			return lowProxy.Hash()
		}
	}
	if lowSchema := schema.GoLow(); lowSchema != nil {
		return lowSchema.Hash()
	}
	return 0
}

// hasRefWithSiblingsNode reports whether a YAML mapping node contains both a
// non-empty $ref key and at least one sibling key, without allocating.
func hasRefWithSiblingsNode(node *yaml.Node) bool {
	if node == nil {
		return false
	}
	n := utils.NodeAlias(node)
	if n == nil || n.Kind != yaml.MappingNode || len(n.Content) < 4 {
		return false
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i] != nil && n.Content[i].Value == "$ref" &&
			n.Content[i+1] != nil && n.Content[i+1].Value != "" {
			return true
		}
	}
	return false
}

// extractRefProxyFromTransformed returns the referenced target SchemaProxy from
// a low-level proxy transformed from an authored $ref with sibling keywords.
func extractRefProxyFromTransformed(lowProxy *lowbase.SchemaProxy) (*lowbase.SchemaProxy, *yaml.Node) {
	if lowProxy == nil || !lowProxy.IsTransformedRefWithSiblings() {
		return nil, nil
	}
	lowAllOf := lowProxy.Schema()
	if lowAllOf == nil || lowAllOf.AllOf.IsEmpty() || len(lowAllOf.AllOf.Value) == 0 {
		return nil, nil
	}
	// SiblingRefTransformer always places the $ref proxy last in allOf
	// (index 1 when non-beside-allOf siblings exist, index 0 otherwise).
	refEntry := lowAllOf.AllOf.Value[len(lowAllOf.AllOf.Value)-1]
	if refEntry.Value == nil {
		return nil, nil
	}
	return refEntry.Value, refEntry.ValueNode
}

// resolveSchema returns the effective schema for strict validation.
//
// For OpenAPI 3.1+ schemas authored as a $ref with sibling keywords (annotations
// such as title, description, readOnly, writeOnly, or structural keywords such as
// properties, patternProperties, allOf, additionalProperties), libopenapi's
// SchemaProxy.Schema() returns a sibling-only view whose referenced target sits
// behind the proxy's transformed low-level allOf representation. resolveSchema
// resolves the referenced target (including chained $refs with siblings) and
// overlays all sibling layers onto it without mutating the underlying model.
//
// For ordinary schemas without sibling-ref views, this is a zero-allocation no-op.
func (v *Validator) resolveSchema(schema *base.Schema) *base.Schema {
	return v.resolveSchemaWithDepth(schema, 0)
}

func (v *Validator) resolveSchemaWithDepth(schema *base.Schema, mergeDepth int) *base.Schema {
	if schema == nil {
		return nil
	}

	if isTransformedSiblingRefView(schema) {
		lowProxy := schema.ParentProxy.GoLow()
		seenNodes := make(map[*yaml.Node]bool, 4)
		if lowProxy.TransformedRef != nil {
			seenNodes[utils.NodeAlias(lowProxy.TransformedRef)] = true
		}

		refStr := lowProxy.GetTransformedRefReference()
		overlays, target, resolvedViaChain := v.walkRefChainFromRef(
			[]*base.Schema{schema},
			refStr,
			lowProxy.GetContext(),
			lowProxy.GetIndex(),
			seenNodes,
		)
		if !resolvedViaChain {
			target = v.extractTransformedTargetSchema(lowProxy)
		}
		return v.mergeSchemaLayers(overlays, target, mergeDepth)
	}

	// Also handle a bare $ref whose target (or intermediate alias) is itself a $ref with siblings
	// (e.g. prop -> $ref Middle -> ($ref Target + sibling keywords)).
	if schema.ParentProxy != nil {
		lowProxy := schema.ParentProxy.GoLow()
		if lowProxy != nil && lowProxy.IsReference() {
			refStr := lowProxy.GetReference()
			if refStr != "" {
				node, nextIdx, nextCtx := lookupSingleHopRef(lowProxy.GetContext(), lowProxy.GetIndex(), refStr)
				if node != nil {
					if isRef, _, _ := utils.IsNodeRefValue(node); isRef {
						seenNodes := make(map[*yaml.Node]bool, 4)
						overlays, target, _ := v.walkRefChainFromNode(nil, node, nextCtx, nextIdx, seenNodes)
						if len(overlays) > 0 {
							return v.mergeSchemaLayers(overlays, target, mergeDepth)
						}
					}
				}
			}
		}
	}

	return schema
}

// extractTransformedTargetSchema resolves the direct target schema from a
// transformed sibling-ref low proxy, leveraging libopenapi's high-level cache.
func (v *Validator) extractTransformedTargetSchema(lowProxy *lowbase.SchemaProxy) *base.Schema {
	targetLowProxy, targetValueNode := extractRefProxyFromTransformed(lowProxy)
	if targetLowProxy == nil {
		return nil
	}
	targetHighProxy := base.NewSchemaProxy(&low.NodeReference[*lowbase.SchemaProxy]{
		Value:     targetLowProxy,
		ValueNode: targetValueNode,
	})
	return targetHighProxy.Schema()
}

// lookupSingleHopRef resolves a single $ref string to its immediate YAML node
// without following chained $refs past intermediate sibling keywords.
func lookupSingleHopRef(ctx context.Context, idx *index.SpecIndex, refStr string) (*yaml.Node, *index.SpecIndex, context.Context) {
	if idx == nil || refStr == "" {
		return nil, nil, ctx
	}
	resolvedRef := refStr
	if scope := index.GetSchemaIdScope(ctx); scope != nil && scope.BaseUri != "" {
		if resolved, err := index.ResolveRefAgainstSchemaId(refStr, scope); err == nil && resolved != "" {
			resolvedRef = resolved
		}
	}
	found := idx.FindComponent(ctx, resolvedRef)
	if found == nil && resolvedRef != refStr {
		found = idx.FindComponent(ctx, refStr)
	}
	if found == nil || found.Node == nil {
		return nil, nil, ctx
	}
	foundIdx := idx
	if found.Index != nil {
		foundIdx = found.Index
	}
	return utils.NodeAlias(found.Node), foundIdx, ctx
}

// walkRefChainFromRef follows single-hop $ref lookups starting from refStr.
// Returns (overlays, target, resolvedViaChain). When resolvedViaChain is false
// (e.g. a single-hop ref directly to a concrete target, or a ref that cannot be
// looked up via FindComponent), the caller should resolve the target via
// extractTransformedTargetSchema to reuse libopenapi's cached resolution.
func (v *Validator) walkRefChainFromRef(
	overlays []*base.Schema,
	refStr string,
	ctx context.Context,
	idx *index.SpecIndex,
	seenNodes map[*yaml.Node]bool,
) ([]*base.Schema, *base.Schema, bool) {
	node, nextIdx, nextCtx := lookupSingleHopRef(ctx, idx, refStr)
	if node == nil {
		return overlays, nil, false
	}
	if seenNodes[node] {
		return overlays, nil, true
	}
	if isRef, _, _ := utils.IsNodeRefValue(node); !isRef {
		// Single hop directly to a concrete target schema: let caller reuse cached proxy.
		return overlays, nil, false
	}
	return v.walkRefChainFromNode(overlays, node, nextCtx, nextIdx, seenNodes)
}

// walkRefChainFromNode walks a chain starting at a YAML node known to contain $ref,
// collecting any sibling-ref overlays encountered along the chain until a concrete
// target schema or cycle is reached.
func (v *Validator) walkRefChainFromNode(
	overlays []*base.Schema,
	node *yaml.Node,
	ctx context.Context,
	idx *index.SpecIndex,
	seenNodes map[*yaml.Node]bool,
) ([]*base.Schema, *base.Schema, bool) {
	for step := 0; step < maxRefChainDepth; step++ {
		if node == nil {
			return overlays, nil, true
		}
		if seenNodes[node] {
			return overlays, nil, true
		}
		seenNodes[node] = true

		if hasRefWithSiblingsNode(node) {
			nextLowProxy := new(lowbase.SchemaProxy)
			if err := nextLowProxy.Build(ctx, nil, node, idx); err == nil && nextLowProxy.IsTransformedRefWithSiblings() {
				nextHighProxy := base.NewSchemaProxy(&low.NodeReference[*lowbase.SchemaProxy]{
					Value:     nextLowProxy,
					ValueNode: nextLowProxy.GetValueNode(),
				})
				if nextHighProxy.IsTransformedRefWithSiblings() {
					if nextSibling := nextHighProxy.Schema(); nextSibling != nil {
						overlays = append(overlays, nextSibling)
					}
					nextRef := nextLowProxy.GetTransformedRefReference()
					nextNode, nextIdx, nextCtx := lookupSingleHopRef(ctx, idx, nextRef)
					if nextNode == nil {
						return overlays, v.extractTransformedTargetSchema(nextLowProxy), true
					}
					node, idx, ctx = nextNode, nextIdx, nextCtx
					continue
				}
				return overlays, nextHighProxy.Schema(), true
			}
		}

		if isRef, _, nextRef := utils.IsNodeRefValue(node); isRef && nextRef != "" {
			nextNode, nextIdx, nextCtx := lookupSingleHopRef(ctx, idx, nextRef)
			if nextNode == nil {
				return overlays, nil, true
			}
			node, idx, ctx = nextNode, nextIdx, nextCtx
			continue
		}

		// Concrete target schema reached after traversing chained refs.
		finalLowProxy := new(lowbase.SchemaProxy)
		if err := finalLowProxy.Build(ctx, nil, node, idx); err == nil {
			finalHighProxy := base.NewSchemaProxy(&low.NodeReference[*lowbase.SchemaProxy]{
				Value:     finalLowProxy,
				ValueNode: finalLowProxy.GetValueNode(),
			})
			return overlays, finalHighProxy.Schema(), true
		}
		return overlays, nil, true
	}

	return overlays, nil, true
}

// mergeSchemaLayers combines sibling overlays (ordered outermost to innermost)
// onto target, returning a shallow-copied effective *base.Schema without mutating
// any input schema.
func (v *Validator) mergeSchemaLayers(overlays []*base.Schema, target *base.Schema, mergeDepth int) *base.Schema {
	if target == nil {
		if len(overlays) == 0 {
			return nil
		}
		target = overlays[len(overlays)-1]
		overlays = overlays[:len(overlays)-1]
	}
	if target == nil {
		return nil
	}

	merged := *target
	// Clear ParentProxy so the merged schema is never re-treated as an unresolved sibling view.
	merged.ParentProxy = nil

	for i := len(overlays) - 1; i >= 0; i-- {
		if overlays[i] == nil {
			continue
		}
		v.applySchemaOverlay(&merged, overlays[i], mergeDepth)
	}

	return &merged
}

// applySchemaOverlay applies a sibling overlay schema on top of merged.
func (v *Validator) applySchemaOverlay(merged *base.Schema, overlay *base.Schema, mergeDepth int) {
	// Sibling readOnly/writeOnly takes precedence when explicitly set;
	// otherwise inherit the referenced target's setting.
	if overlay.ReadOnly != nil {
		merged.ReadOnly = overlay.ReadOnly
	}
	if overlay.WriteOnly != nil {
		merged.WriteOnly = overlay.WriteOnly
	}

	// Merge explicit properties, patternProperties, and dependentSchemas.
	merged.Properties = v.mergePropertyMap(merged.Properties, overlay.Properties, mergeDepth)
	merged.PatternProperties = v.mergePropertyMap(merged.PatternProperties, overlay.PatternProperties, mergeDepth)
	merged.DependentSchemas = v.mergePropertyMap(merged.DependentSchemas, overlay.DependentSchemas, mergeDepth)

	// Merge if/then/else.
	if overlay.If != nil {
		if merged.If == nil {
			merged.If = overlay.If
			merged.Then = overlay.Then
			merged.Else = overlay.Else
		} else {
			merged.AllOf = append(append([]*base.SchemaProxy(nil), merged.AllOf...), base.CreateSchemaProxy(&base.Schema{
				If:   overlay.If,
				Then: overlay.Then,
				Else: overlay.Else,
			}))
		}
	}

	// Merge additionalProperties: false takes precedence so strict mode does not
	// duplicate base JSON Schema validation errors; otherwise prefer a schema value.
	if overlay.AdditionalProperties != nil {
		mergedIsFalse := merged.AdditionalProperties != nil && merged.AdditionalProperties.IsB() && !merged.AdditionalProperties.B
		overlayIsFalse := overlay.AdditionalProperties.IsB() && !overlay.AdditionalProperties.B
		if overlayIsFalse || !mergedIsFalse {
			if overlayIsFalse || overlay.AdditionalProperties.IsA() || merged.AdditionalProperties == nil || !merged.AdditionalProperties.IsA() {
				merged.AdditionalProperties = overlay.AdditionalProperties
			}
		}
	}

	// Merge unevaluatedProperties.
	if overlay.UnevaluatedProperties != nil {
		mergedIsFalse := merged.UnevaluatedProperties != nil && merged.UnevaluatedProperties.IsB() && !merged.UnevaluatedProperties.B
		if !mergedIsFalse {
			merged.UnevaluatedProperties = overlay.UnevaluatedProperties
		}
	}

	// Merge composition keywords (allOf / oneOf / anyOf / discriminator).
	if len(overlay.AllOf) > 0 {
		if len(merged.AllOf) == 0 {
			merged.AllOf = overlay.AllOf
		} else {
			combined := make([]*base.SchemaProxy, 0, len(merged.AllOf)+len(overlay.AllOf))
			combined = append(combined, merged.AllOf...)
			combined = append(combined, overlay.AllOf...)
			merged.AllOf = combined
		}
	}
	overlayOneOfMoved := false
	if len(overlay.OneOf) > 0 {
		if len(merged.OneOf) == 0 {
			merged.OneOf = overlay.OneOf
		} else {
			overlayOneOfMoved = true
			merged.AllOf = append(append([]*base.SchemaProxy(nil), merged.AllOf...), base.CreateSchemaProxy(&base.Schema{
				OneOf:         overlay.OneOf,
				Discriminator: overlay.Discriminator,
			}))
		}
	}
	overlayAnyOfMoved := false
	if len(overlay.AnyOf) > 0 {
		if len(merged.AnyOf) == 0 {
			merged.AnyOf = overlay.AnyOf
		} else {
			overlayAnyOfMoved = true
			merged.AllOf = append(append([]*base.SchemaProxy(nil), merged.AllOf...), base.CreateSchemaProxy(&base.Schema{
				AnyOf:         overlay.AnyOf,
				Discriminator: overlay.Discriminator,
			}))
		}
	}
	if overlay.Discriminator != nil && !overlayOneOfMoved && !overlayAnyOfMoved {
		merged.Discriminator = overlay.Discriminator
	}

	// Merge array item keywords (items / prefixItems / unevaluatedItems).
	if overlay.Items != nil {
		mergedIsFalse := merged.Items != nil && merged.Items.IsB() && !merged.Items.B
		overlayIsFalse := overlay.Items.IsB() && !overlay.Items.B
		if overlayIsFalse {
			merged.Items = overlay.Items
		} else if !mergedIsFalse {
			if overlay.Items.IsA() && overlay.Items.A != nil {
				if merged.Items != nil && merged.Items.IsA() && merged.Items.A != nil {
					merged.Items = &base.DynamicValue[*base.SchemaProxy, bool]{
						A: v.combinePropertyProxies(overlay.Items.A, merged.Items.A, mergeDepth+1),
					}
				} else {
					merged.Items = overlay.Items
				}
			} else if merged.Items == nil {
				merged.Items = overlay.Items
			}
		}
	}
	if len(overlay.PrefixItems) > 0 {
		if len(merged.PrefixItems) == 0 {
			merged.PrefixItems = overlay.PrefixItems
		} else {
			maxLen := len(merged.PrefixItems)
			if len(overlay.PrefixItems) > maxLen {
				maxLen = len(overlay.PrefixItems)
			}
			combined := make([]*base.SchemaProxy, maxLen)
			for idx := 0; idx < maxLen; idx++ {
				var baseItem, overlayItem *base.SchemaProxy
				if idx < len(merged.PrefixItems) {
					baseItem = merged.PrefixItems[idx]
				}
				if idx < len(overlay.PrefixItems) {
					overlayItem = overlay.PrefixItems[idx]
				}
				switch {
				case baseItem != nil && overlayItem != nil:
					combined[idx] = v.combinePropertyProxies(overlayItem, baseItem, mergeDepth+1)
				case overlayItem != nil:
					combined[idx] = overlayItem
				default:
					combined[idx] = baseItem
				}
			}
			merged.PrefixItems = combined
		}
	}
	if overlay.UnevaluatedItems != nil {
		if merged.UnevaluatedItems == nil {
			merged.UnevaluatedItems = overlay.UnevaluatedItems
		} else {
			merged.UnevaluatedItems = v.combinePropertyProxies(overlay.UnevaluatedItems, merged.UnevaluatedItems, mergeDepth+1)
		}
	}
}

// mergePropertyMap merges two SchemaProxy ordered maps without mutating either input.
func (v *Validator) mergePropertyMap(
	baseMap, overlayMap *orderedmap.Map[string, *base.SchemaProxy],
	mergeDepth int,
) *orderedmap.Map[string, *base.SchemaProxy] {
	if overlayMap == nil || overlayMap.Len() == 0 {
		return baseMap
	}
	if baseMap == nil || baseMap.Len() == 0 {
		return overlayMap
	}

	combined := orderedmap.New[string, *base.SchemaProxy]()
	for pair := baseMap.First(); pair != nil; pair = pair.Next() {
		combined.Set(pair.Key(), pair.Value())
	}
	for pair := overlayMap.First(); pair != nil; pair = pair.Next() {
		if existing, ok := combined.Get(pair.Key()); ok && existing != nil && pair.Value() != nil {
			combined.Set(pair.Key(), v.combinePropertyProxies(pair.Value(), existing, mergeDepth+1))
		} else {
			combined.Set(pair.Key(), pair.Value())
		}
	}
	return combined
}

// combinePropertyProxies merges an overlay SchemaProxy onto a base SchemaProxy when
// both declare the same property, pattern, or array item schema.
func (v *Validator) combinePropertyProxies(overlayProxy, baseProxy *base.SchemaProxy, mergeDepth int) *base.SchemaProxy {
	if mergeDepth >= maxSchemaMergeDepth {
		return baseProxy
	}
	baseSchema := v.resolveSchemaWithDepth(baseProxy.Schema(), mergeDepth)
	overlaySchema := v.resolveSchemaWithDepth(overlayProxy.Schema(), mergeDepth)
	if baseSchema == nil {
		return overlayProxy
	}
	if overlaySchema == nil {
		return baseProxy
	}
	merged := v.mergeSchemaLayers([]*base.Schema{overlaySchema}, baseSchema, mergeDepth)
	if merged == nil {
		return baseProxy
	}
	return base.CreateSchemaProxy(merged)
}
