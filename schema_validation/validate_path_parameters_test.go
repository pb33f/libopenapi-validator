// Copyright 2023-2026 Princess Beef Heavy Industries, LLC / Dave Shanley
// SPDX-License-Identifier: MIT

package schema_validation

import (
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/pb33f/libopenapi"
	v2 "github.com/pb33f/libopenapi/datamodel/high/v2"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
	lowv2 "github.com/pb33f/libopenapi/datamodel/low/v2"
	"github.com/pb33f/libopenapi/orderedmap"
	"github.com/pb33f/testify/assert"
	"github.com/pb33f/testify/require"

	"github.com/pb33f/libopenapi-validator/config"
)

func validateDocWithPathParams(t *testing.T, spec string) (bool, []string) {
	t.Helper()
	doc, err := libopenapi.NewDocument([]byte(spec))
	require.NoError(t, err)

	valid, errs := ValidateOpenAPIDocument(doc, config.WithPathParameterDocumentValidation())
	reasons := make([]string, 0, len(errs))
	for _, e := range errs {
		reasons = append(reasons, e.Reason)
	}
	return valid, reasons
}

func TestValidatePathParameters_Valid(t *testing.T) {
	spec := `openapi: 3.1.0
info:
  title: Test
  version: 1.0.0
paths:
  /pets/{petId}:
    get:
      parameters:
        - name: petId
          in: path
          required: true
          schema:
            type: string
      responses:
        "200":
          description: OK`

	valid, reasons := validateDocWithPathParams(t, spec)
	assert.True(t, valid)
	assert.Empty(t, reasons)
}

func TestValidatePathParameters_PathLevelParamIsValid(t *testing.T) {
	spec := `openapi: 3.1.0
info:
  title: Test
  version: 1.0.0
paths:
  /pets/{petId}:
    parameters:
      - name: petId
        in: path
        required: true
        schema:
          type: string
    get:
      responses:
        "200":
          description: OK
    delete:
      responses:
        "204":
          description: No Content`

	valid, reasons := validateDocWithPathParams(t, spec)
	assert.True(t, valid)
	assert.Empty(t, reasons)
}

func TestValidatePathParameters_TemplateWithoutParameter(t *testing.T) {
	spec := `openapi: 3.1.0
info:
  title: Test
  version: 1.0.0
paths:
  /pets/{petId}:
    get:
      responses:
        "200":
          description: OK`

	valid, reasons := validateDocWithPathParams(t, spec)
	assert.False(t, valid)
	require.Len(t, reasons, 1)
	assert.Contains(t, reasons[0], `template variable "petId"`)
	assert.Contains(t, reasons[0], "get operation")
}

func TestValidatePathParameters_ParameterWithoutTemplate(t *testing.T) {
	spec := `openapi: 3.1.0
info:
  title: Test
  version: 1.0.0
paths:
  /pets:
    get:
      parameters:
        - name: petId
          in: path
          required: true
          schema:
            type: string
      responses:
        "200":
          description: OK`

	valid, reasons := validateDocWithPathParams(t, spec)
	assert.False(t, valid)
	require.Len(t, reasons, 1)
	assert.Contains(t, reasons[0], `'path' parameter "petId"`)
	assert.Contains(t, reasons[0], "does not match any template variable")
}

func TestValidatePathParameters_RouterTemplateShapes(t *testing.T) {
	tests := []struct {
		name string
		path string
	}{
		{name: "regex constraint", path: "/orders/{id:[0-9]+}"},
		{name: "nested braces", path: "/orders/{id:[0-9]{3}}"},
		{name: "matrix prefix", path: "/orders/{;id}"},
		{name: "label prefix", path: "/orders/{.id}"},
		{name: "explode suffix", path: "/orders/{id*}"},
		{name: "matrix prefix with explode", path: "/orders/{;id*}"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			spec := fmt.Sprintf(`openapi: 3.1.0
info:
  title: Test
  version: 1.0.0
paths:
  "%s":
    get:
      parameters:
        - name: id
          in: path
          required: true
          schema:
            type: string
      responses:
        "200":
          description: OK`, tc.path)

			valid, reasons := validateDocWithPathParams(t, spec)
			assert.True(t, valid)
			assert.Empty(t, reasons)
		})
	}
}

