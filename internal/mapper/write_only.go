// SPDX-License-Identifier: MPL-2.0

package mapper

import (
	"errors"
	"fmt"

	"github.com/doitintl/terraform-plugin-codegen-openapi/internal/mapper/frameworkvalidators"
	"github.com/doitintl/terraform-plugin-codegen-spec/resource"
	"github.com/doitintl/terraform-plugin-codegen-spec/schema"
)

// Write-only failures must reach the CLI even when other mapping errors are recoverable.
var errWriteOnly = errors.New("invalid write-only mapping")

// HasWriteOnly reports whether generated resources need IR version 0.2.
func HasWriteOnly(resources resource.Resources) bool {
	for _, r := range resources {
		if r.Schema != nil && hasWriteOnly(r.Schema.Attributes) {
			return true
		}
	}
	return false
}

func hasWriteOnly(attrs resource.Attributes) bool {
	for _, a := range attrs {
		if a.IsWriteOnly() {
			return true
		}
		if children := a.NestedAttributes(); children != nil && hasWriteOnly(*children) {
			return true
		}
	}
	return false
}

// Add companions after merging and name normalization. A write-only object is
// replaced as a unit, so its children never get their own stateful versions.
func addVersions(attrs resource.Attributes, prefix string) (resource.Attributes, error) {
	names := make(map[string]bool, len(attrs))
	for _, a := range attrs {
		names[a.Name] = true
	}

	result := make(resource.Attributes, 0, len(attrs))
	for _, a := range attrs {
		result = append(result, a)
		path := prefix + a.Name
		if a.IsWriteOnly() {
			name := a.Name + "_version"
			if names[name] {
				return nil, fmt.Errorf("%w: %s conflicts with generated attribute %s%s", errWriteOnly, path, prefix, name)
			}
			names[name] = true
			result = append(result, resource.Attribute{
				Name: name,
				Int64: &resource.Int64Attribute{
					ComputedOptionalRequired: a.Computability(),
					Description:              new(fmt.Sprintf("Start at 1 and increment this value whenever you change %s.", a.Name)),
					Validators:               schema.Int64Validators{{Custom: frameworkvalidators.Int64ValidatorAtLeast(1)}},
				},
			})
		} else if children := a.NestedAttributes(); children != nil {
			nested, err := addVersions(*children, path+".")
			if err != nil {
				return nil, err
			}
			*children = nested
		}
	}
	return result, nil
}
