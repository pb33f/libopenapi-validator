// Copyright 2023-2026 Princess Beef Heavy Industries, LLC / Dave Shanley
// SPDX-License-Identifier: MIT

package helpers

import (
	"mime"
	"net/http"

	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"

	"github.com/pb33f/libopenapi-validator/internal/operation"
)

// ExtractOperation selects the request's operation using the router's method
// rules, including HEAD fallback, QUERY and additional operations.
func ExtractOperation(request *http.Request, item *v3.PathItem) *v3.Operation {
	return operation.ForMethod(item, request.Method)
}

// ExtractContentType extracts the content type from the request header. First return argument is the content type
// of the request.The second (optional) argument is the charset of the request. The third (optional)
// argument is the boundary of the type (only used with forms really).
func ExtractContentType(contentType string) (string, string, string) {
	// mime.ParseMediaType: "If there is an error parsing the optional parameter,
	// the media type will be returned along with the error ErrInvalidMediaParameter."
	ct, params, _ := mime.ParseMediaType(contentType)
	return ct, params["charset"], params["boundary"]
}