func TestValidatePathParameters_RouterTemplateShapeMissingParameter(t *testing.T) {
	spec := `openapi: 3.1.0
info:
  title: Test
  version: 1.0.0
paths:
  /orders/{id:[0-9]{3}}:
    get:
      responses:
        "200":
          description: OK`

	valid, reasons := validateDocWithPathParams(t, spec)
	assert.False(t, valid)
	require.Len(t, reasons, 1)
	assert.Contains(t, reasons[0], `template variable "id"`)
}

func TestValidatePathParameters_MalformedTemplate(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		expected string
	}{
		{name: "unbalanced braces", path: "/orders/{id", expected: `Path "/orders/{id" has a malformed template: unbalanced braces in "/orders/{id"`},
		{name: "empty name", path: "/orders/{}", expected: `Path "/orders/{}" has a malformed template: invalid route parameter in "/orders/{}"`},
		{name: "empty pattern", path: "/orders/{id:}", expected: `Path "/orders/{id:}" has a malformed template: invalid route parameter in "/orders/{id:}"`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			spec := fmt.Sprintf(`openapi: 3.1.0
info:
  title: Test
  version: 1.0.0
paths:
  "%s":
    get:
      parameters:
        - name: id
          in: path
          required: true
          schema:
            type: string
      responses:
        "200":
          description: OK`, tc.path)

			valid, reasons := validateDocWithPathParams(t, spec)
			assert.False(t, valid)
			require.Len(t, reasons, 1)
			assert.Equal(t, tc.expected, reasons[0])
		})
	}
}

func TestExtractTemplateVars(t *testing.T) {
	order, vars, err := extractTemplateVars("/a/{x:[a-z]{2}}/b/{;y*}/c/{.z}/d/{x}")
	require.NoError(t, err)
	assert.Equal(t, []string{"x", "y", "z"}, order)
	assert.Equal(t, map[string]bool{"x": true, "y": true, "z": true}, vars)

	errorsByPath := map[string]string{
		"/a/{x}}":       `unbalanced braces in "/a/{x}}"`,
		"/a/{}":         `invalid route parameter in "/a/{}"`,
		"/a/{:[0-9]+}":  `invalid route parameter in "/a/{:[0-9]+}"`,
		"/a/{;*}":       `invalid route parameter in "/a/{;*}"`,
		"/a/{x}/b/{x:}": `invalid route parameter in "/a/{x}/b/{x:}"`,
	}
	for path, expected := range errorsByPath {
		order, vars, err = extractTemplateVars(path)
		assert.EqualError(t, err, expected)
		assert.Nil(t, order)
		assert.Nil(t, vars)
	}
}

func TestValidatePathParameters_RequiredHandledByBaseSchema(t *testing.T) {
	spec := `openapi: 3.1.0
info:
  title: Test
  version: 1.0.0
paths:
  /pets/{petId}:
    get:
      parameters:
        - name: petId
          in: path
          schema:
            type: string
      responses:
        "200":
          description: OK`

	doc, err := libopenapi.NewDocument([]byte(spec))
	require.NoError(t, err)

	valid, errs := ValidateOpenAPIDocument(doc)
	assert.False(t, valid)
	require.NotEmpty(t, errs)

	validWithOpt, errsWithOpt := ValidateOpenAPIDocument(doc, config.WithPathParameterDocumentValidation())
	assert.False(t, validWithOpt)
	assert.Len(t, errsWithOpt, len(errs))
}

func TestValidatePathParameters_EmptyPathItemIsExempt(t *testing.T) {
	spec := `{"openapi":"3.1.0","info":{"title":"Test","version":"1.0.0"},"paths":{"/test/{param}":{}}}`

	valid, reasons := validateDocWithPathParams(t, spec)
	assert.True(t, valid)
	assert.Empty(t, reasons)
}

