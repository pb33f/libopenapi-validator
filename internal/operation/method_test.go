// Copyright 2023-2026 Princess Beef Heavy Industries, LLC / Dave Shanley
// SPDX-License-Identifier: MIT

package operation

import (
	"net/http"
	"testing"

	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
	"github.com/pb33f/libopenapi/orderedmap"
	"github.com/pb33f/testify/assert"
)

func TestForMethod(t *testing.T) {
	operations := []*v3.Operation{{}, {}, {}, {}, {}, {}, {}, {}, {}}
	item := &v3.PathItem{
		Get: operations[0], Put: operations[1], Post: operations[2], Delete: operations[3],
		Options: operations[4], Head: operations[5], Patch: operations[6], Trace: operations[7], Query: operations[8],
	}
	methods := []string{http.MethodGet, http.MethodPut, http.MethodPost, http.MethodDelete, http.MethodOptions, http.MethodHead, http.MethodPatch, http.MethodTrace, "QUERY"}
	for i, method := range methods {
		assert.Same(t, operations[i], ForMethod(item, method))
	}
	item.Head = nil
	assert.Same(t, item.Get, ForMethod(item, http.MethodHead))
	assert.Nil(t, ForMethod(nil, http.MethodGet))
	assert.Nil(t, ForMethod(item, "UNKNOWN"))
	item.AdditionalOperations = orderedmap.New[string, *v3.Operation]()
	additional := &v3.Operation{}
	item.AdditionalOperations.Set("CUSTOM", additional)
	assert.Same(t, additional, ForMethod(item, "custom"))
}

func TestOperationPath(t *testing.T) {
	item := &v3.PathItem{Get: &v3.Operation{}, AdditionalOperations: orderedmap.New[string, *v3.Operation]()}
	item.AdditionalOperations.Set("Custom~Method", &v3.Operation{})
	assert.Equal(t, "get", Path(item, http.MethodHead))
	item.Head = &v3.Operation{}
	assert.Equal(t, "head", Path(item, http.MethodHead))
	assert.Equal(t, "query", Path(item, "QUERY"))
	custom := Path(item, "CUSTOM~METHOD")
	assert.Equal(t, "additionalOperations/Custom~0Method", custom)
	assert.Equal(t, custom, NormalizePath(custom))
	assert.Equal(t, "post", NormalizePath(http.MethodPost))
}
