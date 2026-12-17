// Copyright 2023-2026 Princess Beef Heavy Industries, LLC / Dave Shanley
// SPDX-License-Identifier: MIT

package strict

import (
	"sync"
	"testing"

	"github.com/pb33f/libopenapi"
	"github.com/pb33f/libopenapi/datamodel/high/base"
	"github.com/pb33f/testify/assert"
	"github.com/pb33f/testify/require"

	"github.com/pb33f/libopenapi-validator/config"
)

func TestStrictValidator_RefWithSiblingAnnotation_Issue369Reproducer(t *testing.T) {
	yml := `openapi: 3.1.0
info:
  title: $ref Sibling Strict Mode Reproducer
  version: 1.0.0
paths:
  /search:
    post:
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/RequestObject'
      responses:
        '200':
          description: OK
components:
  schemas:
    RequestObject:
      type: object
      required:
        - data
      properties:
        data:
          $ref: '#/components/schemas/TargetSchema'
          title: Direct sibling on $ref
    TargetSchema:
      type: object
      required:
        - id
      properties:
        id:
          type: string
        context:
          type: string
`
	model := buildSchemaFromYAML(t, yml)
	schema := model.Model.Paths.PathItems.GetOrZero("/search").Post.RequestBody.Content.GetOrZero("application/json").Schema.Schema()
	require.NotNil(t, schema)

	opts := config.NewValidationOptions(config.WithStrictMode())

	t.Run("valid payload passes", func(t *testing.T) {
		v := NewValidator(opts, 3.1)
		result := v.Validate(Input{
			Schema:    schema,
			Data:      map[string]any{"data": map[string]any{"id": "abc-123", "context": "search-scope"}},
			Direction: DirectionRequest,
			Options:   opts,
			BasePath:  "$.body",
			Version:   3.1,
		})
		assert.True(t, result.Valid)
		assert.Empty(t, result.UndeclaredValues)
	})

	t.Run("undeclared property inside ref target is still rejected", func(t *testing.T) {
		v := NewValidator(opts, 3.1)
		result := v.Validate(Input{
			Schema: schema,
			Data: map[string]any{
				"data": map[string]any{
					"id":      "abc-123",
					"context": "search-scope",
					"extra":   "not-declared",
				},
			},
			Direction: DirectionRequest,
			Options:   opts,
			BasePath:  "$.body",
			Version:   3.1,
		})
		assert.False(t, result.Valid)
		require.Len(t, result.UndeclaredValues, 1)
		assert.Equal(t, "$.body.data.extra", result.UndeclaredValues[0].Path)
		assert.Equal(t, "extra", result.UndeclaredValues[0].Name)
		assert.ElementsMatch(t, []string{"id", "context"}, result.UndeclaredValues[0].DeclaredProperties)
		assert.Greater(t, result.UndeclaredValues[0].SpecLine, 0)
	})
}

func TestStrictValidator_RefWithVariousSiblingAnnotations(t *testing.T) {
	yml := `openapi: 3.1.0
info:
  title: Sibling Annotations
  version: 1.0.0
paths: {}
components:
  schemas:
    Target:
      type: object
      properties:
        id:
          type: string
    Holder:
      type: object
      properties:
        withTitle:
          $ref: '#/components/schemas/Target'
          title: Title sibling
        withDescription:
          $ref: '#/components/schemas/Target'
          description: Description sibling
        withDeprecated:
          $ref: '#/components/schemas/Target'
          deprecated: true
        withDefault:
          $ref: '#/components/schemas/Target'
          default:
            id: default-id
        withExample:
          $ref: '#/components/schemas/Target'
          example:
            id: example-id
        withExtension:
          $ref: '#/components/schemas/Target'
          x-custom: value
        withExternalDocs:
          $ref: '#/components/schemas/Target'
          externalDocs:
            url: https://example.com/docs
`
	model := buildSchemaFromYAML(t, yml)
	schema := getSchema(t, model, "Holder")
	opts := config.NewValidationOptions(config.WithStrictMode())

	validData := map[string]any{
		"withTitle":        map[string]any{"id": "1"},
		"withDescription":  map[string]any{"id": "2"},
		"withDeprecated":   map[string]any{"id": "3"},
		"withDefault":      map[string]any{"id": "4"},
		"withExample":      map[string]any{"id": "5"},
		"withExtension":    map[string]any{"id": "6"},
		"withExternalDocs": map[string]any{"id": "7"},
	}

	v := NewValidator(opts, 3.1)
	res := v.Validate(Input{
		Schema:    schema,
		Data:      validData,
		Direction: DirectionRequest,
		Options:   opts,
		BasePath:  "$.body",
		Version:   3.1,
	})
	assert.True(t, res.Valid)
	assert.Empty(t, res.UndeclaredValues)

	invalidData := map[string]any{
		"withDescription": map[string]any{"id": "2", "bogus": true},
	}
	v2 := NewValidator(opts, 3.1)
	res2 := v2.Validate(Input{
		Schema:    schema,
		Data:      invalidData,
		Direction: DirectionRequest,
		Options:   opts,
		BasePath:  "$.body",
		Version:   3.1,
	})
	assert.False(t, res2.Valid)
	require.Len(t, res2.UndeclaredValues, 1)
	assert.Equal(t, "$.body.withDescription.bogus", res2.UndeclaredValues[0].Path)
	assert.ElementsMatch(t, []string{"id"}, res2.UndeclaredValues[0].DeclaredProperties)
}

