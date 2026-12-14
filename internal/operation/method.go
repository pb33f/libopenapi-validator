// Copyright 2023-2026 Princess Beef Heavy Industries, LLC / Dave Shanley
// SPDX-License-Identifier: MIT

// Package operation selects the same OpenAPI operation for routing and validation.
package operation

import (
	"net/http"
	"strings"

	"github.com/go-openapi/jsonpointer"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
	"github.com/pb33f/libopenapi/orderedmap"
)

// ForMethod selects the operation for method. HEAD falls back to GET.
// Additional operations match case-insensitively in declaration order.
func ForMethod(item *v3.PathItem, method string) *v3.Operation {
	op, _, _ := resolve(item, method)
	return op
}

const additionalPrefix = "additionalOperations/"

// Path returns the selected operation's path relative to its Path Item.
func Path(item *v3.PathItem, method string) string {
	_, key, additional := resolve(item, method)
	if additional {
		return additionalPrefix + jsonpointer.Escape(key)
	}
	return key
}

// NormalizePath accepts a raw HTTP method or the path returned by Path.
// Only built-in operation names are lowercased.
func NormalizePath(method string) string {
	if strings.HasPrefix(method, additionalPrefix) {
		return method
	}
	return strings.ToLower(method)
}

func resolve(item *v3.PathItem, method string) (op *v3.Operation, key string, additional bool) {
	if item == nil {
		return nil, strings.ToLower(method), false
	}
	switch method {
	case http.MethodGet:
		return item.Get, "get", false
	case http.MethodPut:
		return item.Put, "put", false
	case http.MethodPost:
		return item.Post, "post", false
	case http.MethodDelete:
		return item.Delete, "delete", false
	case http.MethodOptions:
		return item.Options, "options", false
	case http.MethodHead:
		if item.Head != nil {
			return item.Head, "head", false
		}
		return item.Get, "get", false
	case http.MethodPatch:
		return item.Patch, "patch", false
	case http.MethodTrace:
		return item.Trace, "trace", false
	case "QUERY":
		return item.Query, "query", false
	}
	if item.AdditionalOperations != nil {
		for pair := orderedmap.First(item.AdditionalOperations); pair != nil; pair = pair.Next() {
			if strings.EqualFold(pair.Key(), method) {
				return pair.Value(), pair.Key(), true
			}
		}
	}
	return nil, strings.ToLower(method), false
}
