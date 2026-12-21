// Copyright 2023-2025 Princess Beef Heavy Industries, LLC / Dave Shanley
// SPDX-License-Identifier: MIT

package parameters

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/pb33f/libopenapi"
	"github.com/pb33f/testify/assert"
	"github.com/pb33f/testify/require"

	"github.com/pb33f/libopenapi-validator/config"
	liberrors "github.com/pb33f/libopenapi-validator/errors"
	"github.com/pb33f/libopenapi-validator/paths"
)

func TestNewValidator_QueryParamMissing(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          schema:
            type: string
      operationId: locateFishy
`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)
	assert.Equal(t, 1, len(errors))
	assert.Equal(t, "Query parameter 'fishy' is missing", errors[0].Message)
	assert.Equal(t, request.Method, errors[0].RequestMethod)
	assert.Equal(t, request.URL.Path, errors[0].RequestPath)
	assert.Equal(t, "/a/fishy/on/a/dishy", errors[0].SpecPath)
}

func TestNewValidator_QueryParamNotMissing(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          schema:
            type: string
      operationId: locateFishy
`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy=cod", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)

	assert.Nil(t, errors)
}

func TestNewValidator_QueryParamMinimumLength_violation(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          schema:
            type: string
            minLength: 4
      operationId: locateFishy
`

	doc, err := libopenapi.NewDocument([]byte(spec))
	require.NoError(t, err)
	m, errs := doc.BuildV3Model()
	require.NoError(t, errs)

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy=cod", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)
	assert.Equal(t, 1, len(errors))
	assert.Equal(t, "Query parameter 'fishy' failed to validate", errors[0].Message)
}

func TestNewValidator_QueryParamMaximumLength_violation(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          schema:
            type: string
            maxLength: 1
      operationId: locateFishy
`

	doc, err := libopenapi.NewDocument([]byte(spec))
	require.NoError(t, err)
	m, errs := doc.BuildV3Model()
	require.NoError(t, errs)

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy=cod", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)
	assert.Equal(t, 1, len(errors))
	assert.Equal(t, "Query parameter 'fishy' failed to validate", errors[0].Message)
}

//func TestNewValidator_QueryParamMinimum_ignoredviolation(t *testing.T) {
//	spec := `openapi: 3.1.0
//paths:
//  /a/fishy/on/a/dishy:
//    get:
//      parameters:
//        - name: fishy
//          in: query
//          required: true
//          schema:
//            type: object
//      operationId: locateFishy
//`
//
//	doc, err := libopenapi.NewDocument([]byte(spec))
//	require.NoError(t, err)
//	m, errs := doc.BuildV3Model()
//	require.Len(t, errs, 0)
//
//	v := NewParameterValidator(&m.Model)
//
//	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy=cod", nil)
//
//	valid, errors := v.ValidateQueryParams(request)
//	assert.False(t, valid)
//	assert.Equal(t, 1, len(errors))
//	assert.Equal(t, "Query parameter 'fishy' failed to validate", errors[0].Message)
//}

func TestNewValidator_QueryParamMinimum(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          schema:
            type: string
            minLength: 4
      operationId: locateFishy
`

	doc, err := libopenapi.NewDocument([]byte(spec))
	require.NoError(t, err)
	m, errs := doc.BuildV3Model()
	require.NoError(t, errs)

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy=salmon", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)

	assert.Nil(t, errors)
}

func TestNewValidator_QueryParamMaximum(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          schema:
            type: string
            maxLength: 10
      operationId: locateFishy
`

	doc, err := libopenapi.NewDocument([]byte(spec))
	require.NoError(t, err)
	m, errs := doc.BuildV3Model()
	require.NoError(t, errs)

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy=salmon", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)

	assert.Nil(t, errors)
}

func TestNewValidator_QueryParamPost(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    post:
      parameters:
        - name: fishy
          in: query
          required: true
          schema:
            type: string
      operationId: locateFishy
`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodPost, "https://things.com/a/fishy/on/a/dishy?fishy=cod", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)

	assert.Nil(t, errors)
}

func TestNewValidator_QueryParamPut(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    put:
      parameters:
        - name: fishy
          in: query
          required: true
          schema:
            type: string
      operationId: locateFishy
`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodPut, "https://things.com/a/fishy/on/a/dishy?fishy=cod", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)

	assert.Nil(t, errors)
}

func TestNewValidator_QueryParamDelete(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    delete:
      parameters:
        - name: fishy
          in: query
          required: true
          schema:
            type: string
      operationId: locateFishy
`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodDelete, "https://things.com/a/fishy/on/a/dishy?fishy=cod", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)

	assert.Nil(t, errors)
}

func TestNewValidator_QueryParamOptions(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    options:
      parameters:
        - name: fishy
          in: query
          required: true
          schema:
            type: string
      operationId: locateFishy
`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodOptions, "https://things.com/a/fishy/on/a/dishy?fishy=cod", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)

	assert.Nil(t, errors)
}

func TestNewValidator_QueryParamHead(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    head:
      parameters:
        - name: fishy
          in: query
          required: true
          schema:
            type: string
      operationId: locateFishy
`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodHead, "https://things.com/a/fishy/on/a/dishy?fishy=cod", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)

	assert.Nil(t, errors)
}

func TestNewValidator_QueryParamPatch(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    patch:
      parameters:
        - name: fishy
          in: query
          required: true
          schema:
            type: string
      operationId: locateFishy
`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodPatch, "https://things.com/a/fishy/on/a/dishy?fishy=cod", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)

	assert.Nil(t, errors)
}

func TestNewValidator_QueryParamTrace(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    trace:
      parameters:
        - name: fishy
          in: query
          required: true
          schema:
            type: string
      operationId: locateFishy
`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodTrace, "https://things.com/a/fishy/on/a/dishy?fishy=cod", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)

	assert.Nil(t, errors)
}

func TestNewValidator_QueryParamBadPath(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          schema:
            type: number
      operationId: locateFishy
`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/Not/Found/dishy?fishy=cod", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)
	assert.NotNil(t, errors)
}

func TestMewValidator_QueryParamMultiStringField(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          schema:
            type: string
            enum: [cod, halibut]
        - name: dishy
          in: query
          required: true
          schema:
            type: string
      operationId: locateFishy
`

	doc, err := libopenapi.NewDocument([]byte(spec))
	assert.Nil(t, err)

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy=doc&dishy=halibut", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)
	assert.NotNil(t, errors)
}

func TestMewValidator_QueryParamMultiNumberField(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          schema:
            type: number
            enum: [1, 99]
        - name: dishy
          in: query
          required: true
          schema:
            type: number
      operationId: locateFishy
`

	doc, err := libopenapi.NewDocument([]byte(spec))
	assert.Nil(t, err)

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy=10&dishy=10", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)
	assert.NotNil(t, errors)
}

func TestNewValidator_QueryParamWrongTypeNumber(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          schema:
            type: number
      operationId: locateFishy
`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy=cod", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)

	assert.NotNil(t, errors)
	assert.Equal(t, "Query parameter 'fishy' is not a valid number", errors[0].Message)
}

func TestNewValidator_QueryParamValidTypeNumber(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          schema:
            type: number
      operationId: locateFishy
`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy=123.4", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)

	assert.Nil(t, errors)
}

func TestNewValidator_QueryParamMinimumNumber(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          schema:
            type: number
            minimum: 200
      operationId: locateFishy
`

	doc, err := libopenapi.NewDocument([]byte(spec))
	require.NoError(t, err)
	m, errs := doc.BuildV3Model()
	require.NoError(t, errs)

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy=300.4", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)

	assert.Nil(t, errors)
}

func TestNewValidator_QueryParamMinimumNumber_violation(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          schema:
            type: number
            minimum: 200
      operationId: locateFishy
`

	doc, err := libopenapi.NewDocument([]byte(spec))
	require.NoError(t, err)
	m, errs := doc.BuildV3Model()
	require.NoError(t, errs)

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy=123.4", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)
	assert.Equal(t, 1, len(errors))
	assert.Equal(t, "Query parameter 'fishy' failed to validate", errors[0].Message)
}

func TestNewValidator_QueryParamMaximumNumber(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          schema:
            type: number
            maximum: 200
      operationId: locateFishy
`

	doc, err := libopenapi.NewDocument([]byte(spec))
	require.NoError(t, err)
	m, errs := doc.BuildV3Model()
	require.NoError(t, errs)

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy=123", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)

	assert.Nil(t, errors)
}

func TestNewValidator_QueryParamMaximumNumber_violation(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          schema:
            type: number
            maximum: 200
      operationId: locateFishy
`

	doc, err := libopenapi.NewDocument([]byte(spec))
	require.NoError(t, err)
	m, errs := doc.BuildV3Model()
	require.NoError(t, errs)

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy=1234.5", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)
	assert.Equal(t, 1, len(errors))
	assert.Equal(t, "Query parameter 'fishy' failed to validate", errors[0].Message)
}

func TestNewValidator_QueryParamValidTypeFloat(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          schema:
            type: number
      operationId: locateFishy
`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy=123.223", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)

	assert.Nil(t, errors)
}

func TestNewValidator_QueryParamWrongTypeInteger_StringValue(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          schema:
            type: integer
      operationId: locateFishy
`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy=cod", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)

	assert.NotNil(t, errors)
	assert.Equal(t, "Query parameter 'fishy' is not a valid integer", errors[0].Message)
}

func TestNewValidator_QueryParamWrongTypeInteger_FloatValue(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          schema:
            type: integer
      operationId: locateFishy
`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy=1.2", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)

	assert.NotNil(t, errors)
	assert.Equal(t, "Query parameter 'fishy' is not a valid integer", errors[0].Message)
}

func TestNewValidator_QueryParamValidTypeInteger(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          schema:
            type: integer
      operationId: locateFishy
`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy=123", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)

	assert.Nil(t, errors)
}