func TestStrictValidator_RefWithSibling_RootBodySchema(t *testing.T) {
	yml := `openapi: 3.1.0
info:
  title: Root Ref Sibling
  version: 1.0.0
paths:
  /items:
    post:
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/Item'
              title: Root Request Item
              description: Annotated root body schema
      responses:
        '200':
          description: OK
components:
  schemas:
    Item:
      type: object
      properties:
        id:
          type: string
        name:
          type: string
`
	model := buildSchemaFromYAML(t, yml)
	rootSchema := model.Model.Paths.PathItems.GetOrZero("/items").Post.RequestBody.Content.GetOrZero("application/json").Schema.Schema()
	require.NotNil(t, rootSchema)

	opts := config.NewValidationOptions(config.WithStrictMode())

	res := ValidateBody(rootSchema, map[string]any{"id": "1", "name": "widget"}, DirectionRequest, opts, 3.1)
	assert.True(t, res.Valid)
	assert.Empty(t, res.UndeclaredValues)

	resInvalid := ValidateBody(rootSchema, map[string]any{"id": "1", "unexpected": "x"}, DirectionRequest, opts, 3.1)
	assert.False(t, resInvalid.Valid)
	require.Len(t, resInvalid.UndeclaredValues, 1)
	assert.Equal(t, "$.body.unexpected", resInvalid.UndeclaredValues[0].Path)
	assert.ElementsMatch(t, []string{"id", "name"}, resInvalid.UndeclaredValues[0].DeclaredProperties)
}

func TestStrictValidator_RefWithSibling_NestedObjectsAndArrays(t *testing.T) {
	yml := `openapi: 3.1.0
info:
  title: Nested And Arrays
  version: 1.0.0
paths: {}
components:
  schemas:
    Leaf:
      type: object
      properties:
        code:
          type: string
    Middle:
      type: object
      properties:
        leaf:
          $ref: '#/components/schemas/Leaf'
          description: Nested leaf with sibling
    LeafList:
      type: array
      items:
        $ref: '#/components/schemas/Leaf'
        title: Annotated array item
    Root:
      type: object
      properties:
        middle:
          $ref: '#/components/schemas/Middle'
          title: Middle object with sibling
        directItems:
          type: array
          items:
            $ref: '#/components/schemas/Leaf'
            description: Direct array item ref with sibling
        listRef:
          $ref: '#/components/schemas/LeafList'
          description: Ref to array schema with sibling
        tuple:
          type: array
          prefixItems:
            - $ref: '#/components/schemas/Leaf'
              title: First tuple element
          unevaluatedItems:
            $ref: '#/components/schemas/Leaf'
            description: Remaining tuple elements
`
	model := buildSchemaFromYAML(t, yml)
	schema := getSchema(t, model, "Root")
	opts := config.NewValidationOptions(config.WithStrictMode())

	t.Run("all nested and array paths valid", func(t *testing.T) {
		data := map[string]any{
			"middle":      map[string]any{"leaf": map[string]any{"code": "A"}},
			"directItems": []any{map[string]any{"code": "B"}, map[string]any{"code": "C"}},
			"listRef":     []any{map[string]any{"code": "D"}},
			"tuple":       []any{map[string]any{"code": "E"}, map[string]any{"code": "F"}},
		}
		res := ValidateBody(schema, data, DirectionRequest, opts, 3.1)
		assert.True(t, res.Valid)
		assert.Empty(t, res.UndeclaredValues)
	})

	t.Run("undeclared properties caught across nested object and all array forms", func(t *testing.T) {
		data := map[string]any{
			"middle":      map[string]any{"leaf": map[string]any{"code": "A", "badLeaf": 1}},
			"directItems": []any{map[string]any{"code": "B"}, map[string]any{"code": "C", "badDirect": 2}},
			"listRef":     []any{map[string]any{"code": "D", "badListRef": 3}},
			"tuple":       []any{map[string]any{"code": "E", "badPrefix": 4}, map[string]any{"code": "F", "badUneval": 5}},
		}
		res := ValidateBody(schema, data, DirectionRequest, opts, 3.1)
		assert.False(t, res.Valid)

		paths := make([]string, 0, len(res.UndeclaredValues))
		for _, uv := range res.UndeclaredValues {
			paths = append(paths, uv.Path)
		}
		assert.ElementsMatch(t, []string{
			"$.body.middle.leaf.badLeaf",
			"$.body.directItems[1].badDirect",
			"$.body.listRef[0].badListRef",
			"$.body.tuple[0].badPrefix",
			"$.body.tuple[1].badUneval",
		}, paths)
	})
}