func TestValidatePathParameters_OnlyRealEmptyPathsAreExempt(t *testing.T) {
	spec := `{"openapi":"3.1.0","info":{"title":"Test","version":"1.0.0"},"paths":{"/test/{param}":{"summary": "something"}}}`

	valid, reasons := validateDocWithPathParams(t, spec)
	assert.False(t, valid)
	assert.Contains(t, reasons[0], `template variable "param"`)
}

func TestValidatePathParameters_MultipleTemplateVars(t *testing.T) {
	spec := `openapi: 3.1.0
info:
  title: Test
  version: 1.0.0
paths:
  /pets/{petId}/toys/{toyId}:
    get:
      parameters:
        - name: petId
          in: path
          required: true
          schema:
            type: string
      responses:
        "200":
          description: OK`

	valid, reasons := validateDocWithPathParams(t, spec)
	assert.False(t, valid)
	require.Len(t, reasons, 1)
	assert.Contains(t, reasons[0], `template variable "toyId"`)
}

func TestValidatePathParameters_MissingVarsReportedInPathOrder(t *testing.T) {
	tests := []struct {
		name    string
		spec    string
		methods []string
	}{
		{
			name: "with operations",
			spec: `openapi: 3.1.0
info:
  title: Test
  version: 1.0.0
paths:
  /a/{x}/b/{y}/c/{z}:
    post:
      responses:
        "200":
          description: OK
    delete:
      responses:
        "204":
          description: No Content`,
			methods: []string{"post", "delete"},
		},
		{
			name: "without operations",
			spec: `openapi: 3.1.0
info:
  title: Test
  version: 1.0.0
paths:
  /a/{x}/b/{y}/c/{z}:
    summary: no operations`,
			methods: []string{""},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var expected []string
			for _, method := range tc.methods {
				for _, name := range []string{"x", "y", "z"} {
					expected = append(expected, missingParameterError("/a/{x}/b/{y}/c/{z}", method, name, nil).Reason)
				}
			}

			for range 10 {
				valid, reasons := validateDocWithPathParams(t, tc.spec)
				assert.False(t, valid)
				assert.Equal(t, expected, reasons)
			}
		})
	}
}

func TestValidatePathParameters_OnePerOperationMissing(t *testing.T) {
	spec := `openapi: 3.1.0
info:
  title: Test
  version: 1.0.0
paths:
  /pets/{petId}:
    get:
      parameters:
        - name: petId
          in: path
          required: true
          schema:
            type: string
      responses:
        "200":
          description: OK
    delete:
      responses:
        "204":
          description: No Content`

	valid, reasons := validateDocWithPathParams(t, spec)
	assert.False(t, valid)
	require.Len(t, reasons, 1)
	assert.Contains(t, reasons[0], "delete operation")
}

func TestValidatePathParameters_UnmatchedReportedPerOperation(t *testing.T) {
	spec := `openapi: 3.1.0
info:
  title: Test
  version: 1.0.0
paths:
  /pets:
    parameters:
      - name: shelterId
        in: path
        required: true
        schema:
          type: string
      - name: shelterId
        in: path
        required: true
        schema:
          type: string
    get:
      parameters:
        - name: petId
          in: path
          required: true
          schema:
            type: string
      responses:
        "200":
          description: OK
    delete:
      parameters:
        - name: petId
          in: path
          required: true
          schema:
            type: string
        - name: petId
          in: path
          required: true
          schema:
            type: string
      responses:
        "204":
          description: No Content`

	doc, err := libopenapi.NewDocument([]byte(spec))
	require.NoError(t, err)

	valid, errs := ValidateOpenAPIDocument(doc, config.WithPathParameterDocumentValidation())
	assert.False(t, valid)
	require.Len(t, errs, 3)

	assert.Equal(t, `The 'path' parameter "shelterId" defined in "/pets" does not match any template variable in the path`, errs[0].Reason)
	assert.Equal(t, 8, errs[0].SpecLine)
	assert.Equal(t, 9, errs[0].SpecCol)

	assert.Equal(t, `The 'path' parameter "petId" defined in the get operation of "/pets" does not match any template variable in the path`, errs[1].Reason)
	assert.Equal(t, 20, errs[1].SpecLine)
	assert.Equal(t, 11, errs[1].SpecCol)

	assert.Equal(t, `The 'path' parameter "petId" defined in the delete operation of "/pets" does not match any template variable in the path`, errs[2].Reason)
	assert.Equal(t, 30, errs[2].SpecLine)
	assert.Equal(t, 11, errs[2].SpecCol)
}