func TestNewValidator_QueryParamMinimumInteger(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          schema:
            type: integer
            minimum: 200
      operationId: locateFishy
`

	doc, err := libopenapi.NewDocument([]byte(spec))
	require.NoError(t, err)
	m, errs := doc.BuildV3Model()
	require.NoError(t, errs)

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy=300", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)

	assert.Nil(t, errors)
}

func TestNewValidator_QueryParamMinimumInteger_violation(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          schema:
            type: integer
            minimum: 200
      operationId: locateFishy
`

	doc, err := libopenapi.NewDocument([]byte(spec))
	require.NoError(t, err)
	m, errs := doc.BuildV3Model()
	require.NoError(t, errs)

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy=123", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)
	assert.Equal(t, 1, len(errors))
	assert.Equal(t, "Query parameter 'fishy' failed to validate", errors[0].Message)
}

func TestNewValidator_QueryParamMaximumInteger(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          schema:
            type: integer
            maximum: 200
      operationId: locateFishy
`

	doc, err := libopenapi.NewDocument([]byte(spec))
	require.NoError(t, err)
	m, errs := doc.BuildV3Model()
	require.NoError(t, errs)

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy=123", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)
	assert.Nil(t, errors)
}

func TestNewValidator_QueryParamMaximumInteger_violation(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          schema:
            type: integer
            maximum: 200
      operationId: locateFishy
`

	doc, err := libopenapi.NewDocument([]byte(spec))
	require.NoError(t, err)
	m, errs := doc.BuildV3Model()
	require.NoError(t, errs)

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy=1234", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)
	assert.Equal(t, 1, len(errors))
	assert.Equal(t, "Query parameter 'fishy' failed to validate", errors[0].Message)
}

func TestNewValidator_QueryParamWrongTypeBool(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          schema:
            type: boolean
      operationId: locateFishy
`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy=cod", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)

	assert.NotNil(t, errors)
	assert.Equal(t, "Query parameter 'fishy' is not a valid boolean", errors[0].Message)
}

func TestNewValidator_QueryParamValidTypeBool(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          schema:
            type: boolean
      operationId: locateFishy
`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy=true", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)

	assert.Nil(t, errors)
}

func TestNewValidator_QueryParamInvalidEnumString(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          schema:
            type: string
            enum: [cod, halibut]`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy=cod&fishy=haddock", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)
	assert.Len(t, errors, 1)
	assert.Equal(t, "Query parameter 'fishy' does not match allowed values", errors[0].Message)
	assert.Equal(t, "Instead of 'haddock', use one of the allowed values: 'cod, halibut'", errors[0].HowToFix)
}

func TestNewValidator_QueryParamInvalidEnumInteger(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          schema:
            type: integer
            enum: [1, 99]`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy=22", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)
	assert.Len(t, errors, 1)
	assert.Equal(t, "Query parameter 'fishy' does not match allowed values", errors[0].Message)
	assert.Equal(t, "Instead of '22', use one of the allowed values: '1, 99'", errors[0].HowToFix)
}

func TestNewValidator_QueryParamValidEnumInteger(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          schema:
            type: integer
            enum: [1, 99]`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy=1", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)
	assert.Len(t, errors, 0)
}

func TestNewValidator_QueryParamInvalidEnumNumber(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          schema:
            type: number
            enum: [1.2, 99.8]`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy=22.4", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)
	assert.Len(t, errors, 1)
	assert.Equal(t, "Query parameter 'fishy' does not match allowed values", errors[0].Message)
	assert.Equal(t, "Instead of '22.4', use one of the allowed values: '1.2, 99.8'", errors[0].HowToFix)
}

func TestNewValidator_QueryParamValidEnumNumber(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          schema:
            type: number
            enum: [1.2, 99.8]`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy=1.2", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)
	assert.Len(t, errors, 0)
}

func TestNewValidator_QueryParamValidDateFormat(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          schema:
            type: string
            format: date`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model, config.WithFormatAssertions())

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy=2024-12-25", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)
	assert.Empty(t, errors)
}

func TestNewValidator_QueryParamInvalidDateFormat(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          schema:
            type: string
            format: date`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model, config.WithFormatAssertions())

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy=12/25/2024", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)
	assert.Len(t, errors, 1)
}

func TestNewValidator_QueryParamValidDateTimeFormat(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          schema:
            type: string
            format: date-time`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model, config.WithFormatAssertions())

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy=2024-12-25T13:42:42Z", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)
	assert.Empty(t, errors)
}

func TestNewValidator_QueryParamInvalidDateTimeFormat(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          schema:
            type: string
            format: date-time`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model, config.WithFormatAssertions())

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy=2024-12-25", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)
	assert.Len(t, errors, 1)
}

func TestNewValidator_QueryParamValidTypeArrayString(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          schema:
            type: array
            items:
              type: string
      operationId: locateFishy
`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy=cod&fishy=haddock", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)
	assert.Nil(t, errors)
}

func TestNewValidator_QueryParamInvalidTypeArrayStringEnum(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          schema:
            type: array
            items:
              type: string
              enum: [cod, halibut]
      operationId: locateFishy
`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy=cod&fishy=haddock", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)
	assert.Len(t, errors, 1)
	assert.Equal(t, "Instead of 'haddock', use one of the allowed values: 'cod, halibut'", errors[0].HowToFix)
}

func TestNewValidator_QueryParamArrayStringItemFormat(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          schema:
            type: array
            items:
              type: string
              format: uuid
      operationId: locateFishy
`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model, config.WithFormatAssertions())

	request, _ := http.NewRequest(http.MethodGet,
		"https://things.com/a/fishy/on/a/dishy?fishy=0b6f4a52-3c1e-4d5a-8f7b-9e2d1c0a3b4c&fishy=not-a-uuid", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)
	require.Len(t, errors, 1)
	require.Len(t, errors[0].SchemaValidationErrors, 1)
	assert.Contains(t, errors[0].SchemaValidationErrors[0].Reason, "'not-a-uuid' is not valid uuid")
	assert.Equal(t, "/paths/a~1fishy~1on~1a~1dishy/get/parameters/fishy/schema/items/format",
		errors[0].SchemaValidationErrors[0].KeywordLocation)

	request, _ = http.NewRequest(http.MethodGet,
		"https://things.com/a/fishy/on/a/dishy?fishy=0b6f4a52-3c1e-4d5a-8f7b-9e2d1c0a3b4c&fishy=5b3e9a1e-1d7f-4f4a-9a3e-2c6f0b8d9e11", nil)

	valid, errors = v.ValidateQueryParams(request)
	assert.True(t, valid)
	assert.Empty(t, errors)
}

func TestNewValidator_QueryParamContentArrayIsOneUndecodedItem(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          content:
            application/json:
              schema:
                type: array
                items:
                  type: string
                  format: uuid
      operationId: locateFishy
`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model, config.WithFormatAssertions())

	request, _ := http.NewRequest(http.MethodGet,
		"https://things.com/a/fishy/on/a/dishy?fishy=%5B%220b6f4a52-3c1e-4d5a-8f7b-9e2d1c0a3b4c%22%5D", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid, "a content-wrapped array arrives as one undecoded item, which is not a string item")
	assert.Empty(t, errors)
}

func TestNewValidator_QueryParamInvalidTypeArrayIntegerEnum(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          schema:
            type: array
            items:
              type: integer
              enum: [1, 99]
      operationId: locateFishy
`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy=1&fishy=2", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)
	assert.Len(t, errors, 1)
	assert.Equal(t, "Instead of '2', use one of the allowed values: '1, 99'", errors[0].HowToFix)
}

func TestNewValidator_QueryParamInvalidTypeArrayInteger(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
 /a/fishy/on/a/dishy:
   get:
     parameters:
       - name: fishy
         in: query
         required: true
         schema:
           type: array
           items:
             type: integer
     operationId: locateFishy
`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy=cod&fishy=haddock", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)

	assert.Len(t, errors, 2)
	assert.Equal(t, "Query array parameter 'fishy' is not a valid integer", errors[0].Message)
	assert.Equal(t, "The query parameter (which is an array) 'fishy' is defined as being an integer, "+
		"however the value 'cod' is not a valid integer", errors[0].Reason)
	assert.Equal(t, "Query array parameter 'fishy' is not a valid integer", errors[1].Message)
	assert.Equal(t, "The query parameter (which is an array) 'fishy' is defined as being an integer, "+
		"however the value 'haddock' is not a valid integer", errors[1].Reason)
}

func TestNewValidator_QueryParamInvalidTypeArrayNumberEnum(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          schema:
            type: array
            items:
              type: number
              enum: [1.2, 99.8]
      operationId: locateFishy
`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy=1.2&fishy=2.3", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)
	assert.Len(t, errors, 1)
	assert.Equal(t, "Instead of '2.3', use one of the allowed values: '1.2, 99.8'", errors[0].HowToFix)
}

func TestNewValidator_QueryParamInvalidTypeArrayNumber(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
 /a/fishy/on/a/dishy:
   get:
     parameters:
       - name: fishy
         in: query
         required: true
         schema:
           type: array
           items:
             type: number
     operationId: locateFishy
`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy=cod&fishy=haddock", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)

	assert.Len(t, errors, 2)
	assert.Equal(t, "Query array parameter 'fishy' is not a valid number", errors[0].Message)
	assert.Equal(t, "The query parameter (which is an array) 'fishy' is defined as being a number, "+
		"however the value 'cod' is not a valid number", errors[0].Reason)
	assert.Equal(t, "Query array parameter 'fishy' is not a valid number", errors[1].Message)
	assert.Equal(t, "The query parameter (which is an array) 'fishy' is defined as being a number, "+
		"however the value 'haddock' is not a valid number", errors[1].Reason)
}

func TestNewValidator_QueryParamValidEnumStringType(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
 /a/fishy/on/a/dishy:
   get:
     parameters:
       - name: fishy
         in: query
         required: true
         schema:
           type: array
           items:
             type: string
             enum: [cod, haddock]
     operationId: locateFishy
`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy=cod,haddock", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)

	assert.Len(t, errors, 0)
}