func TestStrictValidator_RefWithSibling_ReadOnlyAndWriteOnly(t *testing.T) {
	yml := `openapi: 3.1.0
info:
  title: ReadOnly WriteOnly Siblings
  version: 1.0.0
paths: {}
components:
  schemas:
    Payload:
      type: object
      properties:
        token:
          type: string
    ReadOnlyTarget:
      type: object
      readOnly: true
      properties:
        createdAt:
          type: string
    WriteOnlyTarget:
      type: object
      writeOnly: true
      properties:
        secret:
          type: string
    Container:
      type: object
      properties:
        siblingReadOnly:
          $ref: '#/components/schemas/Payload'
          readOnly: true
        siblingWriteOnly:
          $ref: '#/components/schemas/Payload'
          writeOnly: true
        inheritedReadOnly:
          $ref: '#/components/schemas/ReadOnlyTarget'
          description: Inherits readOnly from target
        overriddenReadOnly:
          $ref: '#/components/schemas/ReadOnlyTarget'
          readOnly: false
        inheritedWriteOnly:
          $ref: '#/components/schemas/WriteOnlyTarget'
          title: Inherits writeOnly from target
`
	model := buildSchemaFromYAML(t, yml)
	schema := getSchema(t, model, "Container")

	t.Run("request rejects sibling and inherited readOnly when StrictRejectReadOnly enabled, validates writeOnly and overridden", func(t *testing.T) {
		opts := config.NewValidationOptions(config.WithStrictMode(), config.WithStrictRejectReadOnly())
		data := map[string]any{
			"siblingReadOnly":    map[string]any{"token": "t1"},
			"inheritedReadOnly":  map[string]any{"createdAt": "2026-01-01"},
			"siblingWriteOnly":   map[string]any{"token": "t2", "undeclaredInWriteOnly": "bad"},
			"overriddenReadOnly": map[string]any{"createdAt": "2026-01-02", "undeclaredInOverride": "bad"},
		}
		res := ValidateBody(schema, data, DirectionRequest, opts, 3.1)
		assert.False(t, res.Valid)
		require.Len(t, res.UndeclaredValues, 4)

		byPath := make(map[string]UndeclaredValue, len(res.UndeclaredValues))
		for _, uv := range res.UndeclaredValues {
			byPath[uv.Path] = uv
		}
		assert.Equal(t, TypeReadOnlyProperty, byPath["$.body.siblingReadOnly"].Type)
		assert.Greater(t, byPath["$.body.siblingReadOnly"].SpecLine, 0)
		assert.Equal(t, TypeReadOnlyProperty, byPath["$.body.inheritedReadOnly"].Type)
		assert.Equal(t, "property", byPath["$.body.siblingWriteOnly.undeclaredInWriteOnly"].Type)
		assert.Equal(t, "property", byPath["$.body.overriddenReadOnly.undeclaredInOverride"].Type)
	})

	t.Run("request skips readOnly when StrictRejectReadOnly disabled and validates writeOnly target", func(t *testing.T) {
		opts := config.NewValidationOptions(config.WithStrictMode())
		data := map[string]any{
			"siblingReadOnly":  map[string]any{"token": "t1", "ignoredBecauseSkipped": true},
			"siblingWriteOnly": map[string]any{"token": "t2"},
		}
		res := ValidateBody(schema, data, DirectionRequest, opts, 3.1)
		assert.True(t, res.Valid)
		assert.Empty(t, res.UndeclaredValues)
	})

	t.Run("response rejects sibling and inherited writeOnly when StrictRejectWriteOnly enabled, validates readOnly target", func(t *testing.T) {
		opts := config.NewValidationOptions(config.WithStrictMode(), config.WithStrictRejectWriteOnly())
		data := map[string]any{
			"siblingWriteOnly":   map[string]any{"token": "t1"},
			"inheritedWriteOnly": map[string]any{"secret": "s1"},
			"siblingReadOnly":    map[string]any{"token": "t2", "undeclaredInReadOnly": "bad"},
		}
		res := ValidateBody(schema, data, DirectionResponse, opts, 3.1)
		assert.False(t, res.Valid)
		require.Len(t, res.UndeclaredValues, 3)

		byPath := make(map[string]UndeclaredValue, len(res.UndeclaredValues))
		for _, uv := range res.UndeclaredValues {
			byPath[uv.Path] = uv
		}
		assert.Equal(t, TypeWriteOnlyProperty, byPath["$.body.siblingWriteOnly"].Type)
		assert.Greater(t, byPath["$.body.siblingWriteOnly"].SpecLine, 0)
		assert.Equal(t, TypeWriteOnlyProperty, byPath["$.body.inheritedWriteOnly"].Type)
		assert.Equal(t, "property", byPath["$.body.siblingReadOnly.undeclaredInReadOnly"].Type)
	})
}

