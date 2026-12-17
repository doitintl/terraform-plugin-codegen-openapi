// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package frameworkvalidators

import (
	"slices"
	"strings"

	"github.com/hashicorp/terraform-plugin-codegen-spec/code"
	"github.com/hashicorp/terraform-plugin-codegen-spec/schema"
)

func wrapElementValidators(pkg string, pkgImport code.Import, fn string, elementValidators []*schema.CustomValidator) *schema.CustomValidator {
	var valid []*schema.CustomValidator
	for _, v := range elementValidators {
		if v != nil && v.SchemaDefinition != "" {
			valid = append(valid, v)
		}
	}
	if len(valid) == 0 {
		return nil
	}

	imports := []code.Import{pkgImport}
	var schemaDefinition strings.Builder

	schemaDefinition.WriteString(pkg)
	schemaDefinition.WriteString(".")
	schemaDefinition.WriteString(fn)
	schemaDefinition.WriteString("(\n")

	for _, v := range valid {
		schemaDefinition.WriteString(v.SchemaDefinition)
		schemaDefinition.WriteString(",\n")

		for _, imp := range v.Imports {
			if !slices.ContainsFunc(imports, func(existing code.Import) bool {
				return importsEqual(existing, imp)
			}) {
				imports = append(imports, imp)
			}
		}
	}

	schemaDefinition.WriteString(")")

	return &schema.CustomValidator{
		Imports:          imports,
		SchemaDefinition: schemaDefinition.String(),
	}
}

func importsEqual(a, b code.Import) bool {
	if a.Path != b.Path {
		return false
	}
	if a.Alias == nil && b.Alias == nil {
		return true
	}
	if a.Alias == nil || b.Alias == nil {
		return false
	}
	return *a.Alias == *b.Alias
}