func TestValidatePathParameters_RefParameterResolved(t *testing.T) {
	spec := `openapi: 3.1.0
info:
  title: Test
  version: 1.0.0
paths:
  /pets/{petId}:
    get:
      parameters:
        - $ref: '#/components/parameters/PetId'
      responses:
        "200":
          description: OK
components:
  parameters:
    PetId:
      name: petId
      in: path
      required: true
      schema:
        type: string`

	valid, reasons := validateDocWithPathParams(t, spec)
	assert.True(t, valid)
	assert.Empty(t, reasons)
}

func TestValidatePathParameters_DisabledByDefault(t *testing.T) {
	spec := `openapi: 3.1.0
info:
  title: Test
  version: 1.0.0
paths:
  /pets/{petId}:
    get:
      responses:
        "200":
          description: OK`

	doc, err := libopenapi.NewDocument([]byte(spec))
	require.NoError(t, err)

	valid, errs := ValidateOpenAPIDocument(doc)
	assert.True(t, valid)
	assert.Empty(t, errs)
}

func TestValidatePathParameters_ReportsLineAndContext(t *testing.T) {
	spec := `openapi: 3.1.0
info:
  title: Test
  version: 1.0.0
paths:
  /pets/{petId}:
    get:
      responses:
        "200":
          description: OK`

	doc, err := libopenapi.NewDocument([]byte(spec))
	require.NoError(t, err)

	valid, errs := ValidateOpenAPIDocument(doc, config.WithPathParameterDocumentValidation())
	assert.False(t, valid)
	require.Len(t, errs, 1)
	assert.Equal(t, 6, errs[0].SpecLine)
	assert.Equal(t, "/paths/~1pets~1{petId}", errs[0].Context)
	assert.Contains(t, errs[0].HowToFix, "in: path")
}

func TestValidatePathParameters_NonPathParameterIgnored(t *testing.T) {
	spec := `openapi: 3.1.0
info:
  title: Test
  version: 1.0.0
paths:
  /pets/{petId}:
    get:
      parameters:
        - name: petId
          in: path
          required: true
          schema:
            type: string
        - name: limit
          in: query
          schema:
            type: integer
      responses:
        "200":
          description: OK`

	valid, reasons := validateDocWithPathParams(t, spec)
	assert.True(t, valid)
	assert.Empty(t, reasons)
}

func TestValidatePathParameters_PathLevelParamsNoOperationsMissing(t *testing.T) {
	spec := `openapi: 3.1.0
info:
  title: Test
  version: 1.0.0
paths:
  /pets/{petId}/{toyId}:
    parameters:
      - name: petId
        in: path
        required: true
        schema:
          type: string`

	valid, reasons := validateDocWithPathParams(t, spec)
	assert.False(t, valid)
	require.Len(t, reasons, 1)
	assert.Contains(t, reasons[0], `template variable "toyId"`)
	assert.Contains(t, reasons[0], "no corresponding 'path' parameter")
}

func TestValidatePathParameters_NilModelReturnsNil(t *testing.T) {
	assert.Nil(t, validatePathParameters(nil))
	assert.Nil(t, validatePathParameters(&v3.Document{}))
}

