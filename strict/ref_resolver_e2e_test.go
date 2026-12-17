// Copyright 2023-2026 Princess Beef Heavy Industries, LLC / Dave Shanley
// SPDX-License-Identifier: MIT

package strict_test

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/pb33f/libopenapi"
	"github.com/pb33f/testify/assert"
	"github.com/pb33f/testify/require"

	validator "github.com/pb33f/libopenapi-validator"
	"github.com/pb33f/libopenapi-validator/config"
)

func TestStrictModeEndToEnd_Issue369_RefWithSiblingAnnotations(t *testing.T) {
	spec := `openapi: 3.1.0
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
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/ResponseObject'
                description: Annotated root response schema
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
        items:
          type: array
          items:
            $ref: '#/components/schemas/TargetSchema'
            description: Item sibling on $ref
    ResponseObject:
      type: object
      properties:
        result:
          $ref: '#/components/schemas/TargetSchema'
          description: Response target with sibling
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
	doc, err := libopenapi.NewDocument([]byte(spec))
	require.NoError(t, err)
	v, errs := validator.NewValidator(doc, config.WithStrictMode())
	require.Empty(t, errs)

	t.Run("valid request passes full strict HTTP validation", func(t *testing.T) {
		body := `{"data":{"id":"abc-123","context":"search-scope"},"items":[{"id":"item-1","context":"ctx"}]}`
		req := httptest.NewRequest(http.MethodPost, "/search", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")

		valid, valErrs := v.ValidateHttpRequest(req)
		assert.True(t, valid)
		assert.Empty(t, valErrs)
	})

	t.Run("undeclared property in request ref-with-sibling is rejected", func(t *testing.T) {
		body := `{"data":{"id":"abc-123","context":"search-scope","unexpected":"boom"}}`
		req := httptest.NewRequest(http.MethodPost, "/search", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")

		valid, valErrs := v.ValidateHttpRequest(req)
		assert.False(t, valid)
		require.Len(t, valErrs, 1)
		assert.Contains(t, valErrs[0].Message, "unexpected")
		assert.Contains(t, valErrs[0].Reason, "id")
		assert.Contains(t, valErrs[0].Reason, "context")
	})

	t.Run("valid response passes and undeclared response property is rejected", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/search", bytes.NewBufferString(`{"data":{"id":"abc-123"}}`))
		req.Header.Set("Content-Type", "application/json")

		validResp := &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(bytes.NewBufferString(`{"result":{"id":"res-1","context":"ok"}}`)),
		}
		valid, valErrs := v.ValidateHttpResponse(req, validResp)
		assert.True(t, valid)
		assert.Empty(t, valErrs)

		invalidResp := &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(bytes.NewBufferString(`{"result":{"id":"res-1","bogus":"nope"}}`)),
		}
		valid2, valErrs2 := v.ValidateHttpResponse(req, invalidResp)
		assert.False(t, valid2)
		require.Len(t, valErrs2, 1)
		assert.Contains(t, valErrs2[0].Message, "bogus")
		assert.Contains(t, valErrs2[0].Reason, "id")
		assert.Contains(t, valErrs2[0].Reason, "context")
	})
}
