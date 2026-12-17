// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package frameworkvalidators

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-codegen-spec/code"
	"github.com/hashicorp/terraform-plugin-codegen-spec/schema"
)

const (
	// StringValidatorPackage is the name of the string validation package in
	// the framework validators module.
	StringValidatorPackage = "stringvalidator"
)

var (
	// StringValidatorCodeImport is a single allocation of the framework
	// validators module stringvalidator package import.
	StringValidatorCodeImport code.Import = CodeImport(StringValidatorPackage)
)

// StringValidatorUTF8LengthAtLeast returns a custom validator mapped to the
// stringvalidator package UTF8LengthAtLeast function, which counts Unicode
// characters (code points) as JSON Schema minLength/maxLength define, not bytes.
func StringValidatorUTF8LengthAtLeast(minimum int64) *schema.CustomValidator {
	var schemaDefinition strings.Builder

	schemaDefinition.WriteString(StringValidatorPackage)
	schemaDefinition.WriteString(".UTF8LengthAtLeast(")
	schemaDefinition.WriteString(strconv.FormatInt(minimum, 10))
	schemaDefinition.WriteString(")")

	return &schema.CustomValidator{
		Imports: []code.Import{
			StringValidatorCodeImport,
		},
		SchemaDefinition: schemaDefinition.String(),
	}
}

// StringValidatorUTF8LengthAtMost returns a custom validator mapped to the
// stringvalidator package UTF8LengthAtMost function, which counts Unicode
// characters (code points) as JSON Schema minLength/maxLength define, not bytes.
func StringValidatorUTF8LengthAtMost(maximum int64) *schema.CustomValidator {
	var schemaDefinition strings.Builder

	schemaDefinition.WriteString(StringValidatorPackage)
	schemaDefinition.WriteString(".UTF8LengthAtMost(")
	schemaDefinition.WriteString(strconv.FormatInt(maximum, 10))
	schemaDefinition.WriteString(")")

	return &schema.CustomValidator{
		Imports: []code.Import{
			StringValidatorCodeImport,
		},
		SchemaDefinition: schemaDefinition.String(),
	}
}

// StringValidatorUTF8LengthBetween returns a custom validator mapped to the
// stringvalidator package UTF8LengthBetween function, which counts Unicode
// characters (code points) as JSON Schema minLength/maxLength define, not bytes.
func StringValidatorUTF8LengthBetween(minimum, maximum int64) *schema.CustomValidator {
	var schemaDefinition strings.Builder

	schemaDefinition.WriteString(StringValidatorPackage)
	schemaDefinition.WriteString(".UTF8LengthBetween(")
	schemaDefinition.WriteString(strconv.FormatInt(minimum, 10))
	schemaDefinition.WriteString(", ")
	schemaDefinition.WriteString(strconv.FormatInt(maximum, 10))
	schemaDefinition.WriteString(")")

	return &schema.CustomValidator{
		Imports: []code.Import{
			StringValidatorCodeImport,
		},
		SchemaDefinition: schemaDefinition.String(),
	}
}

// StringValidatorOneOf returns a custom validator mapped to the stringvalidator
// package OneOf function. If the values are nil or empty, nil is returned.
func StringValidatorOneOf(values []string) *schema.CustomValidator {
	if len(values) == 0 {
		return nil
	}

	var schemaDefinition strings.Builder

	schemaDefinition.WriteString(StringValidatorPackage)
	schemaDefinition.WriteString(".OneOf(\n")

	for _, value := range values {
		schemaDefinition.WriteString(strconv.Quote(value) + ",\n")
	}

	schemaDefinition.WriteString(")")

	return &schema.CustomValidator{
		Imports: []code.Import{
			StringValidatorCodeImport,
		},
		SchemaDefinition: schemaDefinition.String(),
	}
}

// StringValidatorRegexMatches returns a custom validator mapped to the
// stringvalidator package RegexMatches function. If pattern is not valid Go
// RE2 regular expression syntax, nil is returned so generated providers do not
// panic during schema construction.
func StringValidatorRegexMatches(pattern, message string) *schema.CustomValidator {
	if _, err := regexp.Compile(pattern); err != nil {
		return nil
	}

	var schemaDefinition strings.Builder

	schemaDefinition.WriteString(StringValidatorPackage)
	schemaDefinition.WriteString(".RegexMatches(")
	schemaDefinition.WriteString("regexp.MustCompile(")
	schemaDefinition.WriteString(strconv.Quote(pattern))
	schemaDefinition.WriteString(")")
	schemaDefinition.WriteString(", ")
	schemaDefinition.WriteString(strconv.Quote(message))
	schemaDefinition.WriteString(")")

	return &schema.CustomValidator{
		Imports: []code.Import{
			{
				Path: "regexp",
			},
			StringValidatorCodeImport,
		},
		SchemaDefinition: schemaDefinition.String(),
	}
}