func TestValidatePathParameters_RunWithModelError(t *testing.T) {
	spec := `openapi: 3.1.0
info:
  title: Test
  version: 1.0.0
paths:
  /pets/{petId}:
    get:
      responses:
        "200":
          description: OK
          content:
            text/plain:
              schema:
                $ref: '#/components/schemas/DoesNotExist'`

	doc, err := libopenapi.NewDocument([]byte(spec))

	assert.Nil(t, err)

	valid, errs := ValidateOpenAPIDocument(doc, config.WithPathParameterDocumentValidation())

	assert.False(t, valid)
	assert.Len(t, errs, 1)

	valid, errs = ValidateOpenAPIDocument(doc, config.WithPathParameterDocumentValidation())

	assert.False(t, valid)
	assert.Len(t, errs, 1)

	valid, errs = ValidateOpenAPIDocument(doc, config.WithPathParameterDocumentValidation())

	assert.False(t, valid)
	assert.Len(t, errs, 1)
}

func TestValidatePathParameters_NoValidationErrorWithoutConfig(t *testing.T) {
	spec := `openapi: 3.1.0
info:
  title: Test
  version: 1.0.0
paths:
  /pets/{petId}:
    get:
      responses:
        "200":
          description: OK
          content:
            text/plain:
              schema:
                $ref: '#/components/schemas/DoesNotExist'`

	doc, err := libopenapi.NewDocument([]byte(spec))

	assert.Nil(t, err)

	valid, errs := ValidateOpenAPIDocument(doc)

	assert.True(t, valid)
	assert.Len(t, errs, 0)

	valid, errs = ValidateOpenAPIDocument(doc)

	assert.True(t, valid)
	assert.Len(t, errs, 0)

	valid, errs = ValidateOpenAPIDocument(doc)

	assert.True(t, valid)
	assert.Len(t, errs, 0)
}

func TestValidatePathParameters_ConcurrentValidationDontRace(t *testing.T) {
	spec := `openapi: 3.1.0
info:
  title: Test
  version: 1.0.0
paths:
  /pets/{petId}:
    get:
      parameters:
        - name: petId
          in: path
          required: true
          schema:
            type: string
      responses:
        "200":
          description: OK`

	doc, err := libopenapi.NewDocument([]byte(spec))
	require.NoError(t, err)

	var wg sync.WaitGroup

	totalGoroutines := 10

	wg.Add(totalGoroutines)
	for range totalGoroutines {
		go func() {
			defer wg.Done()
			valid, errs := ValidateOpenAPIDocument(doc, config.WithPathParameterDocumentValidation())
			assert.True(t, valid)
			assert.Empty(t, errs)
		}()
	}

	wg.Wait()
}

func TestValidatePathParameters_DistinctDocumentsValidateConcurrently(t *testing.T) {
	const totalDocs = 16

	specFor := func(i int) string {
		return fmt.Sprintf(`openapi: 3.1.0
info:
  title: Test %d
  version: 1.0.0
paths:
  /pets/{petId}:
    get:
      parameters:
        - name: petId
          in: path
          required: true
          schema:
            type: string
      responses:
        "200":
          description: OK`, i)
	}

	docs := make([]libopenapi.Document, totalDocs)
	for i := range docs {
		doc, err := libopenapi.NewDocument([]byte(specFor(i)))
		require.NoError(t, err)
		docs[i] = doc
	}

	var wg sync.WaitGroup
	for i := range docs {
		wg.Add(1)
		go func(doc libopenapi.Document) {
			defer wg.Done()
			valid, errs := ValidateOpenAPIDocument(doc, config.WithPathParameterDocumentValidation())
			assert.True(t, valid)
			assert.Empty(t, errs)
		}(docs[i])
	}
	wg.Wait()
}

type unbuildableDocument struct {
	libopenapi.Document
	err error
}

func (d unbuildableDocument) BuildV2Model() (*libopenapi.DocumentModel[v2.Swagger], error) {
	return nil, d.err
}

func (d unbuildableDocument) BuildV3Model() (*libopenapi.DocumentModel[v3.Document], error) {
	return nil, d.err
}