func TestStrictValidator_RefWithSibling_CompositionAllOfOneOfAnyOf(t *testing.T) {
	yml := `openapi: 3.1.0
info:
  title: Composition With Sibling Refs
  version: 1.0.0
paths: {}
components:
  schemas:
    Base:
      type: object
      properties:
        id:
          type: string
    ComposedAllOf:
      allOf:
        - $ref: '#/components/schemas/Base'
          title: Base in allOf with sibling
        - type: object
          properties:
            name:
              type: string
    Dog:
      type: object
      required:
        - petType
        - bark
      properties:
        petType:
          type: string
          const: dog
        bark:
          type: boolean
    Cat:
      type: object
      required:
        - petType
        - meow
      properties:
        petType:
          type: string
          const: cat
        meow:
          type: boolean
    PetOneOf:
      oneOf:
        - $ref: '#/components/schemas/Dog'
          deprecated: true
        - $ref: '#/components/schemas/Cat'
          deprecated: true
    PetDiscriminated:
      oneOf:
        - $ref: '#/components/schemas/Dog'
          description: Dog variant
        - $ref: '#/components/schemas/Cat'
          description: Cat variant
      discriminator:
        propertyName: petType
        mapping:
          dog: '#/components/schemas/Dog'
          cat: '#/components/schemas/Cat'
    PetAnyOf:
      anyOf:
        - $ref: '#/components/schemas/Dog'
          title: AnyOf dog
        - $ref: '#/components/schemas/Cat'
          title: AnyOf cat
    Envelope:
      type: object
      properties:
        allOfProp:
          $ref: '#/components/schemas/ComposedAllOf'
          description: Ref to allOf with sibling
        nestedAllOf:
          allOf:
            - $ref: '#/components/schemas/ComposedAllOf'
              title: Nested allOf member with sibling
            - type: object
              properties:
                role:
                  type: string
        oneOfProp:
          $ref: '#/components/schemas/PetOneOf'
          title: Ref to oneOf with sibling
        discProp:
          $ref: '#/components/schemas/PetDiscriminated'
          title: Ref to discriminated oneOf with sibling
        anyOfProp:
          $ref: '#/components/schemas/PetAnyOf'
          description: Ref to anyOf with sibling
        siblingAllOfOnRef:
          $ref: '#/components/schemas/Base'
          allOf:
            - type: object
              properties:
                extraAllowed:
                  type: string
`
	model := buildSchemaFromYAML(t, yml)
	schema := getSchema(t, model, "Envelope")
	opts := config.NewValidationOptions(config.WithStrictMode())

	t.Run("all composition variants pass when valid", func(t *testing.T) {
		data := map[string]any{
			"allOfProp":         map[string]any{"id": "1", "name": "alice"},
			"nestedAllOf":       map[string]any{"id": "2", "name": "bob", "role": "admin"},
			"oneOfProp":         map[string]any{"petType": "cat", "meow": true},
			"discProp":          map[string]any{"petType": "dog", "bark": true},
			"anyOfProp":         map[string]any{"petType": "cat", "meow": false},
			"siblingAllOfOnRef": map[string]any{"id": "3", "extraAllowed": "ok"},
		}
		res := ValidateBody(schema, data, DirectionRequest, opts, 3.1)
		assert.True(t, res.Valid)
		assert.Empty(t, res.UndeclaredValues)
	})

	t.Run("oneOf variants with identical sibling annotations do not collide in schema cache", func(t *testing.T) {
		v := NewValidator(opts, 3.1)
		// Validate dog first, then cat on the same Validator instance to exercise localCache.
		dogRes := v.Validate(Input{
			Schema:    schema,
			Data:      map[string]any{"oneOfProp": map[string]any{"petType": "dog", "bark": true}},
			Direction: DirectionRequest,
			Options:   opts,
			BasePath:  "$.body",
			Version:   3.1,
		})
		assert.True(t, dogRes.Valid)

		catRes := v.Validate(Input{
			Schema:    schema,
			Data:      map[string]any{"oneOfProp": map[string]any{"petType": "cat", "meow": true}},
			Direction: DirectionRequest,
			Options:   opts,
			BasePath:  "$.body",
			Version:   3.1,
		})
		assert.True(t, catRes.Valid)

		catBadRes := v.Validate(Input{
			Schema:    schema,
			Data:      map[string]any{"oneOfProp": map[string]any{"petType": "cat", "meow": true, "bark": false}},
			Direction: DirectionRequest,
			Options:   opts,
			BasePath:  "$.body",
			Version:   3.1,
		})
		assert.False(t, catBadRes.Valid)
		require.Len(t, catBadRes.UndeclaredValues, 1)
		assert.Equal(t, "$.body.oneOfProp.bark", catBadRes.UndeclaredValues[0].Path)
	})

	t.Run("undeclared properties inside composed ref targets are rejected", func(t *testing.T) {
		data := map[string]any{
			"allOfProp":         map[string]any{"id": "1", "name": "alice", "bad1": true},
			"nestedAllOf":       map[string]any{"id": "2", "name": "bob", "role": "admin", "bad2": true},
			"oneOfProp":         map[string]any{"petType": "dog", "bark": true, "bad3": true},
			"discProp":          map[string]any{"petType": "cat", "meow": true, "bad4": true},
			"anyOfProp":         map[string]any{"petType": "dog", "bark": false, "bad5": true},
			"siblingAllOfOnRef": map[string]any{"id": "3", "extraAllowed": "ok", "bad6": true},
		}
		res := ValidateBody(schema, data, DirectionRequest, opts, 3.1)
		assert.False(t, res.Valid)

		paths := make([]string, 0, len(res.UndeclaredValues))
		for _, uv := range res.UndeclaredValues {
			paths = append(paths, uv.Path)
		}
		assert.ElementsMatch(t, []string{
			"$.body.allOfProp.bad1",
			"$.body.nestedAllOf.bad2",
			"$.body.oneOfProp.bad3",
			"$.body.discProp.bad4",
			"$.body.anyOfProp.bad5",
			"$.body.siblingAllOfOnRef.bad6",
		}, paths)
	})
}