func TestNewValidator_QueryParamValidExplodedType(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
 /a/fishy/on/a/dishy:
   get:
     parameters:
       - name: fishy
         in: query
         required: true
         explode: true
         schema:
           type: array
           items:
             type: string
     operationId: locateFishy
`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy=cod,haddock", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)

	assert.Len(t, errors, 2)
}

func TestNewValidator_QueryParamValidExplodedArray(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
 /a/fishy/on/a/dishy:
   get:
     parameters:
       - name: fishy
         in: query
         required: true
         explode: true
         schema:
           type: array
           items:
             type: number
     operationId: locateFishy`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy=1&fishy=2", nil)
	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)
	assert.Len(t, errors, 0)
}

func TestNewValidator_QueryParamInvalidExplodedArrayAndInvalidType(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
 /a/fishy/on/a/dishy:
   get:
     parameters:
       - name: fishy
         in: query
         required: true
         explode: true
         schema:
           type: array
           items:
             type: number
     operationId: locateFishy`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy=haddock&fishy=cod", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)

	assert.Len(t, errors, 2)
}

func TestNewValidator_QueryParamValidExploded(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
 /a/fishy/on/a/dishy:
   get:
     parameters:
       - name: fishy
         in: query
         required: true
         explode: false
         schema:
           type: array
           items:
             type: string
     operationId: locateFishy`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy=cod,haddock,mackrel", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)

	assert.Len(t, errors, 0)
}

func TestNewValidator_QueryParamInvalidTypeArrayBool(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
 /a/fishy/on/a/dishy:
   get:
     parameters:
       - name: fishy
         in: query
         required: true
         schema:
           type: array
           items:
             type: boolean 
operationId: locateFishy`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy=cod&fishy=haddock", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)

	assert.Len(t, errors, 2)
	assert.Equal(t, "Query array parameter 'fishy' is not a valid boolean", errors[0].Message)
	assert.Equal(t, "The query parameter (which is an array) 'fishy' is defined as being a boolean, "+
		"however the value 'cod' is not a valid true/false value", errors[0].Reason)
	assert.Equal(t, "Query array parameter 'fishy' is not a valid boolean", errors[1].Message)
	assert.Equal(t, "The query parameter (which is an array) 'fishy' is defined as being a boolean, "+
		"however the value 'haddock' is not a valid true/false value", errors[1].Reason)
}

func TestNewValidator_QueryParamInvalidTypeArrayFloat(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
 /a/fishy/on/a/dishy:
   get:
     parameters:
       - name: fishy
         in: query
         required: true
         schema:
           type: array
           items:
             type: number
operationId: locateFishy`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy=12&fishy=12.12&fishy=1234567789.1233456657", nil)
	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)
	assert.Len(t, errors, 0)
}

func TestNewValidator_QueryParamInvalidTypeArrayFloatPipeDelimited(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
 /a/fishy/on/a/dishy:
   get:
     parameters:
       - name: fishy
         in: query
         style: pipeDelimited
         required: true
         schema:
           type: array
           items:
             type: number
operationId: locateFishy`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy=12|12345.2344|22111233444.342452435", nil)
	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)
	assert.Len(t, errors, 0)
}

func TestNewValidator_QueryParamInvalidTypeArrayObjectPipeDelimited(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
 /a/fishy/on/a/dishy:
   get:
     parameters:
       - name: fishy
         in: query
         style: pipeDelimited
         required: true
         schema:
           type: object
           properties:
             ocean:
               type: number
             silver:
               type: number
           required: [ocean, silver]
operationId: locateFishy`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy=ocean|12|silver|12.2345", nil)
	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)
	assert.Len(t, errors, 0)
}

func TestNewValidator_QueryParamValidTypeObject(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          schema:
            type: array
            items:
              type: object
              properties:
                vinegar:
                  type: boolean
                chips:
                  type: number
              required:
                - vinegar
                - chips
      operationId: locateFishy`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy={\"cod\":\"cakes\"}&fishy={\"crab\":\"legs\"}", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)

	assert.Len(t, errors, 2)
	assert.Equal(t, "Query array parameter 'fishy' failed to validate", errors[0].Message)
	assert.Equal(t, "The query parameter (which is an array) 'fishy' is defined as an object, "+
		"however it failed to pass a schema validation", errors[0].Reason)
	assert.Equal(t, "missing properties 'vinegar', 'chips'", errors[0].SchemaValidationErrors[0].Reason)
	assert.Equal(t, "/required", errors[0].SchemaValidationErrors[0].KeywordLocation)
}

func TestNewValidator_QueryParamValidTypeObjectPropType_Invalid(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          content:
            application/json:
              schema:
                type: object
                properties:
                  vinegar:
                    type: boolean
                  chips:
                    type: number
                  required:
                    - vinegar
                    - chips
      operationId: locateFishy`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy={\"vinegar\":\"cakes\",\"chips\":\"hello\"}&fishy={\"vinegar\":true,\"chips\":123.223}", nil)
	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)
	assert.Len(t, errors, 1)
	assert.Len(t, errors[0].SchemaValidationErrors, 2)
}

func TestNewValidator_QueryParamValidTypeObjectPropTypeFloat(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          content:
            application/json:
              schema:
                type: object
                properties:
                  vinegar:
                    type: boolean
                  chips:
                    type: number
              required:
                - vinegar
                - chips
      operationId: locateFishy`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy={\"vinegar\":true,\"chips\":12}&fishy={\"vinegar\":true,\"chips\":123.333}", nil)
	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)
	assert.Len(t, errors, 0)
}

func TestNewValidator_QueryParamInvalidTypeObjectArrayPropType_Ref(t *testing.T) {
	spec := `openapi: 3.1.0
components:
  parameters:
    something:
      name: somethingElse
      in: query
      content:
        application/json:
          schema:
            type: array
            items:
              type: object
              properties:
                vinegar:
                  type: boolean
                chips:
                  type: number
              required:
                - vinegar
                - chips
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          content:
            $ref: "#/components/parameters/something/content"
      operationId: locateFishy
`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy={\"vinegar\":\"cakes\",\"chips\":\"hello\"}&fishy={\"vinegar\":true,\"chips\":123}", nil)
	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)
	assert.Len(t, errors, 1)
	assert.Len(t, errors[0].SchemaValidationErrors, 2)
}

func TestNewValidator_QueryParamValidTypeObjectArrayPropType_Ref(t *testing.T) {
	spec := `openapi: 3.1.0
components:
  parameters:
    something:
      name: somethingElse
      in: query
      content:
        application/json:
          schema:
            type: array
            items:
              type: object
              properties:
                vinegar:
                  type: boolean
                chips:
                  type: number
              required:
                - vinegar
                - chips
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          content:
            $ref: "#/components/parameters/something/content"
      operationId: locateFishy
`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy={\"vinegar\":false,\"chips\":999}&fishy={\"vinegar\":true,\"chips\":123}", nil)
	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)
	assert.Len(t, errors, 0)
}

func TestNewValidator_QueryParamValidTypeObjectPropType_Ref(t *testing.T) {
	spec := `openapi: 3.1.0
components:
  parameters:
    fishy:
      name: fishy
      in: query
      schema:
        type: object
        properties:
          vinegar:
            type: boolean
          chips:
            type: number
        required:
          - vinegar
          - chips
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - $ref: "#/components/parameters/fishy"
      operationId: locateFishy
`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?vinegar=true&chips=12", nil)
	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)
	assert.Len(t, errors, 0)
}

func TestNewValidator_QueryParamValidTypeObjectPropType_RefInvalid(t *testing.T) {
	spec := `openapi: 3.1.0
components:
  parameters:
    fishy:
      name: fishy
      in: query
      schema:
        type: object
        properties:
          vinegar:
            type: boolean
          chips:
            type: number
        required:
          - vinegar
          - chips
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - $ref: "#/components/parameters/fishy"
      operationId: locateFishy
`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?vinegar=true&chips=false", nil)
	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)
	assert.Len(t, errors, 1)
	assert.Equal(t, "got boolean, want number", errors[0].SchemaValidationErrors[0].Reason)
}

func TestNewValidator_QueryParamValidTypeObjectPropType_RefViaContentWrapped(t *testing.T) {
	spec := `openapi: 3.1.0
components:
  parameters:
    fishy:
      name: fishy
      in: query
      content:
        application/json:
          schema:
            type: object
            properties:
              vinegar:
                type: boolean
              chips:
                type: number
            required:
              - vinegar
              - chips
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - $ref: "#/components/parameters/fishy"
      operationId: locateFishy
`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy={\"vinegar\":false,\"chips\":999}", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)

	assert.Len(t, errors, 0)
}

func TestNewValidator_QueryParamValidTypeObjectPropType_RefViaContentWrappedInvalid(t *testing.T) {
	spec := `openapi: 3.1.0
components:
  parameters:
    fishy:
      name: fishy
      in: query
      content:
        application/json:
          schema:
            type: object
            properties:
              vinegar:
                type: boolean
              chips:
                type: number
            required:
              - vinegar
              - chips
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - $ref: "#/components/parameters/fishy"
      operationId: locateFishy
`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy={\"vinegar\":false,\"chips\":\"I am invalid\"}", nil)
	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)
	assert.Len(t, errors, 1)
	assert.Equal(t, "got string, want number", errors[0].SchemaValidationErrors[0].Reason)
}

func TestNewValidator_QueryParamValidTypeObjectPropType_JSONInvalid(t *testing.T) {
	spec := `openapi: 3.1.0
components:
  parameters:
    fishy:
      name: fishy
      in: query
      content:
        application/json:
          schema:
            type: object
            properties:
              vinegar:
                type: boolean
              chips:
                type: number
            required:
              - vinegar
              - chips
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - $ref: "#/components/parameters/fishy"
      operationId: locateFishy
`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy=I am not json", nil)
	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)
	assert.Len(t, errors, 1)
	assert.Equal(t, "Query parameter 'fishy' is not valid JSON", errors[0].Message)
}

func TestNewValidator_QueryParamInvalidTypeObjectPropType_Ref(t *testing.T) {
	spec := `openapi: 3.1.0
components:
  schema_validation:
    chippy:
      type: object
      properties:
        vinegar:
          type: boolean
        chips:
          type: number
      required:
        - vinegar
        - chips
  parameters:
    fishy:
      name: fishy
      in: query
      content:
        application/json:
          schema:
            $ref: "#/components/schema_validation/chippy"
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - $ref: "#/components/parameters/fishy"
      operationId: locateFishy`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()
	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://things.com/a/fishy/on/a/dishy?fishy={\"vinegar\":1234,\"chips\":false}", nil)
	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)
	assert.Len(t, errors, 1)
	assert.Len(t, errors[0].SchemaValidationErrors, 2)
}

func TestNewValidator_QueryParamValidateStyle_AllowReserved(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
 /a/fishy/on/a/dishy:
   get:
     parameters:
       - name: fishy
         in: query
         required: true
         explode: true
         schema:
           type: array
           items:
             type: string
     operationId: locateFishy`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet,
		"https://things.com/a/fishy/on/a/dishy?fishy=$$oh", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)

	assert.Len(t, errors, 1)
	assert.Equal(t, "parameter values need to URL Encoded to ensure "+
		"reserved values are correctly encoded, for example: '%24%24oh'", errors[0].HowToFix)
}

