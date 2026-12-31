<p align="center">
	<img src="libopenapi-logo.png" alt="libopenapi" height="300px" width="450px"/>
</p>

# Enterprise grade OpenAPI validation tools for golang.

![Pipeline](https://github.com/pb33f/libopenapi-validator/workflows/Build/badge.svg)
[![codecov](https://codecov.io/gh/pb33f/libopenapi-validator/branch/main/graph/badge.svg?)](https://codecov.io/gh/pb33f/libopenapi-validator)
[![discord](https://img.shields.io/discord/923258363540815912)](https://discord.gg/x7VACVuEGP)
[![Docs](https://img.shields.io/badge/godoc-reference-5fafd7)](https://pkg.go.dev/github.com/pb33f/libopenapi-validator)

A validation module for [libopenapi](https://github.com/pb33f/libopenapi).

Document validation is explicitly covered for OpenAPI 3.0, 3.1, and 3.2.

The [`arazzo` package](arazzo/README.md) also validates Arazzo 1.0 and 1.1
workflows, expressions and references to supplied API descriptions.

`libopenapi-validator` will validate the following elements against an OpenAPI 3+ specification

- *http.Request* - Validates the request against the OpenAPI specification
- *http.Response* - Validates the response against the OpenAPI specification
- *libopenapi.Document* - Validates the OpenAPI document against the OpenAPI specification
- *base.Schema* - Validates a schema against a JSON or YAML blob / unmarshalled object

👉👉 [Check out the full documentation](https://pb33f.io/libopenapi/validation/) 👈👈

## JSON Schema dependency

The validator uses the maintained [`pb33f/jsonschema/v6`](https://github.com/pb33f/jsonschema) fork.
If you pass compiled schemas, implement a schema cache, configure a regex engine, or inspect
`OriginalJsonSchemaError`, update direct imports from `github.com/santhosh-tekuri/jsonschema/v6`
to `github.com/pb33f/jsonschema/v6` (including `/kind` imports). Types from the two module
paths have different Go identities. Standard validator calls need no code changes.

## Runtime validation features

The validator now includes a standalone OpenAPI router, authentication callbacks with route context and replayable bodies, immutable custom body codecs, opt-in request defaults, `Parameter.content` decoding, validation policy switches, and explicit OpenAPI 3.2 document validation.

Existing behavior remains the default. Strict server matching, non-JSON codecs, request mutation, and new rejection policies are opt-in:

```go
v := validator.NewValidatorFromV3Model(&model.Model,
    config.WithStrictServerMatching(),
    config.WithStandardBodyDecoders(),
    config.WithRejectUnsupportedBodyContent(),
    config.WithRequestDefaults(),
)
```

Use `router.NewRouter` for routing without validation, `WithBodyDecoder` and `WithBodyEncoder` for proprietary formats, and `WithAuthenticationFunc` for application-owned security checks. See the [complete validation guide](https://pb33f.io/libopenapi/validation/) for defaults, options, and examples.

### Addresses named in schemas

Schemas are compiled from the document alone. An address that a schema names in `$schema` or `$dynamicRef`, and that is not part of the document, is not loaded: that schema does not compile, and validating against it reports why. The JSON Schema metaschemas and the OpenAPI dialects are built in.

To load other addresses, supply a loader with `config.WithSchemaLoader`. `helpers.NewCompilerLoader()` reads any file and requests any HTTP address, so use it only with documents you trust.

---

## Installation

```bash
go get github.com/pb33f/libopenapi-validator
```

## Validate OpenAPI Document

```bash
go run github.com/pb33f/libopenapi-validator/cmd/validate@latest [--regexengine] [--yaml2json] <file>
```

## Install pre-commit hook

To install the pre-commit hook, run the following command in your terminal:

```bash
pre-commit install
```

### Options

#### --regexengine
🔍 Example: Use a custom regex engine/flag (e.g., ecmascript)
```bash
go run github.com/pb33f/libopenapi-validator/cmd/validate@latest --regexengine=ecmascript <file>
```
🔧 Supported **--regexengine** flags/values (ℹ️ Default: re2)
- none
- ignorecase
- multiline
- explicitcapture
- compiled (legacy no-op, equivalent to none)
- singleline
- ignorepatternwhitespace
- righttoleft
- debug
- ecmascript
- re2
- unicode

#### --yaml2json
🔍 Convert YAML files to JSON before validation (ℹ️ Default: false)

[libopenapi](https://github.com/pb33f/libopenapi/blob/main/datamodel/spec_info.go#L115) passes `map[interface{}]interface{}` structures for deeply nested objects or complex mappings in the OpenAPI specification, which are not allowed in JSON.
These structures cannot be properly converted to JSON by libopenapi and cannot be validated by jsonschema, resulting in ambiguous errors.

This flag allows pre-converting from YAML to JSON to bypass this limitation of the libopenapi.

**When does this happen?**
- OpenAPI specs with deeply nested schema definitions
- Complex `allOf`, `oneOf`, or `anyOf` structures with multiple levels
- Specifications with intricate object mappings in examples or schema properties

Enabling this flag pre-converts the YAML document from YAML to JSON, ensuring a clean JSON structure before validation.

Example:
```bash
go run github.com/pb33f/libopenapi-validator/cmd/validate@latest --yaml2json <file>
```

## License

Most code is [MIT licensed](LICENSE.md). The OpenLint adaptations in `schema_validation/example_schema.go` also use Apache-2.0; see [OPENLINT-OPENAPI-LICENSE](schema_validation/OPENLINT-OPENAPI-LICENSE).

## Documentation

- [The structure of the validator](https://pb33f.io/libopenapi/validation/#the-structure-of-the-validator)
  - [Validation errors](https://pb33f.io/libopenapi/validation/#validation-errors)
  - [Schema errors](https://pb33f.io/libopenapi/validation/#schema-errors)
  - [High-level validation](https://pb33f.io/libopenapi/validation/#high-level-validation)
- [Validating http.Request](https://pb33f.io/libopenapi/validation/#validating-httprequest)
- [Validating http.Request and http.Response](https://pb33f.io/libopenapi/validation/#validating-httprequest-and-httpresponse)
- [Validating just http.Response](https://pb33f.io/libopenapi/validation/#validating-just-httpresponse)
- [Validating HTTP Parameters](https://pb33f.io/libopenapi/validation/#validating-http-parameters)
- [Validating an OpenAPI document](https://pb33f.io/libopenapi/validation/#validating-an-openapi-document)
- [Validating Schemas](https://pb33f.io/libopenapi/validation/#validating-schemas)

[libopenapi](https://github.com/pb33f/libopenapi) and [libopenapi-validator](https://github.com/pb33f/libopenapi-validator) are
products of Princess Beef Heavy Industries, LLC