func TestStrictValidator_RefWithSibling_StructuralOverlayAndAdditionalProperties(t *testing.T) {
	yml := `openapi: 3.1.0
info:
  title: Structural Sibling Keywords
  version: 1.0.0
paths: {}
components:
  schemas:
    Meta:
      type: object
      properties:
        tag:
          type: string
    Base:
      type: object
      properties:
        id:
          type: string
        meta:
          type: object
          properties:
            created:
              type: string
    ClosedTarget:
      type: object
      additionalProperties: false
      properties:
        inner:
          $ref: '#/components/schemas/Meta'
          title: Inner meta
    WithAddlSchema:
      type: object
      properties:
        id:
          type: string
      additionalProperties:
        $ref: '#/components/schemas/Meta'
        description: Additional property value schema
    Container:
      type: object
      properties:
        extended:
          $ref: '#/components/schemas/Base'
          properties:
            siblingProp:
              type: string
            meta:
              properties:
                updated:
                  type: string
          patternProperties:
            "^x-":
              $ref: '#/components/schemas/Meta'
              title: Extension value
        closedWithSibling:
          $ref: '#/components/schemas/ClosedTarget'
          title: Annotated closed target
        siblingClosed:
          $ref: '#/components/schemas/Base'
          additionalProperties: false
        addlSchemaProp:
          $ref: '#/components/schemas/WithAddlSchema'
          description: Annotated map-like target
`
	model := buildSchemaFromYAML(t, yml)
	schema := getSchema(t, model, "Container")
	opts := config.NewValidationOptions(config.WithStrictMode())

	t.Run("sibling properties, merged overlapping property, and patternProperties all work", func(t *testing.T) {
		data := map[string]any{
			"extended": map[string]any{
				"id":          "1",
				"siblingProp": "ok",
				"meta":        map[string]any{"created": "2026", "updated": "2027"},
				"x-meta":      map[string]any{"tag": "v1"},
			},
			"closedWithSibling": map[string]any{
				"inner": map[string]any{"tag": "t1"},
			},
			"siblingClosed": map[string]any{
				"id":   "2",
				"meta": map[string]any{"created": "2026"},
			},
		}
		res := ValidateBody(schema, data, DirectionRequest, opts, 3.1)
		assert.True(t, res.Valid)
		assert.Empty(t, res.UndeclaredValues)
	})

	t.Run("undeclared properties inside merged props, patternProperties, closed target, and additionalProperties schema are caught", func(t *testing.T) {
		data := map[string]any{
			"extended": map[string]any{
				"id":      "1",
				"meta":    map[string]any{"created": "2026", "updated": "2027", "badMeta": true},
				"x-meta":  map[string]any{"tag": "v1", "badPatternChild": true},
				"badRoot": true,
			},
			"closedWithSibling": map[string]any{
				// Extra property on closedWithSibling is short-circuited (additionalProperties: false),
				// while inner.badInner MUST still be caught via recursion.
				"extraSkipped": "base-catches",
				"inner":        map[string]any{"tag": "t1", "badInner": true},
			},
			"siblingClosed": map[string]any{
				"extraSkipped": "base-catches",
				"meta":         map[string]any{"created": "2026", "badNested": true},
			},
			"addlSchemaProp": map[string]any{
				"id":        "1",
				"extraDict": map[string]any{"tag": "v1", "badAddlChild": true},
			},
		}
		res := ValidateBody(schema, data, DirectionRequest, opts, 3.1)
		assert.False(t, res.Valid)

		paths := make([]string, 0, len(res.UndeclaredValues))
		for _, uv := range res.UndeclaredValues {
			paths = append(paths, uv.Path)
		}
		assert.ElementsMatch(t, []string{
			"$.body.extended.meta.badMeta",
			"$.body.extended.x-meta.badPatternChild",
			"$.body.extended.badRoot",
			"$.body.closedWithSibling.inner.badInner",
			"$.body.siblingClosed.meta.badNested",
			"$.body.addlSchemaProp.extraDict",
			"$.body.addlSchemaProp.extraDict.badAddlChild",
		}, paths)
	})
}