func TestNewValidator_QueryParamAllowReserved_PercentEncodedValueAccepted(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
 /a/fishy/on/a/dishy:
   get:
     parameters:
       - name: fishy
         in: query
         required: true
         explode: true
         schema:
           type: array
           items:
             type: string
     operationId: locateFishy`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	// '%24%24oh' is the encoding the reserved-values error's HowToFix suggests for '$$oh'
	request, _ := http.NewRequest(http.MethodGet,
		"https://things.com/a/fishy/on/a/dishy?fishy=%24%24oh", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)
	assert.Len(t, errors, 0)
}

func TestNewValidator_QueryParamAllowReserved_DeepObjectPercentEncodedComma(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
 /a/fishy/on/a/dishy:
   get:
     parameters:
       - name: filter
         in: query
         required: true
         style: deepObject
         explode: true
         schema:
           type: object
           properties:
             dateRange:
               type: string
     operationId: locateFishy`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	// %2C is how a compliant client sends a comma when allowReserved is false
	request, _ := http.NewRequest(http.MethodGet,
		"https://things.com/a/fishy/on/a/dishy?filter[dateRange]=2026-05-17%2C2026-07-17", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)
	assert.Len(t, errors, 0)
}

func TestNewValidator_QueryParamAllowReserved_DeepObjectRawCommaRejected(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
 /a/fishy/on/a/dishy:
   get:
     parameters:
       - name: filter
         in: query
         required: true
         style: deepObject
         explode: true
         schema:
           type: object
           properties:
             dateRange:
               type: string
     operationId: locateFishy`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	// a literal comma violates allowReserved: false; the raw '[' ']' in the key must not be flagged
	request, _ := http.NewRequest(http.MethodGet,
		"https://things.com/a/fishy/on/a/dishy?filter[dateRange]=2026-05-17,2026-07-17", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)
	require.Len(t, errors, 1)
	assert.Equal(t, "Query parameter 'filter' value contains reserved values", errors[0].Message)
}

func TestNewValidator_QueryParamValidateStyle_ValidObjectArrayNoExplode(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
 /a/fishy/on/a/dishy:
   get:
     parameters:
       - name: fishy
         in: query
         required: true
         schema:
           type: array
           items:
             type: string
     operationId: locateFishy`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet,
		"https://things.com/a/fishy/on/a/dishy?fishy=cod,haddock,mackrel", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)

	assert.Len(t, errors, 0)
}

func TestNewValidator_QueryParamValidateStyle_InValidObjectArrayNoExplode(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
 /a/fishy/on/a/dishy:
   get:
     parameters:
       - name: fishy
         in: query
         required: true
         explode: true
         allowReserved: true
         schema:
           type: array
           items:
             type: string
     operationId: locateFishy`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet,
		"https://things.com/a/fishy/on/a/dishy?fishy=cod,haddock,mackrel", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)

	assert.Len(t, errors, 1)
	assert.Equal(t, "Query parameter 'fishy' is not exploded correctly", errors[0].Message)
}

func TestNewValidator_QueryParamValidateStyle_SpaceDelimitedIncorrectlyExploded(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
 /a/fishy/on/a/dishy:
   get:
     parameters:
       - name: fishy
         in: query
         required: true
         style: spaceDelimited
         schema:
           type: array
           items:
             type: string
     operationId: locateFishy`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet,
		"https://things.com/a/fishy/on/a/dishy?fishy=cod&fishy=haddock&fishy=mackrel", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)

	assert.Len(t, errors, 1)
	assert.Equal(t, "Query parameter 'fishy' delimited incorrectly", errors[0].Message)
}

func TestNewValidator_QueryParamValidateStyle_PipeDelimitedObjectValidExplode(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
 /a/fishy/on/a/dishy:
   get:
     parameters:
       - name: fishy
         in: query
         required: true
         style: pipeDelimited
         schema:
           type: array
           items:
             type: string
     operationId: locateFishy`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet,
		"https://things.com/a/fishy/on/a/dishy?fishy=cod|haddock|mackrel", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)
	assert.Len(t, errors, 0)
}

func TestNewValidator_QueryParamValidateStyle_PipeDelimitedObjectInvalidExplode(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
 /a/fishy/on/a/dishy:
   get:
     parameters:
       - name: fishy
         in: query
         required: true
         style: pipeDelimited
         schema:
           type: array
           items:
             type: string
     operationId: locateFishy`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet,
		"https://things.com/a/fishy/on/a/dishy?fishy=cod|haddock|mackrel&fishy=breaded|cooked|fried", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)
	assert.Len(t, errors, 1)
}

func TestNewValidator_QueryParamValidateStyle_PipeDelimitedObjectValid(t *testing.T) {
	spec := `
openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: plate
          in: query
          required: true
          style: pipeDelimited
          schema:
            type: array
            items:
              type: string
        - name: fishy
          in: query
          required: true
          style: pipeDelimited
          schema:
            type: array
            items:
              type: string
      operationId: locateFishy`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet,
		"https://things.com/a/fishy/on/a/dishy?fishy=cod|haddock|mackrel&plate=flat|round", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)

	assert.Len(t, errors, 0)
}

func TestNewValidator_QueryParamValidateStyle_PipeDelimitedObjectDecode(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          style: pipeDelimited
          schema:
            type: object
            properties:
              fish:
                type: string
                enum:
                  - salmon
                  - tuna
                  - cod
              dish:
                type: string
                enum:
                 - salad
                 - soup
                 - stew
            required:
              - fish
              - dish
      operationId: locateFishy`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet,
		"https://things.com/a/fishy/on/a/dishy?fishy=fish|salmon|dish|stew", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)

	assert.Len(t, errors, 0)
}

func TestNewValidator_QueryParamValidateStyle_PipeDelimitedObjectDecodeInvalid(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          style: pipeDelimited
          schema:
            type: object
            properties:
              fish:
                type: string
                enum:
                  - salmon
                  - tuna
                  - cod
              dish:
                type: string
                enum:
                 - salad
                 - soup
                 - stew
            required:
              - fish
              - dish
      operationId: locateFishy`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet,
		"https://things.com/a/fishy/on/a/dishy?fishy=fish|salmon|dish|cakes", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)

	assert.Len(t, errors, 1)
	assert.Equal(t, "value must be one of 'salad', 'soup', 'stew'", errors[0].SchemaValidationErrors[0].Reason)
}

func TestNewValidator_QueryParamValidateStyle_SpaceDelimitedObjectDecode(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          style: spaceDelimited
          schema:
            type: object
            properties:
              fish:
                type: string
                enum:
                  - salmon
                  - tuna
                  - cod
              dish:
                type: string
                enum:
                 - salad
                 - soup
                 - stew
            required:
              - fish
              - dish
      operationId: locateFishy`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet,
		"https://things.com/a/fishy/on/a/dishy?fishy=fish%20salmon%20dish%20stew", nil) // dumb, don't do this.

	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)

	assert.Len(t, errors, 0)
}

func TestNewValidator_QueryParamValidateStyle_SpaceDelimitedObjectDecodeInvalid(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          style: spaceDelimited
          schema:
            type: object
            properties:
              fish:
                type: string
                enum:
                  - salmon
                  - tuna
                  - cod
              dish:
                type: string
                enum:
                 - salad
                 - soup
                 - stew
            required:
              - fish
              - dish
      operationId: locateFishy`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet,
		"https://things.com/a/fishy/on/a/dishy?fishy=fish%20salmon%20dish%20coffee", nil) // dumb, don't do this.
	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)
	assert.Len(t, errors, 1)
	assert.Equal(t, "value must be one of 'salad', 'soup', 'stew'", errors[0].SchemaValidationErrors[0].Reason)
}

