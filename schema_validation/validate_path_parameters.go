// Copyright 2023-2026 Princess Beef Heavy Industries, LLC / Dave Shanley
// SPDX-License-Identifier: MIT

package schema_validation

import (
	"fmt"
	"strings"

	"github.com/pb33f/go-yaml"
	v2 "github.com/pb33f/libopenapi/datamodel/high/v2"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
	"github.com/pb33f/libopenapi/datamodel/low"
	"github.com/pb33f/libopenapi/orderedmap"

	liberrors "github.com/pb33f/libopenapi-validator/errors"
	"github.com/pb33f/libopenapi-validator/helpers"
)

type pathParam struct {
	name string
	node *yaml.Node
}

type pathOperation struct {
	method string
	params []pathParam
}

func validatePathParameters(model *v3.Document) []*liberrors.ValidationError {
	if model == nil || model.Paths == nil || model.Paths.PathItems == nil {
		return nil
	}

	var keyNodes, valueNodes map[string]*yaml.Node
	if lowModel := model.GoLow(); lowModel != nil && lowModel.Paths.Value != nil {
		keyNodes, valueNodes = pathNodes(lowModel.Paths.Value.PathItems)
	}

	return validatePaths(model.Paths.PathItems, keyNodes, valueNodes, func(item *v3.PathItem) ([]pathParam, []pathOperation) {
		var operations []pathOperation
		for op := item.GetOperations().First(); op != nil; op = op.Next() {
			operations = append(operations, pathOperation{method: op.Key(), params: pathParams(op.Value().Parameters, v3ParamFields)})
		}
		return pathParams(item.Parameters, v3ParamFields), operations
	})
}

func validateSwaggerPathParameters(model *v2.Swagger) []*liberrors.ValidationError {
	if model == nil || model.Paths == nil {
		return nil
	}

	var keyNodes, valueNodes map[string]*yaml.Node
	if lowModel := model.GoLow(); lowModel != nil && lowModel.Paths.Value != nil {
		keyNodes, valueNodes = pathNodes(lowModel.Paths.Value.PathItems)
	}

	return validatePaths(model.Paths.PathItems, keyNodes, valueNodes, func(item *v2.PathItem) ([]pathParam, []pathOperation) {
		var operations []pathOperation
		for op := item.GetOperations().First(); op != nil; op = op.Next() {
			operations = append(operations, pathOperation{method: op.Key(), params: pathParams(op.Value().Parameters, v2ParamFields)})
		}
		return pathParams(item.Parameters, v2ParamFields), operations
	})
}

func v3ParamFields(p *v3.Parameter) (string, string, *yaml.Node) {
	if lowParam := p.GoLow(); lowParam != nil {
		return p.Name, p.In, lowParam.Name.KeyNode
	}

	return p.Name, p.In, nil
}

func v2ParamFields(p *v2.Parameter) (string, string, *yaml.Node) {
	if lowParam := p.GoLow(); lowParam != nil {
		return p.Name, p.In, lowParam.Name.KeyNode
	}

	return p.Name, p.In, nil
}

func validatePaths[T any](
	items *orderedmap.Map[string, *T],
	keyNodes, valueNodes map[string]*yaml.Node,
	collect func(*T) ([]pathParam, []pathOperation),
) []*liberrors.ValidationError {
	var validationErrors []*liberrors.ValidationError
	for pair := orderedmap.First(items); pair != nil; pair = pair.Next() {
		if pair.Value() == nil || pathItemIsEmpty(valueNodes[pair.Key()]) {
			continue
		}
		params, operations := collect(pair.Value())
		validationErrors = append(validationErrors,
			validatePathItemParameters(pair.Key(), params, operations, keyNodes[pair.Key()])...)
	}
	return validationErrors
}

func pathParams[P any](params []*P, fields func(*P) (string, string, *yaml.Node)) []pathParam {
	var result []pathParam
	for _, p := range params {
		if p == nil {
			continue
		}
		if name, in, node := fields(p); in == helpers.Path && name != "" {
			result = append(result, pathParam{name: name, node: node})
		}
	}
	return result
}