func TestStrictValidator_RefWithSibling_DependentSchemasAndIfThenElse(t *testing.T) {
	yml := `openapi: 3.1.0
info:
  title: Dependent and Conditional Sibling Refs
  version: 1.0.0
paths: {}
components:
  schemas:
    BillingDetails:
      type: object
      properties:
        billingAddress:
          type: string
    KindACondition:
      type: object
      required: [kind]
      properties:
        kind:
          const: a
    KindAFields:
      type: object
      properties:
        aOnly:
          type: string
    KindBFields:
      type: object
      properties:
        bOnly:
          type: string
    Order:
      type: object
      properties:
        kind:
          type: string
        creditCard:
          type: string
      dependentSchemas:
        creditCard:
          $ref: '#/components/schemas/BillingDetails'
          description: Billing details required with card
      if:
        $ref: '#/components/schemas/KindACondition'
        title: Check kind A
      then:
        $ref: '#/components/schemas/KindAFields'
        description: Fields for kind A
      else:
        $ref: '#/components/schemas/KindBFields'
        description: Fields for kind B
`
	model := buildSchemaFromYAML(t, yml)
	schema := getSchema(t, model, "Order")
	opts := config.NewValidationOptions(config.WithStrictMode())

	resA := ValidateBody(schema, map[string]any{
		"kind":           "a",
		"creditCard":     "4111",
		"billingAddress": "123 Main St",
		"aOnly":          "ok",
	}, DirectionRequest, opts, 3.1)
	assert.True(t, resA.Valid)

	resB := ValidateBody(schema, map[string]any{
		"kind":  "b",
		"bOnly": "ok",
	}, DirectionRequest, opts, 3.1)
	assert.True(t, resB.Valid)

	resBad := ValidateBody(schema, map[string]any{
		"kind":  "a",
		"bOnly": "wrong-branch",
	}, DirectionRequest, opts, 3.1)
	assert.False(t, resBad.Valid)
	require.Len(t, resBad.UndeclaredValues, 1)
	assert.Equal(t, "$.body.bOnly", resBad.UndeclaredValues[0].Path)
}