func TestNewValidator_QueryParamValidateStyle_PipeDelimitedObjectInvalidMultiple(t *testing.T) {
	spec := `
openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: plate
          in: query
          required: true
          style: pipeDelimited
          schema:
            type: array
            items:
              type: string
        - name: fishy
          in: query
          required: true
          style: pipeDelimited
          schema:
            type: array
            items:
              type: string
      operationId: locateFishy`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet,
		"https://things.com/a/fishy/on/a/dishy?fishy=cod|haddock|mackrel&plate=flat,round", nil)
	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)
	assert.Len(t, errors, 0)
}

func TestNewValidator_QueryParamValidateStyle_DeepObjectMultiValuesNoSchema(t *testing.T) {
	spec := `---
openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          style: deepObject
          schema:
            type: object
      operationId: locateFishy`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet,
		"https://things.com/a/fishy/on/a/dishy?fishy[ocean]=atlantic&fishy[salt]=12", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)

	assert.Len(t, errors, 0)
}

func TestNewValidator_QueryParamValidateStyle_DeepObjectMultiValuesInvalid(t *testing.T) {
	spec := `---
openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          style: deepObject
          schema:
            type: object
      operationId: locateFishy`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet,
		"https://things.com/a/fishy/on/a/dishy?fishy=atlantic&fishy=12", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)

	assert.Len(t, errors, 2)
	assert.Equal(t, "The query parameter 'fishy' has the 'deepObject' style defined, "+
		"There are multiple values (2) supplied, instead of a single value", errors[0].Reason)
}

func TestNewValidator_QueryParamValidateStyle_FormEncoding(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          schema:
            type: object
            properties:
              ocean:
                type: string
              fins:
                type: number
            required: [ocean, fins]
        - name: dishy
          in: query
          required: [hot, salty]
          schema:
            type: object
            properties:
              hot:
                type: boolean
              salty:
                type: boolean
      operationId: locateFishy`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet,
		"https://things.com/a/fishy/on/a/dishy?fishy=ocean,atlantic,fins,4&dishy=hot,true,salty,true", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)

	assert.Len(t, errors, 0)
}

func TestNewValidator_QueryParamValidateStyle_FormEncodingInvalid(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          schema:
            type: object
            properties:
              ocean:
                type: string
              fins:
                type: number
            required: [ocean, fins]
        - name: dishy
          in: query
          schema:
            required: [hot, salty]
            type: object
            properties:
              hot:
                type: boolean
              salty:
                type: boolean
      operationId: locateFishy`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet,
		"https://things.com/a/fishy/on/a/dishy?fishy=ocean,atlantic,fins,4&dishy=hot,no,salty,why", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)

	assert.Len(t, errors, 1)
	assert.Equal(t, "got string, want boolean", errors[0].SchemaValidationErrors[0].Reason)
	assert.Equal(t, "got string, want boolean", errors[0].SchemaValidationErrors[1].Reason)
}

func TestNewValidator_QueryParamValidateStyle_FormEncodingArray(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          schema:
            type: array
            items:
              type: number
        - name: dishy
          in: query
          required: true
          schema:
            type: array
            items:
              type: string
      operationId: locateFishy
`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet,
		"https://things.com/a/fishy/on/a/dishy?fishy=1,2,3&dishy=a,little,plate", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)

	assert.Len(t, errors, 0)
}

func TestNewValidator_QueryParamValidateStyle_FormEncodingArrayExplode(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          explode: true
          required: true
          schema:
            type: array
            items:
              type: number
        - name: dishy
          in: query
          explode: true
          required: true
          schema:
            type: array
            items:
              type: string
      operationId: locateFishy
`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet,
		"https://things.com/a/fishy/on/a/dishy?fishy=1&fishy=2&fishy=3&dishy=a&dishy=little&dishy=dish", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)

	assert.Len(t, errors, 0)
}

func TestNewValidator_QueryParamValidateStyle_FormEncodingArrayExplodeInvalid(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          explode: true
          required: true
          schema:
            type: array
            items:
              type: number
        - name: dishy
          in: query
          explode: true
          required: true
          schema:
            type: array
            items:
              type: string
      operationId: locateFishy
`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet,
		"https://things.com/a/fishy/on/a/dishy?fishy=1,2,3&dishy=little,dishy", nil)
	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)
	assert.Len(t, errors, 4)
	assert.Equal(t, "The query parameter 'fishy' has a default or 'form' encoding defined, however the "+
		"value '1,2,3' is encoded as an object or an array using commas. "+
		"The contract defines the explode value to set to 'true'", errors[0].Reason)
}

func TestNewValidator_QueryParamValidateStyle_PipeDelimitedValid(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          style: pipeDelimited  
          schema:
            type: array
            items:
              type: number
        - name: dishy
          in: query
          style: pipeDelimited
          required: true
          schema:
            type: array
            items:
              type: string
      operationId: locateFishy
`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet,
		"https://things.com/a/fishy/on/a/dishy?fishy=1|2|3&dishy=little|dishy", nil)
	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)
	assert.Len(t, errors, 0)
}

func TestNewValidator_QueryParamValidateStyle_SpaceDelimitedValid(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          style: spaceDelimited  
          schema:
            type: array
            items:
              type: number
        - name: dishy
          in: query
          style: spaceDelimited
          required: true
          schema:
            type: array
            items:
              type: string
      operationId: locateFishy
`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet,
		"https://things.com/a/fishy/on/a/dishy?fishy=1%202%203&dishy=little%20dishy", nil)
	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)
	assert.Len(t, errors, 0)
}

func TestNewValidator_QueryParamValidateStyle_SpaceDelimitedInvalidSchema(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          style: spaceDelimited  
          schema:
            type: array
            items:
              type: number
        - name: dishy
          in: query
          style: spaceDelimited
          required: true
          schema:
            type: array
            items:
              type: string
      operationId: locateFishy
`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet,
		"https://things.com/a/fishy/on/a/dishy?fishy=1|%202%203&dishy=little%20dishy", nil)
	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)
	assert.Len(t, errors, 1)
	assert.Equal(t, "Convert the value '1|' into a number", errors[0].HowToFix)
}

func TestNewValidator_QueryParamValidateStyle_DeepObjectMultiValuesFailedSchema(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          style: deepObject
          schema:
            type: object
            properties:
              ocean:
                type: string
              salt:
                type: boolean
            required: [ocean, salt]
      operationId: locateFishy`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet,
		"https://things.com/a/fishy/on/a/dishy?fishy[ocean]=atlantic&fishy[salt]=12", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)

	assert.Len(t, errors, 1)
	assert.Equal(t, "got number, want boolean", errors[0].SchemaValidationErrors[0].Reason)
}

func TestNewValidator_QueryParamSetPath(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          style: deepObject
          schema:
            type: object
            properties:
              ocean:
                type: string
              salt:
                type: boolean
            required: [ocean, salt]
      operationId: locateFishy`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet,
		"https://things.com/a/fishy/on/a/dishy?fishy[ocean]=atlantic&fishy[salt]=12", nil)

	// preset the path
	path, _, pv := paths.FindPath(request, &m.Model, &config.ValidationOptions{RegexCache: &sync.Map{}})

	valid, errors := v.ValidateQueryParamsWithPathItem(request, path, pv)
	assert.False(t, valid)

	assert.Len(t, errors, 1)
	assert.Equal(t, "got number, want boolean", errors[0].SchemaValidationErrors[0].Reason)
}

func TestNewValidator_QueryParamSetPath_notfound(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          style: deepObject
          schema:
            type: object
            properties:
              ocean:
                type: string
              salt:
                type: boolean
            required: [ocean, salt]
      operationId: locateFishy`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet,
		"https://things.com/a/beef/on/a/dishy?fishy[ocean]=atlantic&fishy[salt]=12", nil)

	// preset the path
	path, _, pv := paths.FindPath(request, &m.Model, nil)

	valid, errors := v.ValidateQueryParamsWithPathItem(request, path, pv)
	assert.False(t, valid)

	assert.Len(t, errors, 1)
	assert.Equal(t, "GET Path '/a/beef/on/a/dishy' not found", errors[0].Message)
}

func TestNewValidator_QueryParamValidateStyle_DeepObjectMultiValuesFailedMultipleSchemas(t *testing.T) {
	spec := `---
openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          style: deepObject
          schema:
            type: object
            properties:
              ocean:
                type: string
              salt:
                type: boolean
            required:
              - ocean
              - salt
        - name: dishy
          in: query
          required: true
          style: deepObject
          schema:
            type: object
            properties:
              size:
                type: string
              numCracks:
                type: number
            required:
              - size
              - numCracks
        - name: cake
          in: query
          required: true
          style: deepObject
          schema:
            type: object
            properties:
              message:
                type: string
              numCandles:
                type: number
            required:
              - message
              - numCandles
      operationId: locateFishy`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet,
		"https://things.com/a/fishy/on/a/dishy?fishy[ocean]=atlantic&fishy[salt]=12"+
			"&dishy[size]=big&dishy[numCracks]=false"+
			"&cake[message]=happy%20birthday&cake[numCandles]=false", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)

	assert.Len(t, errors, 3)
	assert.Equal(t, "got number, want boolean", errors[0].SchemaValidationErrors[0].Reason)
	assert.Equal(t, "got boolean, want number", errors[1].SchemaValidationErrors[0].Reason)
	assert.Equal(t, "got boolean, want number", errors[2].SchemaValidationErrors[0].Reason)
}

func TestNewValidator_ValidateEncodedObjectIsCorrect(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          style: deepObject
          schema:
            type: object
            properties:
              ocean:
                type: string
              salt:
                type: boolean
            required: [ocean, salt]
      operationId: locateFishy`

	doc, _ := libopenapi.NewDocument([]byte(spec))
	m, _ := doc.BuildV3Model()

	sch := m.Model.Paths.PathItems.GetOrZero("/a/fishy/on/a/dishy").Get.Parameters[0].Schema

	s := sch.Schema()

	// this is not compatible.
	rawObject := map[int]int{
		1: 2,
	}

	errs := ValidateParameterSchema(s, rawObject, "cake", "burger", "lemons",
		"pizza", "rice", "herbs", nil)

	assert.Len(t, errs, 1)
	assert.Equal(t, "lemons 'pizza' is defined as an object, "+
		"however it failed to be decoded as an object", errs[0].Reason)
}

