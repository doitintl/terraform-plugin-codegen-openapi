// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package oas

import (
	"github.com/pb33f/go-yaml"
	high "github.com/pb33f/libopenapi/datamodel/high/v3"
	"github.com/pb33f/libopenapi/utils"
)

// ParameterDescription returns the description at the reference site when the
// OpenAPI version supports it, otherwise the resolved parameter description.
func ParameterDescription(param *high.Parameter) string {
	lowParam := param.GoLow()
	if lowParam == nil || lowParam.Reference == nil || !lowParam.IsReference() {
		return param.Description
	}
	if version, ok := lowParam.GetIndex().ResolveDocumentVersion(); !ok || version < 3.1 {
		return param.Description
	}

	// libopenapi's high-level description comes from the referenced component.
	// Read only a sibling of $ref, not any nested description.
	if ref := lowParam.GetReferenceNode(); ref != nil && ref.Kind == yaml.MappingNode {
		for i := 0; i+1 < len(ref.Content); i += 2 {
			if ref.Content[i].Value != "description" {
				continue
			}
			if value := utils.NodeAlias(ref.Content[i+1]); value != nil && value.Kind == yaml.ScalarNode && value.ShortTag() == "!!str" {
				return value.Value
			}
			break
		}
	}
	return param.Description
}