func TestStrictValidator_RefWithSibling_ChainedRefs(t *testing.T) {
	yml := `openapi: 3.1.0
info:
  title: Chained Sibling Refs
  version: 1.0.0
paths: {}
components:
  schemas:
    Leaf:
      type: object
      properties:
        id:
          type: string
    MiddleWithProp:
      $ref: '#/components/schemas/Leaf'
      description: Middle layer
      properties:
        middleProp:
          type: string
    MiddleWriteOnly:
      $ref: '#/components/schemas/Leaf'
      writeOnly: true
    BareAliasToMiddle:
      $ref: '#/components/schemas/MiddleWithProp'
    Outer:
      type: object
      properties:
        chained:
          $ref: '#/components/schemas/MiddleWithProp'
          title: Outer layer
        bareToSibling:
          $ref: '#/components/schemas/MiddleWithProp'
        siblingThroughBare:
          $ref: '#/components/schemas/BareAliasToMiddle'
          title: Outer through bare alias
        chainedWriteOnly:
          $ref: '#/components/schemas/MiddleWriteOnly'
          title: Chained writeOnly ref
`
	model := buildSchemaFromYAML(t, yml)
	schema := getSchema(t, model, "Outer")

	t.Run("all chained forms allow leaf and intermediate properties and reject undeclared", func(t *testing.T) {
		opts := config.NewValidationOptions(config.WithStrictMode())
		validData := map[string]any{
			"chained":            map[string]any{"id": "1", "middleProp": "m1"},
			"bareToSibling":      map[string]any{"id": "2", "middleProp": "m2"},
			"siblingThroughBare": map[string]any{"id": "3", "middleProp": "m3"},
			"chainedWriteOnly":   map[string]any{"id": "4"},
		}
		res := ValidateBody(schema, validData, DirectionRequest, opts, 3.1)
		assert.True(t, res.Valid)
		assert.Empty(t, res.UndeclaredValues)

		invalidData := map[string]any{
			"chained":            map[string]any{"id": "1", "middleProp": "m1", "bad1": 1},
			"bareToSibling":      map[string]any{"id": "2", "bad2": 2},
			"siblingThroughBare": map[string]any{"id": "3", "bad3": 3},
		}
		resBad := ValidateBody(schema, invalidData, DirectionRequest, opts, 3.1)
		assert.False(t, resBad.Valid)

		paths := make([]string, 0, len(resBad.UndeclaredValues))
		for _, uv := range resBad.UndeclaredValues {
			paths = append(paths, uv.Path)
		}
		assert.ElementsMatch(t, []string{
			"$.body.chained.bad1",
			"$.body.bareToSibling.bad2",
			"$.body.siblingThroughBare.bad3",
		}, paths)
	})

	t.Run("chained writeOnly inherited in response", func(t *testing.T) {
		opts := config.NewValidationOptions(config.WithStrictMode(), config.WithStrictRejectWriteOnly())
		res := ValidateBody(schema, map[string]any{
			"chainedWriteOnly": map[string]any{"id": "4"},
		}, DirectionResponse, opts, 3.1)
		assert.False(t, res.Valid)
		require.Len(t, res.UndeclaredValues, 1)
		assert.Equal(t, "$.body.chainedWriteOnly", res.UndeclaredValues[0].Path)
		assert.Equal(t, TypeWriteOnlyProperty, res.UndeclaredValues[0].Type)
	})
}

func TestStrictValidator_RefWithSibling_CycleProtection(t *testing.T) {
	t.Run("recursive tree with sibling annotations", func(t *testing.T) {
		yml := `openapi: 3.1.0
info:
  title: Recursive Tree
  version: 1.0.0
paths: {}
components:
  schemas:
    Node:
      type: object
      properties:
        name:
          type: string
        child:
          $ref: '#/components/schemas/Node'
          description: Optional child node
`
		model := buildSchemaFromYAML(t, yml)
		schema := getSchema(t, model, "Node")
		opts := config.NewValidationOptions(config.WithStrictMode())

		validTree := map[string]any{
			"name": "root",
			"child": map[string]any{
				"name": "level1",
				"child": map[string]any{
					"name": "level2",
				},
			},
		}
		res := ValidateBody(schema, validTree, DirectionRequest, opts, 3.1)
		assert.True(t, res.Valid)

		invalidTree := map[string]any{
			"name": "root",
			"child": map[string]any{
				"name": "level1",
				"child": map[string]any{
					"name":  "level2",
					"bogus": "nope",
				},
			},
		}
		resBad := ValidateBody(schema, invalidTree, DirectionRequest, opts, 3.1)
		assert.False(t, resBad.Valid)
		require.Len(t, resBad.UndeclaredValues, 1)
		assert.Equal(t, "$.body.child.child.bogus", resBad.UndeclaredValues[0].Path)
	})

	t.Run("direct mutual ref cycle with siblings terminates safely", func(t *testing.T) {
		yml := `openapi: 3.1.0
info:
  title: Mutual Cycle
  version: 1.0.0
paths: {}
components:
  schemas:
    CycleA:
      $ref: '#/components/schemas/CycleB'
      title: Cycle A
      properties:
        a:
          type: string
    CycleB:
      $ref: '#/components/schemas/CycleA'
      title: Cycle B
      properties:
        b:
          type: string
`
		doc, err := libopenapi.NewDocument([]byte(yml))
		require.NoError(t, err)
		model, _ := doc.BuildV3Model()
		require.NotNil(t, model)
		schema := getSchema(t, model, "CycleA")
		opts := config.NewValidationOptions(config.WithStrictMode())

		res := ValidateBody(schema, map[string]any{"a": "1", "b": "2"}, DirectionRequest, opts, 3.1)
		assert.True(t, res.Valid)

		resBad := ValidateBody(schema, map[string]any{"a": "1", "b": "2", "c": "3"}, DirectionRequest, opts, 3.1)
		assert.False(t, resBad.Valid)
		require.Len(t, resBad.UndeclaredValues, 1)
		assert.Equal(t, "$.body.c", resBad.UndeclaredValues[0].Path)
	})
}