// https://github.com/pb33f/wiretap/issues/82
func TestNewValidator_QueryParamValidateStyle_DeepObjectAdditionalPropertiesArray(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /anything/queryParams/deepObject/map:
    get:
      operationId: deepObjectQueryParamsMap
      parameters:
        - name: mapArrParam
          in: query
          style: deepObject
          schema:
            type: object
            additionalProperties:
              type: array
              items:
                type: string
            example: { "test": ["test", "test2"], "test2": ["test3", "test4"] }
      responses:
        "200":
          description: OK`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet,
		"https://things.com/anything/queryParams/deepObject/map?mapArrParam[test2]=test3&mapArrParam[test2]=test4&mapArrParam[test]=test&mapArrParam[test]=test2", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)

	assert.Len(t, errors, 0)
}

// https://github.com/pb33f/wiretap/issues/82
func TestNewValidator_QueryParamValidateStyle_DeepObjectAdditionalPropertiesArrayTop(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /anything/queryParams/deepObject/map:
    get:
      operationId: deepObjectQueryParamsMap
      parameters:
        - name: mapArrParam
          in: query
          style: deepObject
          schema:
            type: array
            items:
              type: string
            example: { "test": ["test", "test2"], "test2": ["test3", "test4"] }
      responses:
        "200":
          description: OK`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet,
		"https://things.com/anything/queryParams/deepObject/map?mapArrParam[test2]=test3&mapArrParam[test2]=test4&mapArrParam[test]=test&mapArrParam[test]=test2", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)

	assert.Len(t, errors, 0)
}

// https://github.com/pb33f/wiretap/issues/82
func TestNewValidator_QueryParamValidateStyle_DeepObjectAdditionalPropertiesArrayNumericStrings(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /anything/queryParams/deepObject/map:
    get:
      operationId: deepObjectQueryParamsMap
      parameters:
        - name: mapArrParam
          in: query
          style: deepObject
          schema:
            type: object
            additionalProperties:
              type: array
              items:
                type: string
            example: { "test": ["test", "test2"], "test2": ["test3", "test4"] }
      responses:
        "200":
          description: OK`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, _ := doc.BuildV3Model()

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet,
		"https://things.com/anything/queryParams/deepObject/map?mapArrParam[test2]=23&mapArrParam[test2]=test4&mapArrParam[test]=test&mapArrParam[test]=test2", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)
	assert.Len(t, errors, 0)
}

// https://github.com/pb33f/wiretap/issues/83
func TestNewValidator_QueryParamValidateStyle_BadSchemaDeepObject(t *testing.T) {
	spec := `openapi: 3.1.0
info:
  title: Test
  version: 0.1.0
security:
  - apiKeyAuth: []
paths:
  /anything/queryParams/deepObject/obj:
    get:
      operationId: deepObjectQueryParamsObject
      parameters:
        - name: objParam
          in: query
          style: deepObject
          schema:
            $ref: "components.yaml#/components/schemas/simpleObject"
          required: true
      responses:
        "200":
          description: OK
components:
  securitySchemes:
    apiKeyAuth:
      type: apiKey
      in: header
      name: Authorization
      description: Authenticate using an API Key generated via our platform.`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, err := doc.BuildV3Model()
	assert.Error(t, err) // path build will fail because of missing schema.

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet,
		"http://localhost:9090/anything/queryParams/deepObject/obj?objParam=blahdedahdedah", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)
	assert.Len(t, errors, 0)
}

// https://github.com/pb33f/wiretap/issues/83
func TestNewValidator_QueryParamValidateStyle_BadSchemaDeepObject_Inline(t *testing.T) {
	spec := `openapi: 3.1.0
info:
  title: Test
  version: 0.1.0
security:
  - apiKeyAuth: []
paths:
  /anything/queryParams/deepObject/obj:
    get:
      operationId: deepObjectQueryParamsObject
      parameters:
        - name: objParam
          in: query
          style: deepObject
          schema:
            type: object
            properties:
              cake:
                type: string
          required: true
      responses:
        "200":
          description: OK
components:
  securitySchemes:
    apiKeyAuth:
      type: apiKey
      in: header
      name: Authorization
      description: Authenticate using an API Key generated via our platform.`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, err := doc.BuildV3Model()
	assert.NoError(t, err)

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet,
		"http://localhost:9090/anything/queryParams/deepObject/obj?objParam=blahdedahdedah", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)
	assert.Len(t, errors, 1)
	assert.Equal(t, "The query parameter 'objParam' is defined as an object,"+
		" however it failed to pass a schema validation", errors[0].Reason)
}

// https://github.com/pb33f/libopenapi-validator/issues/83
func TestNewValidator_QueryParamValidateStyle_NestedDeepObject(t *testing.T) {
	spec := `openapi: 3.1.0
info:
  title: Test
  version: 1.0.0
paths:
  /path:
    get:
      parameters:
        - name: obj
          in: query
          style: deepObject
          schema:
            type: object
            properties:
              root:
                type: string
              nested:
                type: object
                properties:
                  child:
                    type: string
          required: true
      responses:
        "200":
          description: OK`

	doc, _ := libopenapi.NewDocument([]byte(spec))
	m, err := doc.BuildV3Model()
	require.NoError(t, err)

	v := NewParameterValidator(&m.Model)
	request, _ := http.NewRequest(http.MethodGet,
		"https://things.com/path?obj[root]=test1&obj[nested][child]=test2", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)
	assert.Len(t, errors, 0)
}

func TestNewValidator_QueryParamValidateStyle_NestedDeepObjectInvalidLeafType(t *testing.T) {
	spec := `openapi: 3.1.0
info:
  title: Test
  version: 1.0.0
paths:
  /path:
    get:
      parameters:
        - name: obj
          in: query
          style: deepObject
          schema:
            type: object
            properties:
              nested:
                type: object
                properties:
                  child:
                    type: boolean
          required: true
      responses:
        "200":
          description: OK`

	doc, _ := libopenapi.NewDocument([]byte(spec))
	m, err := doc.BuildV3Model()
	require.NoError(t, err)

	v := NewParameterValidator(&m.Model)
	request, _ := http.NewRequest(http.MethodGet,
		"https://things.com/path?obj[nested][child]=not-a-bool", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)
	require.Len(t, errors, 1)
	require.NotEmpty(t, errors[0].SchemaValidationErrors)
	assert.Equal(t, "got string, want boolean", errors[0].SchemaValidationErrors[0].Reason)
	assert.Equal(t, "$.nested.child", errors[0].SchemaValidationErrors[0].FieldPath)
}

func TestNewValidator_QueryParamValidateStyle_NestedDeepObjectRequiredLeaf(t *testing.T) {
	spec := `openapi: 3.1.0
info:
  title: Test
  version: 1.0.0
paths:
  /path:
    get:
      parameters:
        - name: obj
          in: query
          style: deepObject
          schema:
            type: object
            required: [nested]
            properties:
              nested:
                type: object
                required: [child]
                properties:
                  child:
                    type: string
                  other:
                    type: string
          required: true
      responses:
        "200":
          description: OK`

	doc, _ := libopenapi.NewDocument([]byte(spec))
	m, err := doc.BuildV3Model()
	require.NoError(t, err)

	v := NewParameterValidator(&m.Model)
	request, _ := http.NewRequest(http.MethodGet,
		"https://things.com/path?obj[nested][other]=value", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)
	require.Len(t, errors, 1)
	require.NotEmpty(t, errors[0].SchemaValidationErrors)
	assert.Contains(t, errors[0].SchemaValidationErrors[0].Reason, "missing")
}

func TestNewValidator_QueryParamValidateStyle_NestedDeepObjectArray(t *testing.T) {
	spec := `openapi: 3.1.0
info:
  title: Test
  version: 1.0.0
paths:
  /path:
    get:
      parameters:
        - name: obj
          in: query
          style: deepObject
          schema:
            type: object
            properties:
              nested:
                type: object
                properties:
                  tags:
                    type: array
                    items:
                      type: string
          required: true
      responses:
        "200":
          description: OK`

	doc, _ := libopenapi.NewDocument([]byte(spec))
	m, err := doc.BuildV3Model()
	require.NoError(t, err)

	v := NewParameterValidator(&m.Model)
	request, _ := http.NewRequest(http.MethodGet,
		"https://things.com/path?obj[nested][tags]=123&obj[nested][tags]=456", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)
	assert.Len(t, errors, 0)
}

func TestNewValidator_QueryParamValidateStyle_NestedDeepObjectAdditionalPropertiesArray(t *testing.T) {
	spec := `openapi: 3.1.0
info:
  title: Test
  version: 1.0.0
paths:
  /path:
    get:
      parameters:
        - name: obj
          in: query
          style: deepObject
          schema:
            type: object
            properties:
              filters:
                type: object
                additionalProperties:
                  type: array
                  items:
                    type: string
          required: true
      responses:
        "200":
          description: OK`

	doc, _ := libopenapi.NewDocument([]byte(spec))
	m, err := doc.BuildV3Model()
	require.NoError(t, err)

	v := NewParameterValidator(&m.Model)
	request, _ := http.NewRequest(http.MethodGet,
		"https://things.com/path?obj[filters][tag]=123&obj[filters][tag]=456", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)
	assert.Len(t, errors, 0)
}

func TestNewValidator_QueryParamValidateStyle_NestedDeepObjectPathConflict(t *testing.T) {
	spec := `openapi: 3.1.0
info:
  title: Test
  version: 1.0.0
paths:
  /path:
    get:
      parameters:
        - name: obj
          in: query
          style: deepObject
          schema:
            type: object
            properties:
              nested:
                type: object
                properties:
                  child:
                    type: string
          required: true
      responses:
        "200":
          description: OK`

	doc, _ := libopenapi.NewDocument([]byte(spec))
	m, err := doc.BuildV3Model()
	require.NoError(t, err)

	v := NewParameterValidator(&m.Model)
	request, _ := http.NewRequest(http.MethodGet,
		"https://things.com/path?obj[nested]=bad&obj[nested][child]=ok", nil)

	valid, validationErrors := v.ValidateQueryParams(request)
	assert.False(t, valid)
	require.NotEmpty(t, validationErrors)
	assert.Contains(t, validationErrors[0].Reason, "property path 'nested'")
	assert.Contains(t, validationErrors[0].Reason, "'nested.child'")
}

func TestNewValidator_ValidateRawMap(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /a/fishy/on/a/dishy:
    get:
      parameters:
        - name: fishy
          in: query
          required: true
          style: deepObject
          schema:
            type: object
            properties:
              ocean:
                type: string
              salt:
                type: boolean
            required: [ocean, salt]
      operationId: locateFishy`

	doc, _ := libopenapi.NewDocument([]byte(spec))
	m, _ := doc.BuildV3Model()

	sch := m.Model.Paths.PathItems.GetOrZero("/a/fishy/on/a/dishy").Get.Parameters[0].Schema

	s := sch.Schema()

	// this is not compatible.
	rawObject := map[int]int{
		1: 2,
	}

	errs := ValidateParameterSchema(s, rawObject, "cake", "burger", "lemons",
		"pizza", "rice", "herbs", nil)

	assert.Len(t, errs, 1)
	assert.Equal(t, "lemons 'pizza' is defined as an object, "+
		"however it failed to be decoded as an object", errs[0].Reason)
}

