// Copyright 2023-2026 Princess Beef Heavy Industries, LLC / Dave Shanley
// SPDX-License-Identifier: MIT

// Package operation selects the same OpenAPI operation for routing and validation.
package operation

import (
	"net/http"
	"strings"

	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
	"github.com/pb33f/libopenapi/orderedmap"
)

// ForMethod selects the operation for method. HEAD falls back to GET.
// Additional operations match case-insensitively in declaration order.
func ForMethod(item *v3.PathItem, method string) *v3.Operation {
	if item == nil {
		return nil
	}
	switch method {
	case http.MethodGet:
		return item.Get
	case http.MethodPut:
		return item.Put
	case http.MethodPost:
		return item.Post
	case http.MethodDelete:
		return item.Delete
	case http.MethodOptions:
		return item.Options
	case http.MethodHead:
		if item.Head != nil {
			return item.Head
		}
		return item.Get
	case http.MethodPatch:
		return item.Patch
	case http.MethodTrace:
		return item.Trace
	case "QUERY":
		return item.Query
	}
	if item.AdditionalOperations != nil {
		for pair := orderedmap.First(item.AdditionalOperations); pair != nil; pair = pair.Next() {
			if strings.EqualFold(pair.Key(), method) {
				return pair.Value()
			}
		}
	}
	return nil
}