func TestValidatePathParameters_ModelCouldNotBeBuilt(t *testing.T) {
	tests := []struct {
		name string
		spec string
	}{
		{name: "openapi 3", spec: validOpenAPISpec},
		{name: "swagger 2", spec: validSwaggerSpec},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			doc, err := libopenapi.NewDocument([]byte(tc.spec))
			require.NoError(t, err)

			broken := unbuildableDocument{Document: doc, err: errors.New("boom")}
			valid, errs := ValidateOpenAPIDocument(broken, config.WithPathParameterDocumentValidation())

			assert.False(t, valid)
			require.Len(t, errs, 1)
			assert.Equal(t, "The document model could not be built: boom", errs[0].Reason)
			assert.Equal(t, "document", errs[0].ValidationSubType)
			assert.Equal(t, 1, errs[0].SpecLine)
			assert.Equal(t, 0, errs[0].SpecCol)
		})
	}
}

const validOpenAPISpec = `openapi: 3.1.0
info:
  title: Test
  version: 1.0.0
paths:
  /pets/{petId}:
    get:
      parameters:
        - name: petId
          in: path
          required: true
          schema:
            type: string
      responses:
        "200":
          description: OK`

const validSwaggerSpec = `swagger: "2.0"
info:
  title: Test
  version: 1.0.0
paths:
  /pets/{petId}:
    get:
      parameters:
        - name: petId
          in: path
          required: true
          type: string
      responses:
        "200":
          description: OK`

func TestValidateSwaggerPathParameters_Valid(t *testing.T) {
	valid, reasons := validateDocWithPathParams(t, validSwaggerSpec)
	assert.True(t, valid)
	assert.Empty(t, reasons)
}

func TestValidateSwaggerPathParameters_PathLevelAndRefParameters(t *testing.T) {
	spec := `swagger: "2.0"
info:
  title: Test
  version: 1.0.0
parameters:
  OwnerId:
    name: ownerId
    in: path
    required: true
    type: string
paths:
  /owners/{ownerId}/pets/{petId}:
    parameters:
      - $ref: '#/parameters/OwnerId'
    get:
      parameters:
        - name: petId
          in: path
          required: true
          type: string
        - name: limit
          in: query
          type: integer
      responses:
        "200":
          description: OK
  /owners/{ownerId}:
    parameters:
      - $ref: '#/parameters/OwnerId'`

	valid, reasons := validateDocWithPathParams(t, spec)
	assert.True(t, valid)
	assert.Empty(t, reasons)
}

func TestValidateSwaggerPathParameters_MissingAndUnmatched(t *testing.T) {
	spec := `swagger: "2.0"
info:
  title: Test
  version: 1.0.0
paths:
  /pets/{petId}:
    get:
      parameters:
        - name: ownerId
          in: path
          required: true
          type: string
      responses:
        "200":
          description: OK
  /owners/{ownerId}:
    parameters:
      - name: id
        in: path
        required: true
        type: string`

	doc, err := libopenapi.NewDocument([]byte(spec))
	require.NoError(t, err)

	valid, errs := ValidateOpenAPIDocument(doc, config.WithPathParameterDocumentValidation())
	assert.False(t, valid)
	require.Len(t, errs, 4)

	assert.Equal(t, `The 'path' parameter "ownerId" defined in the get operation of "/pets/{petId}" does not match any template variable in the path`, errs[0].Reason)
	assert.Equal(t, 9, errs[0].SpecLine)
	assert.Equal(t, "/paths/~1pets~1{petId}", errs[0].Context)

	assert.Equal(t, `Path "/pets/{petId}" declares template variable "petId" but the get operation defines no corresponding 'path' parameter`, errs[1].Reason)
	assert.Equal(t, 6, errs[1].SpecLine)

	assert.Equal(t, `The 'path' parameter "id" defined in "/owners/{ownerId}" does not match any template variable in the path`, errs[2].Reason)
	assert.Equal(t, 18, errs[2].SpecLine)

	assert.Equal(t, `Path "/owners/{ownerId}" declares template variable "ownerId" but no corresponding 'path' parameter is defined`, errs[3].Reason)
	assert.Equal(t, 16, errs[3].SpecLine)
}