// https://github.com/pb33f/wiretap/issues/83
func TestNewValidator_QueryParamValidateStyle_EmptyDeepObject(t *testing.T) {
	spec := `openapi: 3.1.0
info:
  title: Test
  version: 0.1.0
security:
  - apiKeyAuth: []
paths:
  /anything/queryParams/deepObject/obj:
    get:
      operationId: deepObjectQueryParamsObject
      parameters:
        - name: objParam
          in: query
          style: deepObject
          schema:
            type: object
            properties:
              cake:
                type: string
          required: true
      responses:
        "200":
          description: OK
components:
  securitySchemes:
    apiKeyAuth:
      type: apiKey
      in: header
      name: Authorization
      description: Authenticate using an API Key generated via our platform.`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, err := doc.BuildV3Model()
	assert.NoError(t, err)

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet,
		"http://localhost:9090/anything/queryParams/deepObject/obj?objParam", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)
	assert.Len(t, errors, 0)
}

// https://github.com/pb33f/libopenapi-validator/issues/140
func TestNewValidator_CheckQueryParamsMaxItems(t *testing.T) {
	spec := `openapi: 3.1.0
info:
  title: ID List API
  version: "1.0.0"
paths:
  /items:
    get:
      parameters:
        - name: id
          in: query
          required: true
          style: form
          explode: false
          schema:
            type: array
            items:
              type: integer
            maxItems: 10
      responses:
        '200':
          description: OK
        '400':
          description: Invalid input`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, err := doc.BuildV3Model()
	assert.NoError(t, err)

	v := NewParameterValidator(&m.Model)

	// Helper to build a request
	makeRequest := func(ids []int) *http.Request {
		values := make([]string, len(ids))
		for i, id := range ids {
			values[i] = fmt.Sprintf("%d", id)
		}
		req, _ := http.NewRequest(http.MethodGet, "/items?id="+strings.Join(values, ","), nil)
		return req
	}

	// Test invalid case (12 items)
	invalidReq := makeRequest([]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12})

	valid, errors := v.ValidateQueryParams(invalidReq)
	assert.False(t, valid)
	assert.Len(t, errors, 1)
	assert.Equal(t, errors[0].Reason, "The query parameter (which is an array) 'id' has a maximum item length of 10, however the request provided 12 items")
}

// https://github.com/pb33f/libopenapi-validator/issues/140
func TestNewValidator_CheckQueryParamsMinItems(t *testing.T) {
	spec := `openapi: 3.1.0
info:
  title: ID List API
  version: "1.0.0"
paths:
  /items:
    get:
      parameters:
        - name: id
          in: query
          required: true
          style: form
          explode: false
          schema:
            type: array
            items:
              type: integer
            minItems: 10
      responses:
        '200':
          description: OK
        '400':
          description: Invalid input`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, err := doc.BuildV3Model()
	assert.NoError(t, err)

	v := NewParameterValidator(&m.Model)

	// Helper to build a request
	makeRequest := func(ids []int) *http.Request {
		values := make([]string, len(ids))
		for i, id := range ids {
			values[i] = fmt.Sprintf("%d", id)
		}
		req, _ := http.NewRequest(http.MethodGet, "/items?id="+strings.Join(values, ","), nil)
		return req
	}

	// Test invalid case (12 items)
	invalidReq := makeRequest([]int{1, 2, 3})

	valid, errors := v.ValidateQueryParams(invalidReq)
	assert.False(t, valid)
	assert.Len(t, errors, 1)
	assert.Equal(t, errors[0].Reason, "The query parameter (which is an array) 'id' has a minimum items length of 10, however the request provided 3 items")
}

func TestNewValidator_CheckQueryParamsUniqueItems(t *testing.T) {
	spec := `openapi: 3.1.0
info:
  title: ID List API
  version: "1.0.0"
paths:
  /items:
    get:
      parameters:
        - name: id
          in: query
          required: true
          style: form
          explode: false
          schema:
            type: array
            items:
              type: string
            uniqueItems: true
      responses:
        '200':
          description: OK
        '400':
          description: Invalid input`

	doc, _ := libopenapi.NewDocument([]byte(spec))

	m, err := doc.BuildV3Model()
	assert.NoError(t, err)

	v := NewParameterValidator(&m.Model)

	// Helper to build a request
	makeRequest := func(ids []string) *http.Request {
		values := make([]string, len(ids))
		copy(values, ids)
		req, _ := http.NewRequest(http.MethodGet, "/items?id="+strings.Join(values, ","), nil)
		return req
	}

	// Test invalid case (12 items)
	invalidReq := makeRequest([]string{"cake", "cake", "meat", "potatoes", "eggs", "meat"})

	valid, errors := v.ValidateQueryParams(invalidReq)
	assert.False(t, valid)
	assert.Len(t, errors, 1)
	assert.Equal(t, errors[0].Reason, "The query parameter (which is an array) 'id' contains the following duplicates: 'cake, meat'")
}

func TestNewValidator_QueryParamWithBracketsInName(t *testing.T) {
	// Test for issue #210: parameter names with brackets (e.g., match[])
	// should be recognized when URL-encoded as match%5B%5D
	// https://github.com/pb33f/libopenapi-validator/issues/210
	spec := `openapi: 3.1.0
paths:
  /api/query:
    get:
      parameters:
        - name: "match[]"
          in: query
          required: true
          explode: false
          schema:
            type: array
            items:
              type: string
        - name: start
          in: query
          schema:
            type: integer
        - name: end
          in: query
          schema:
            type: integer
      operationId: queryData
`

	doc, _ := libopenapi.NewDocument([]byte(spec))
	m, _ := doc.BuildV3Model()
	v := NewParameterValidator(&m.Model)

	// URL with encoded brackets: match%5B%5D=up (decodes to match[]=up)
	request, _ := http.NewRequest(http.MethodGet,
		"https://example.com/api/query?match%5B%5D=up&start=0&end=100", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid, "Expected validation to pass, got errors: %v", errors)
	assert.Empty(t, errors)
}

func TestNewValidator_QueryParamWithBracketsInName_Missing(t *testing.T) {
	// Test that missing bracket parameters are still reported correctly
	spec := `openapi: 3.1.0
paths:
  /api/query:
    get:
      parameters:
        - name: "match[]"
          in: query
          required: true
          schema:
            type: array
            items:
              type: string
      operationId: queryData
`

	doc, _ := libopenapi.NewDocument([]byte(spec))
	m, _ := doc.BuildV3Model()
	v := NewParameterValidator(&m.Model)

	// Request without the required match[] parameter
	request, _ := http.NewRequest(http.MethodGet,
		"https://example.com/api/query?other=value", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)
	assert.Len(t, errors, 1)
	assert.Equal(t, "Query parameter 'match[]' is missing", errors[0].Message)
}

