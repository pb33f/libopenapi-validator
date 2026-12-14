// Copyright 2023-2026 Princess Beef Heavy Industries, LLC / Dave Shanley
// SPDX-License-Identifier: MIT

package validator

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/pb33f/testify/require"
)

func TestOperationParameterResolution(t *testing.T) {
	const spec = `openapi: 3.2.0
info: {title: operations, version: 1.0.0}
paths:
  /reports:
    get:
      parameters:
        - {name: limit, in: query, required: true, schema: {type: integer}}
        - {name: X-Report, in: header, required: true, schema: {type: string}}
      responses: {"200": {description: OK}}
  /search:
    query:
      parameters:
        - {name: limit, in: query, required: true, schema: {type: integer}}
      responses: {"200": {description: OK}}
    additionalOperations:
      CUSTOM:
        parameters:
          - {name: range, in: query, required: true, schema: {type: string}}
        responses:
          "200":
            description: OK
            headers:
              X-Page: {required: true, schema: {type: integer}}`
	v := parityValidator(t, spec)
	t.Cleanup(v.Release)
	for _, tc := range []struct {
		method, path, query, header, missing string
	}{
		{http.MethodHead, "/reports", "", "weekly", "limit"},
		{http.MethodHead, "/reports", "?limit=1", "", "X-Report"},
		{http.MethodHead, "/reports", "?limit=1", "weekly", ""},
		{"QUERY", "/search", "", "", "limit"},
		{"QUERY", "/search", "?limit=1", "", ""},
		{"CUSTOM", "/search", "", "", "range"},
		{"CUSTOM", "/search", "?range=last", "", ""},
		{"custom", "/search", "", "", "range"},
		{"custom", "/search", "?range=last", "", ""},
	} {
		t.Run(tc.method+" "+tc.path+" "+tc.missing, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path+tc.query, nil)
			if tc.header != "" {
				req.Header.Set("X-Report", tc.header)
			}
			valid, errs := v.ValidateHttpRequestSync(req)
			if tc.missing == "" {
				require.Empty(t, errs)
				require.True(t, valid)
				return
			}
			require.False(t, valid)
			require.Len(t, errs, 1)
			require.Equal(t, tc.missing, errs[0].ParameterName)
			require.Equal(t, tc.method, errs[0].RequestMethod)
			require.NotEmpty(t, errs[0].SchemaValidationErrors)
			location := errs[0].SchemaValidationErrors[0].KeywordLocation
			switch tc.method {
			case http.MethodHead:
				require.Contains(t, location, "/reports/get/parameters/")
			case "QUERY":
				require.Contains(t, location, "/search/query/parameters/")
			default:
				require.Contains(t, location, "/search/additionalOperations/CUSTOM/parameters/")
			}
		})
	}
	t.Run("custom response header", func(t *testing.T) {
		req := httptest.NewRequest("custom", "/search?range=last", nil)
		valid, errs := v.ValidateHttpResponse(req, httptest.NewRecorder().Result())
		require.False(t, valid)
		require.Len(t, errs, 1)
		require.Len(t, errs[0].SchemaValidationErrors, 1)
		require.Equal(t, "/paths/search/additionalOperations/CUSTOM/responses/200/headers/X-Page/required",
			errs[0].SchemaValidationErrors[0].KeywordLocation)
	})
}
