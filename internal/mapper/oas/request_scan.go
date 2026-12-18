// SPDX-License-Identifier: MPL-2.0

package oas

import (
	"strings"

	"github.com/pb33f/libopenapi/datamodel/high/base"
	high "github.com/pb33f/libopenapi/datamodel/high/v3"
)

// RequestWriteOnlyPath inspects the selected request even when the mapper could
// not resolve its type or composition. An empty result means no annotation.
func RequestWriteOnlyPath(op *high.Operation, ignores []string) string {
	return findWriteOnly(mediaSchema(requestContent(op)), "", ignores, make(map[requestVisit]bool))
}

// References can be cyclic or reused with different ignored children.
type requestVisit struct {
	ref     string
	ignores string
}

func findWriteOnly(proxy *base.SchemaProxy, path string, ignores []string, seen map[requestVisit]bool) string {
	if proxy == nil {
		return ""
	}
	if proxy.IsReference() && !proxy.IsTransformedRefWithSiblings() {
		visit := requestVisit{proxy.GetReference(), strings.Join(ignores, "\x00")}
		if seen[visit] {
			return ""
		}
		seen[visit] = true
	}
	s := proxy.Schema()
	if s == nil {
		return ""
	}
	if s.WriteOnly != nil && *s.WriteOnly {
		if path == "" {
			return "request body"
		}
		return path
	}

	// A transformed reference's semantic allOf includes both the sibling
	// keywords and the referenced schema. Walk every branch without reducing it.
	if proxy.IsTransformedRefWithSiblings() {
		if semantic, err := proxy.BuildTransformedRefSemanticSchema(s); err == nil && semantic != nil {
			s = semantic
		}
	}
	for _, branches := range [][]*base.SchemaProxy{s.AllOf, s.AnyOf, s.OneOf, s.PrefixItems} {
		for _, branch := range branches {
			if found := findWriteOnly(branch, path, ignores, seen); found != "" {
				return found
			}
		}
	}
	for _, element := range []*base.DynamicValue[*base.SchemaProxy, bool]{s.Items, s.AdditionalProperties} {
		if element != nil && element.IsA() {
			if found := findWriteOnly(element.A, path, ignores, seen); found != "" {
				return found
			}
		}
	}
	parent := OASSchema{SchemaOpts: SchemaOpts{Ignores: ignores}}
	for name, child := range s.Properties.FromOldest() {
		if parent.IsPropertyIgnored(name) {
			continue
		}
		childPath := name
		if path != "" {
			childPath = path + "." + name
		}
		if found := findWriteOnly(child, childPath, parent.GetIgnoresForNested(name), seen); found != "" {
			return found
		}
	}
	return ""
}