func TestNewValidator_QueryParams_StrictMode_UndeclaredParam(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /api/search:
    get:
      parameters:
        - name: query
          in: query
          required: true
          schema:
            type: string
        - name: limit
          in: query
          schema:
            type: integer
      operationId: search
`

	doc, _ := libopenapi.NewDocument([]byte(spec))
	m, _ := doc.BuildV3Model()
	v := NewParameterValidator(&m.Model, config.WithStrictMode())

	// Request with undeclared 'extra' parameter
	request, _ := http.NewRequest(http.MethodGet,
		"https://example.com/api/search?query=test&limit=10&extra=undeclared", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.False(t, valid)
	assert.Len(t, errors, 1)
	assert.Contains(t, errors[0].Message, "extra")
	assert.Contains(t, errors[0].Message, "not declared")
}

func TestNewValidator_QueryParams_StrictMode_ValidRequest(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /api/search:
    get:
      parameters:
        - name: query
          in: query
          required: true
          schema:
            type: string
        - name: limit
          in: query
          schema:
            type: integer
      operationId: search
`

	doc, _ := libopenapi.NewDocument([]byte(spec))
	m, _ := doc.BuildV3Model()
	v := NewParameterValidator(&m.Model, config.WithStrictMode())

	// Request with only declared parameters
	request, _ := http.NewRequest(http.MethodGet,
		"https://example.com/api/search?query=test&limit=10", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid)
	assert.Len(t, errors, 0)
}

// TestNewValidator_QueryParamExplodedObjectStringType_Issue91 reproduces GitHub issue #91:
// exploded object query params with type: string properties that look numeric should not
// be eagerly cast to numbers before schema validation.
func TestNewValidator_QueryParamExplodedObjectStringType_Issue91(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /products:
    get:
      parameters:
        - name: filter
          in: query
          required: true
          explode: true
          schema:
            type: object
            properties:
              item_count:
                type: string
              search_term:
                type: string
            required:
              - item_count
              - search_term
      operationId: listProducts`

	doc, _ := libopenapi.NewDocument([]byte(spec))
	m, _ := doc.BuildV3Model()
	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet,
		"https://example.com/products?item_count=10&search_term=foo", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid, "validation should pass: item_count=10 is valid for type: string")
	assert.Empty(t, errors)
}

// TestNewValidator_QueryParamExplodedObjectMixedTypes_Issue91 tests that mixed types
// in an exploded object are correctly handled: string properties stay strings,
// integer properties get cast.
func TestNewValidator_QueryParamExplodedObjectMixedTypes_Issue91(t *testing.T) {
	spec := `openapi: 3.1.0
paths:
  /products:
    get:
      parameters:
        - name: filter
          in: query
          required: true
          explode: true
          schema:
            type: object
            properties:
              item_count:
                type: string
              page:
                type: integer
                minimum: 1
            required:
              - item_count
              - page
      operationId: listProducts`

	doc, _ := libopenapi.NewDocument([]byte(spec))
	m, _ := doc.BuildV3Model()
	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet,
		"https://example.com/products?item_count=10&page=2", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid, "validation should pass: item_count=10 is string, page=2 is integer >= 1")
	assert.Empty(t, errors)
}

// TestNewValidator_QueryParamExactIssue91Reproduction uses the exact spec and URL from
// https://github.com/pb33f/wiretap/issues/91 to verify the fix.
func TestNewValidator_QueryParamExactIssue91Reproduction(t *testing.T) {
	spec := `openapi: 3.1.0
info:
  title: Test
  version: 0.1.0
paths:
  /anything/queryParams/form/camelObj:
    get:
      operationId: formQueryParamsCamelObject
      parameters:
        - name: obj_param_exploded
          in: query
          explode: true
          schema:
            type: object
            properties:
              search_term:
                type: string
                example: foo
              item_count:
                type: string
                example: "10"
          required: true
        - name: obj_param
          in: query
          explode: false
          schema:
            type: object
            properties:
              encoded_term:
                type: string
                example: bar
              encoded_count:
                type: string
                example: "11"
      responses:
        "200":
          description: OK`

	doc, _ := libopenapi.NewDocument([]byte(spec))
	m, _ := doc.BuildV3Model()
	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet,
		"https://localhost:35123/anything/queryParams/form/camelObj?item_count=10&obj_param=encoded_count%2C11%2Cencoded_term%2Cbar&search_term=foo", nil)

	valid, errors := v.ValidateQueryParams(request)
	assert.True(t, valid, "issue #91: item_count=10 with type: string should not fail with 'expected string, but got number'")
	assert.Empty(t, errors)
}

func TestQueryParamObjectMissingKey_NoPanic(t *testing.T) {
	// A content-wrapped object parameter with a non-JSON content type cannot
	// be decoded into a map.  The validator must not panic AND must report a
	// validation error (the parameter is present but unsatisfiable).
	spec := `openapi: 3.1.0
paths:
  /test:
    get:
      parameters:
        - name: filter
          in: query
          required: false
          content:
            text/plain:
              schema:
                type: object
                properties:
                  color:
                    type: string
      operationId: testFilter
`

	doc, err := libopenapi.NewDocument([]byte(spec))
	require.NoError(t, err)

	m, errs := doc.BuildV3Model()
	require.NoError(t, errs)

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://example.com/test?filter=color,blue", nil)

	var valid bool
	var valErrors []*liberrors.ValidationError
	assert.NotPanics(t, func() {
		valid, valErrors = v.ValidateQueryParams(request)
	})

	assert.False(t, valid, "parameter present but not decodable as object should be invalid")
	require.Len(t, valErrors, 1)
	assert.Equal(t, "Query parameter 'filter' cannot be decoded", valErrors[0].Message)
}

func TestQueryParamObjectContentJSON_ValidObject(t *testing.T) {
	// A content-wrapped JSON parameter with a valid JSON object should validate
	// successfully against the schema.
	spec := `openapi: 3.1.0
paths:
  /test:
    get:
      parameters:
        - name: filter
          in: query
          required: false
          content:
            application/json:
              schema:
                type: object
                properties:
                  color:
                    type: string
      operationId: testFilter
`

	doc, err := libopenapi.NewDocument([]byte(spec))
	require.NoError(t, err)

	m, errs := doc.BuildV3Model()
	require.NoError(t, errs)

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, `https://example.com/test?filter={"color":"blue"}`, nil)

	valid, valErrors := v.ValidateQueryParams(request)

	assert.True(t, valid, "valid JSON object should pass validation")
	assert.Empty(t, valErrors)
}

func TestQueryParamObjectContentJSON_InvalidObject(t *testing.T) {
	// A content-wrapped JSON parameter with a property of the wrong type should
	// fail schema validation.
	spec := `openapi: 3.1.0
paths:
  /test:
    get:
      parameters:
        - name: filter
          in: query
          required: false
          content:
            application/json:
              schema:
                type: object
                properties:
                  count:
                    type: integer
      operationId: testFilter
`

	doc, err := libopenapi.NewDocument([]byte(spec))
	require.NoError(t, err)

	m, errs := doc.BuildV3Model()
	require.NoError(t, errs)

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, `https://example.com/test?filter={"count":"notAnInt"}`, nil)

	valid, valErrors := v.ValidateQueryParams(request)

	assert.False(t, valid, "wrong property type should fail schema validation")
	require.NotEmpty(t, valErrors)
}

func TestQueryParamObjectFormEncoded_ValidObject(t *testing.T) {
	// A form-encoded object parameter with valid comma-separated key-value pairs
	// should pass validation.
	spec := `openapi: 3.1.0
paths:
  /test:
    get:
      parameters:
        - name: color
          in: query
          schema:
            type: object
            properties:
              R:
                type: integer
              G:
                type: integer
              B:
                type: integer
      operationId: testColor
`

	doc, err := libopenapi.NewDocument([]byte(spec))
	require.NoError(t, err)

	m, errs := doc.BuildV3Model()
	require.NoError(t, errs)

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://example.com/test?color=R,100,G,200,B,150", nil)

	valid, valErrors := v.ValidateQueryParams(request)

	assert.True(t, valid, "valid form-encoded object should pass validation")
	assert.Empty(t, valErrors)
}

func TestQueryParamObjectFormEncoded_InvalidProperty(t *testing.T) {
	// A form-encoded object with an invalid property type should fail
	// schema validation, exercising the error path after the guards.
	spec := `openapi: 3.1.0
paths:
  /test:
    get:
      parameters:
        - name: color
          in: query
          schema:
            type: object
            properties:
              R:
                type: integer
              G:
                type: integer
              B:
                type: integer
      operationId: testColor
`

	doc, err := libopenapi.NewDocument([]byte(spec))
	require.NoError(t, err)

	m, errs := doc.BuildV3Model()
	require.NoError(t, errs)

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://example.com/test?color=R,notAnInt,G,200,B,150", nil)

	valid, valErrors := v.ValidateQueryParams(request)

	assert.False(t, valid, "invalid property type should fail schema validation")
	require.NotEmpty(t, valErrors)
}

func TestQueryParamObjectContentXML_NoPanic(t *testing.T) {
	// application/xml is not decoded as an object. This is a different content
	// type from text/plain in TestQueryParamObjectMissingKey_NoPanic.
	spec := `openapi: 3.1.0
paths:
  /test:
    get:
      parameters:
        - name: data
          in: query
          required: false
          content:
            application/xml:
              schema:
                type: object
                properties:
                  key:
                    type: string
      operationId: testData
`

	doc, err := libopenapi.NewDocument([]byte(spec))
	require.NoError(t, err)

	m, errs := doc.BuildV3Model()
	require.NoError(t, errs)

	v := NewParameterValidator(&m.Model)

	request, _ := http.NewRequest(http.MethodGet, "https://example.com/test?data=<key>val</key>", nil)

	var valid bool
	var valErrors []*liberrors.ValidationError
	assert.NotPanics(t, func() {
		valid, valErrors = v.ValidateQueryParams(request)
	})

	assert.False(t, valid, "unsupported content type should be invalid")
	require.Len(t, valErrors, 1)
	assert.Equal(t, "Query parameter 'data' cannot be decoded", valErrors[0].Message)
}
