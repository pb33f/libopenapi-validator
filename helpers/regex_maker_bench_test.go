// Copyright 2023-2026 Princess Beef Heavy Industries, LLC / Dave Shanley
// SPDX-License-Identifier: MIT

package helpers

import "testing"

// benchTemplates covers the path template shapes this library sees in real specs.
var benchTemplates = []struct {
	name string
	tpl  string
}{
	{"no_params", "/health/live"},
	{"one_default_param", "/users/{id}"},
	{"one_custom_pattern", "/users/{id:[0-9a-f-]{36}}"},
	{"many_params", "/orgs/{org}/repos/{repo}/pulls/{pull}/files/{file}"},
	{"odata_style", "/entities('{id}')"},
}

// BenchmarkGetRegexForPath measures the stateless compile: every call
// compiles the template again. Validators avoid this with the per-validator
// regex cache, so this benchmark shows the cost the cache removes.
func BenchmarkGetRegexForPath(b *testing.B) {
	for _, bc := range benchTemplates {
		b.Run(bc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				r, err := GetRegexForPath(bc.tpl)
				if err != nil {
					b.Fatalf("unexpected error for %q: %v", bc.tpl, err)
				}
				if r == nil {
					b.Fatalf("nil regex for %q", bc.tpl)
				}
			}
		})
	}
}