func TestStrictValidator_RefWithSibling_ConcurrentAndNoMutation(t *testing.T) {
	yml := `openapi: 3.1.0
info:
  title: Concurrent Sibling Refs
  version: 1.0.0
paths: {}
components:
  schemas:
    Target:
      type: object
      properties:
        id:
          type: string
    Middle:
      $ref: '#/components/schemas/Target'
      properties:
        extra:
          type: string
    RequestObject:
      type: object
      properties:
        data:
          $ref: '#/components/schemas/Middle'
          title: Annotated ref
          readOnly: true
`
	model := buildSchemaFromYAML(t, yml)
	reqSchema := getSchema(t, model, "RequestObject")
	targetSchema := getSchema(t, model, "Target")
	dataProxy := reqSchema.Properties.GetOrZero("data")
	require.NotNil(t, dataProxy)
	dataSibling := dataProxy.Schema()
	require.NotNil(t, dataSibling)

	origParentProxy := dataSibling.ParentProxy
	origTargetReadOnly := targetSchema.ReadOnly
	origTargetPropLen := targetSchema.Properties.Len()

	opts := config.NewValidationOptions(config.WithStrictMode())

	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			if idx%2 == 0 {
				res := ValidateBody(reqSchema, map[string]any{
					"data": map[string]any{"id": "1", "extra": "ok"},
				}, DirectionResponse, opts, 3.1)
				assert.True(t, res.Valid)
			} else {
				res := ValidateBody(reqSchema, map[string]any{
					"data": map[string]any{"id": "1", "extra": "ok", "bad": "x"},
				}, DirectionResponse, opts, 3.1)
				assert.False(t, res.Valid)
			}
		}(i)
	}
	wg.Wait()

	// Verify shared model schemas were not mutated.
	assert.Equal(t, origParentProxy, dataSibling.ParentProxy)
	assert.Equal(t, origTargetReadOnly, targetSchema.ReadOnly)
	assert.Equal(t, origTargetPropLen, targetSchema.Properties.Len())
	assert.Nil(t, dataSibling.Properties)

	// Guard against nil schema inputs in helper functions.
	var nilSchema *base.Schema
	assert.False(t, isTransformedSiblingRefView(nilSchema))
	assert.Zero(t, schemaHash(nilSchema))
	assert.False(t, hasRefWithSiblingsNode(nil))
	p, n := extractRefProxyFromTransformed(nil)
	assert.Nil(t, p)
	assert.Nil(t, n)
}

func TestStrictValidator_RefWithSibling_BesideAllOfKeywordsAndCombinedPolymorphic(t *testing.T) {
	yml := `openapi: 3.1.0
info:
  title: Beside-AllOf Siblings And Combined Polymorphic
  version: 1.0.0
paths: {}
components:
  schemas:
    Target:
      type: object
      properties:
        id:
          type: string
    Dog:
      type: object
      required: [petType, bark]
      properties:
        petType:
          const: dog
        bark:
          type: boolean
    Cat:
      type: object
      required: [petType, meow]
      properties:
        petType:
          const: cat
        meow:
          type: boolean
    PetOneOf:
      oneOf:
        - $ref: '#/components/schemas/Dog'
        - $ref: '#/components/schemas/Cat'
    Holder:
      type: object
      properties:
        withUnevaluatedOnly:
          $ref: '#/components/schemas/Target'
          unevaluatedProperties: false
        withAnchorOnly:
          $ref: '#/components/schemas/Target'
          $anchor: target_anchor
        oneOfWithSiblingAllOf:
          $ref: '#/components/schemas/PetOneOf'
          allOf:
            - type: object
              properties:
                owner:
                  type: string
`
	model := buildSchemaFromYAML(t, yml)
	schema := getSchema(t, model, "Holder")
	opts := config.NewValidationOptions(config.WithStrictMode())

	validData := map[string]any{
		"withUnevaluatedOnly":   map[string]any{"id": "1"},
		"withAnchorOnly":        map[string]any{"id": "2"},
		"oneOfWithSiblingAllOf": map[string]any{"petType": "dog", "bark": true, "owner": "alice"},
	}
	res := ValidateBody(schema, validData, DirectionRequest, opts, 3.1)
	assert.True(t, res.Valid)
	assert.Empty(t, res.UndeclaredValues)

	invalidData := map[string]any{
		"withUnevaluatedOnly":   map[string]any{"id": "1", "bad1": true},
		"withAnchorOnly":        map[string]any{"id": "2", "bad2": true},
		"oneOfWithSiblingAllOf": map[string]any{"petType": "dog", "bark": true, "owner": "alice", "bad3": true},
	}
	resBad := ValidateBody(schema, invalidData, DirectionRequest, opts, 3.1)
	assert.False(t, resBad.Valid)

	paths := make([]string, 0, len(resBad.UndeclaredValues))
	for _, uv := range resBad.UndeclaredValues {
		paths = append(paths, uv.Path)
	}
	assert.ElementsMatch(t, []string{
		"$.body.withUnevaluatedOnly.bad1",
		"$.body.withAnchorOnly.bad2",
		"$.body.oneOfWithSiblingAllOf.bad3",
	}, paths)
}
