// Copyright 2023-2026 Princess Beef Heavy Industries, LLC / Dave Shanley
// SPDX-License-Identifier: MIT

package paths

import (
	"strings"

	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"

	"github.com/pb33f/libopenapi-validator/internal/operation"
)

// pathCandidate represents a potential path match with metadata for selection.
type pathCandidate struct {
	pathItem  *v3.PathItem
	path      string
	score     int
	hasMethod bool
}

// computeSpecificityScore calculates how specific a path template is.
// literal segments score higher than parameterized segments, ensuring
// "/pets/mine" is preferred over "/pets/{id}" per OpenAPI spec.
//
// scoring:
//   - literal segment: 1000 points
//   - parameter segment: 1 point
//
// this weighting ensures any path with more literal segments always wins,
// regardless of parameter positions.
func computeSpecificityScore(pathTemplate string) int {
	segments := strings.Split(pathTemplate, "/")
	score := 0

	for _, seg := range segments {
		if seg == "" {
			continue
		}
		if isParameterSegment(seg) {
			score += 1
		} else {
			score += 1000
		}
	}
	return score
}

// isParameterSegment returns true if the segment contains a path parameter.
// handles standard {param}, label {.param}, and exploded {param*} formats.
func isParameterSegment(seg string) bool {
	return strings.Contains(seg, "{") && strings.Contains(seg, "}")
}

// pathHasMethod checks if the PathItem has an operation for the given HTTP method.
func pathHasMethod(pathItem *v3.PathItem, method string) bool {
	return operation.ForMethod(pathItem, method) != nil
}

// selectMatches finds the best matching candidates in a single pass.
// returns the highest-scoring candidate with the method (or nil), and
// the highest-scoring candidate overall (for error reporting).
func selectMatches(candidates []pathCandidate) (withMethod, highest *pathCandidate) {
	for i := range candidates {
		c := &candidates[i]

		if c.hasMethod && (withMethod == nil || c.score > withMethod.score) {
			withMethod = c
		}

		if highest == nil || c.score > highest.score {
			highest = c
		}
	}
	return withMethod, highest
}