func TestValidateSwaggerPathParameters_EmptyPathItemIsExempt(t *testing.T) {
	spec := `{"swagger":"2.0","info":{"title":"Test","version":"1.0.0"},"paths":{"/test/{param}":{}}}`

	valid, reasons := validateDocWithPathParams(t, spec)
	assert.True(t, valid)
	assert.Empty(t, reasons)
}

func TestValidateSwaggerPathParameters_NilModelReturnsNil(t *testing.T) {
	assert.Nil(t, validateSwaggerPathParameters(nil))
	assert.Nil(t, validateSwaggerPathParameters(&v2.Swagger{}))
}

func TestValidatePaths_ChecksItemsWithoutNodes(t *testing.T) {
	v2Items := orderedmap.New[string, *v2.PathItem]()
	v2Items.Set("/pets/{petId}", &v2.PathItem{Get: &v2.Operation{}})
	v2Items.Set("/owners/{ownerId}", nil)

	errs := validateSwaggerPathParameters(&v2.Swagger{Paths: &v2.Paths{PathItems: v2Items}})
	require.Len(t, errs, 1)
	assert.Equal(t, `Path "/pets/{petId}" declares template variable "petId" but the get operation defines no corresponding 'path' parameter`, errs[0].Reason)
	assert.Equal(t, 0, errs[0].SpecLine)

	v3Items := orderedmap.New[string, *v3.PathItem]()
	v3Items.Set("/pets/{petId}", &v3.PathItem{Summary: "pets"})

	errs = validatePathParameters(&v3.Document{Paths: &v3.Paths{PathItems: v3Items}})
	require.Len(t, errs, 1)
	assert.Equal(t, `Path "/pets/{petId}" declares template variable "petId" but no corresponding 'path' parameter is defined`, errs[0].Reason)
	assert.Equal(t, 0, errs[0].SpecLine)
}

func TestPathNodes_NilMapReturnsEmpty(t *testing.T) {
	keyNodes, valueNodes := pathNodes[*lowv2.PathItem](nil)
	assert.Empty(t, keyNodes)
	assert.Empty(t, valueNodes)
}

func TestPathParams(t *testing.T) {
	v3Params := []*v3.Parameter{nil, {Name: "q", In: "query"}, {In: "path"}, {Name: "id", In: "path"}}
	assert.Equal(t, []pathParam{{name: "id"}}, pathParams(v3Params, v3ParamFields))

	v2Params := []*v2.Parameter{nil, {Name: "q", In: "query"}, {In: "path"}, {Name: "id", In: "path"}}
	assert.Equal(t, []pathParam{{name: "id"}}, pathParams(v2Params, v2ParamFields))
}

func TestValidatePathParameters_CircularReferencesMustAlwaysFail(t *testing.T) {
	spec := `openapi: 3.1.0
info:
  title: Test
  version: 1.0.0
components:
  schemas:
    Node:
      type: object
      required:
        - child
      properties:
        child:
          $ref: '#/components/schemas/Node'
paths:
  /pets/{petId}:
    get:
      responses:
        "200":
          description: OK
          content:
            text/plain:
              schema:
                $ref: '#/components/schemas/Node'`

	doc, err := libopenapi.NewDocument([]byte(spec))

	assert.Nil(t, err)

	valid, errs := ValidateOpenAPIDocument(doc, config.WithPathParameterDocumentValidation())

	assert.False(t, valid)
	assert.Len(t, errs, 1)

	valid, errs = ValidateOpenAPIDocument(doc, config.WithPathParameterDocumentValidation())

	assert.False(t, valid)
	assert.Len(t, errs, 1)

	valid, errs = ValidateOpenAPIDocument(doc, config.WithPathParameterDocumentValidation())

	assert.False(t, valid)
	assert.Len(t, errs, 1)
}