func validatePathItemParameters(pathKey string, params []pathParam, operations []pathOperation, keyNode *yaml.Node) []*liberrors.ValidationError {
	templateVarOrder, templateVars, templateErr := extractTemplateVars(pathKey)
	if templateErr != nil {
		return []*liberrors.ValidationError{malformedTemplateError(pathKey, templateErr, keyNode)}
	}

	var errs []*liberrors.ValidationError

	checkExtra := func(method string, params []pathParam) {
		reported := make(map[string]bool)
		for _, p := range params {
			if !templateVars[p.name] && !reported[p.name] {
				reported[p.name] = true
				errs = append(errs, unmatchedParameterError(pathKey, method, p, keyNode))
			}
		}
	}

	pathLevelParams := pathParamNames(params)
	checkExtra("", params)

	if len(operations) > 0 {
		for _, operation := range operations {
			checkExtra(operation.method, operation.params)

			effective := pathParamNames(operation.params)
			for name := range pathLevelParams {
				effective[name] = true
			}
			for _, name := range templateVarOrder {
				if !effective[name] {
					errs = append(errs, missingParameterError(pathKey, operation.method, name, keyNode))
				}
			}
		}
	} else {
		for _, name := range templateVarOrder {
			if !pathLevelParams[name] {
				errs = append(errs, missingParameterError(pathKey, "", name, keyNode))
			}
		}
	}

	return errs
}

func pathItemIsEmpty(valueNode *yaml.Node) bool {
	return valueNode != nil && len(valueNode.Content) == 0
}

func extractTemplateVars(pathKey string) ([]string, map[string]bool, error) {
	indices, err := helpers.BraceIndices(pathKey)
	if err != nil {
		return nil, nil, err
	}
	var order []string
	vars := make(map[string]bool)
	for i := 0; i < len(indices); i += 2 {
		parts := strings.SplitN(pathKey[indices[i]+1:indices[i+1]-1], ":", 2)
		name := strings.TrimSuffix(strings.TrimLeft(parts[0], ".;"), "*")
		if name == "" || (len(parts) == 2 && parts[1] == "") {
			return nil, nil, fmt.Errorf("invalid route parameter in %q", pathKey)
		}
		if !vars[name] {
			vars[name] = true
			order = append(order, name)
		}
	}
	return order, vars, nil
}

func pathParamNames(params []pathParam) map[string]bool {
	names := make(map[string]bool)
	for _, p := range params {
		names[p.name] = true
	}
	return names
}

func pathNodes[T any](items *orderedmap.Map[low.KeyReference[string], low.ValueReference[T]]) (map[string]*yaml.Node, map[string]*yaml.Node) {
	keyNodes := make(map[string]*yaml.Node)
	valueNodes := make(map[string]*yaml.Node)
	for pair := orderedmap.First(items); pair != nil; pair = pair.Next() {
		keyNodes[pair.Key().Value] = pair.Key().KeyNode
		valueNodes[pair.Key().Value] = pair.Value().ValueNode
	}
	return keyNodes, valueNodes
}

func missingParameterError(pathKey, method, varName string, keyNode *yaml.Node) *liberrors.ValidationError {
	reason := fmt.Sprintf("Path %q declares template variable %q but no corresponding 'path' parameter is defined",
		pathKey, varName)
	if method != "" {
		reason = fmt.Sprintf("Path %q declares template variable %q but the %s operation defines no corresponding 'path' parameter",
			pathKey, varName, method)
	}
	return newPathParameterError(pathKey, reason,
		fmt.Sprintf("Add a parameter with name: %s, in: path, required: true to the path item or operation", varName),
		keyNode)
}

func malformedTemplateError(pathKey string, err error, keyNode *yaml.Node) *liberrors.ValidationError {
	return newPathParameterError(pathKey,
		fmt.Sprintf("Path %q has a malformed template: %v", pathKey, err),
		"Balance every '{' in the path with a matching '}', and give every template variable a name and, after ':', a pattern",
		keyNode)
}

func unmatchedParameterError(pathKey, method string, param pathParam, keyNode *yaml.Node) *liberrors.ValidationError {
	node := keyNode
	if param.node != nil {
		node = param.node
	}
	reason := fmt.Sprintf("The 'path' parameter %q defined in %q does not match any template variable in the path",
		param.name, pathKey)
	if method != "" {
		reason = fmt.Sprintf("The 'path' parameter %q defined in the %s operation of %q does not match any template variable in the path",
			param.name, method, pathKey)
	}
	return newPathParameterError(pathKey, reason,
		fmt.Sprintf("Remove the %q parameter, or add a matching {%s} template variable to the path", param.name, param.name),
		node)
}

func newPathParameterError(pathKey, reason, howToFix string, node *yaml.Node) *liberrors.ValidationError {
	err := &liberrors.ValidationError{
		ValidationType:    helpers.Schema,
		ValidationSubType: helpers.DocumentValidation,
		Message:           "OpenAPI document validation failed",
		Reason:            reason,
		HowToFix:          howToFix,
		Context:           buildJSONPointer([]string{"paths", pathKey}),
	}
	if node != nil {
		err.SpecLine = node.Line
		err.SpecCol = node.Column
	}
	return err
}
