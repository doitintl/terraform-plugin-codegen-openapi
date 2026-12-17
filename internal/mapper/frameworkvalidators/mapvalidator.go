// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package frameworkvalidators

import (
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-codegen-spec/code"
	"github.com/hashicorp/terraform-plugin-codegen-spec/schema"
)

const (
	// MapValidatorPackage is the name of the set validation package in
	// the framework validators module.
	MapValidatorPackage = "mapvalidator"
)

var (
	// MapValidatorCodeImport is a single allocation of the framework
	// validators module mapvalidator package import.
	MapValidatorCodeImport code.Import = CodeImport(MapValidatorPackage)
)

// MapValidatorSizeAtLeast returns a custom validator mapped to the
// Mapvalidator package SizeAtLeast function.
func MapValidatorSizeAtLeast(minimum int64) *schema.CustomValidator {
	var schemaDefinition strings.Builder

	schemaDefinition.WriteString(MapValidatorPackage)
	schemaDefinition.WriteString(".SizeAtLeast(")
	schemaDefinition.WriteString(strconv.FormatInt(minimum, 10))
	schemaDefinition.WriteString(")")

	return &schema.CustomValidator{
		Imports: []code.Import{
			MapValidatorCodeImport,
		},
		SchemaDefinition: schemaDefinition.String(),
	}
}

// MapValidatorSizeAtMost returns a custom validator mapped to the
// Mapvalidator package SizeAtMost function.
func MapValidatorSizeAtMost(maximum int64) *schema.CustomValidator {
	var schemaDefinition strings.Builder

	schemaDefinition.WriteString(MapValidatorPackage)
	schemaDefinition.WriteString(".SizeAtMost(")
	schemaDefinition.WriteString(strconv.FormatInt(maximum, 10))
	schemaDefinition.WriteString(")")

	return &schema.CustomValidator{
		Imports: []code.Import{
			MapValidatorCodeImport,
		},
		SchemaDefinition: schemaDefinition.String(),
	}
}

// MapValidatorSizeBetween returns a custom validator mapped to the
// Mapvalidator package SizeBetween function.
func MapValidatorSizeBetween(minimum, maximum int64) *schema.CustomValidator {
	var schemaDefinition strings.Builder

	schemaDefinition.WriteString(MapValidatorPackage)
	schemaDefinition.WriteString(".SizeBetween(")
	schemaDefinition.WriteString(strconv.FormatInt(minimum, 10))
	schemaDefinition.WriteString(", ")
	schemaDefinition.WriteString(strconv.FormatInt(maximum, 10))
	schemaDefinition.WriteString(")")

	return &schema.CustomValidator{
		Imports: []code.Import{
			MapValidatorCodeImport,
		},
		SchemaDefinition: schemaDefinition.String(),
	}
}

// MapValidatorValueStringsAre returns a custom validator mapped to the
// mapvalidator package ValueStringsAre function.
func MapValidatorValueStringsAre(elementValidators ...*schema.CustomValidator) *schema.CustomValidator {
	return wrapElementValidators(MapValidatorPackage, MapValidatorCodeImport, "ValueStringsAre", elementValidators)
}

// MapValidatorValueInt64sAre returns a custom validator mapped to the
// mapvalidator package ValueInt64sAre function.
func MapValidatorValueInt64sAre(elementValidators ...*schema.CustomValidator) *schema.CustomValidator {
	return wrapElementValidators(MapValidatorPackage, MapValidatorCodeImport, "ValueInt64sAre", elementValidators)
}

// MapValidatorValueFloat64sAre returns a custom validator mapped to the
// mapvalidator package ValueFloat64sAre function.
func MapValidatorValueFloat64sAre(elementValidators ...*schema.CustomValidator) *schema.CustomValidator {
	return wrapElementValidators(MapValidatorPackage, MapValidatorCodeImport, "ValueFloat64sAre", elementValidators)
}

// MapValidatorValueListsAre returns a custom validator mapped to the
// mapvalidator package ValueListsAre function.
func MapValidatorValueListsAre(elementValidators ...*schema.CustomValidator) *schema.CustomValidator {
	return wrapElementValidators(MapValidatorPackage, MapValidatorCodeImport, "ValueListsAre", elementValidators)
}

// MapValidatorValueSetsAre returns a custom validator mapped to the
// mapvalidator package ValueSetsAre function.
func MapValidatorValueSetsAre(elementValidators ...*schema.CustomValidator) *schema.CustomValidator {
	return wrapElementValidators(MapValidatorPackage, MapValidatorCodeImport, "ValueSetsAre", elementValidators)
}

// MapValidatorValueMapsAre returns a custom validator mapped to the
// mapvalidator package ValueMapsAre function.
func MapValidatorValueMapsAre(elementValidators ...*schema.CustomValidator) *schema.CustomValidator {
	return wrapElementValidators(MapValidatorPackage, MapValidatorCodeImport, "ValueMapsAre", elementValidators)
}
