// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package oas

import (
	"log/slog"

	"github.com/doitintl/terraform-plugin-codegen-openapi/internal/mapper/attrmapper"
	"github.com/doitintl/terraform-plugin-codegen-openapi/internal/mapper/frameworkvalidators"
	"github.com/hashicorp/terraform-plugin-codegen-spec/schema"
)

func (s *OASSchema) BuildStringResource(name string, computability schema.ComputedOptionalRequired) (attrmapper.ResourceAttribute, *SchemaError) {
	result := &attrmapper.ResourceStringAttribute{
		Name:                     name,
		ComputedOptionalRequired: computability,
		DeprecationMessage:       s.GetDeprecationMessage(),
		Description:              s.GetDescription(),
		Sensitive:                s.IsSensitive(),
	}

	if s.Schema.Default != nil && !s.GlobalSchemaOpts.IgnoreDefaults {
		var staticDefault string
		if err := s.Schema.Default.Decode(&staticDefault); err == nil {
			if computability == schema.Required {
				result.ComputedOptionalRequired = schema.ComputedOptional
			}

			result.Default = &schema.StringDefault{
				Static: &staticDefault,
			}
		}
	}

	if computability != schema.Computed {
		result.Validators = s.GetStringValidators()
	}

	return result, nil
}

func (s *OASSchema) BuildStringDataSource(name string, computability schema.ComputedOptionalRequired) (attrmapper.DataSourceAttribute, *SchemaError) {
	result := &attrmapper.DataSourceStringAttribute{
		Name:                     name,
		ComputedOptionalRequired: computability,
		DeprecationMessage:       s.GetDeprecationMessage(),
		Description:              s.GetDescription(),
		Sensitive:                s.IsSensitive(),
	}

	if computability != schema.Computed {
		result.Validators = s.GetStringValidators()
	}

	return result, nil
}

func (s *OASSchema) BuildStringProvider(name string, optionalOrRequired schema.OptionalRequired) (attrmapper.ProviderAttribute, *SchemaError) {
	result := &attrmapper.ProviderStringAttribute{
		Name:               name,
		OptionalRequired:   optionalOrRequired,
		DeprecationMessage: s.GetDeprecationMessage(),
		Description:        s.GetDescription(),
		Sensitive:          s.IsSensitive(),
		Validators:         s.GetStringValidators(),
	}

	return result, nil
}

func (s *OASSchema) BuildStringElementType() (schema.ElementType, *SchemaError) {
	return schema.ElementType{
		String: &schema.StringType{},
	}, nil
}

func (s *OASSchema) GetStringValidators() []schema.StringValidator {
	var result []schema.StringValidator

	if len(s.Schema.Enum) > 0 {
		var enum []string

		for _, valueNode := range s.Schema.Enum {
			// A nullable enum lists null (OpenAPI 3.0 requires it), but Terraform represents null as an unset value,
			// not an allowed one. Decoding null would otherwise yield the zero value.
			if valueNode.ShortTag() == "!!null" {
				continue
			}

			var value string
			if err := valueNode.Decode(&value); err != nil {
				// could consider error/panic here to notify developers
				continue
			}

			enum = append(enum, value)
		}

		customValidator := frameworkvalidators.StringValidatorOneOf(enum)

		if customValidator != nil {
			result = append(result, schema.StringValidator{
				Custom: customValidator,
			})
		}
	}

	// minLength, maxLength, and pattern in JSON Schema apply only to string instances.
	// When a schema represents a stringable union (e.g. [string, integer] or oneOf string/integer),
	// numeric or boolean values are serialized as strings and would be wrongly rejected by string-only checks.
	if s.isStringableMultiType {
		return result
	}

	minLength := s.Schema.MinLength
	maxLength := s.Schema.MaxLength

	if minLength != nil && maxLength != nil {
		result = append(result, schema.StringValidator{
			Custom: frameworkvalidators.StringValidatorUTF8LengthBetween(*minLength, *maxLength),
		})
	} else if minLength != nil {
		result = append(result, schema.StringValidator{
			Custom: frameworkvalidators.StringValidatorUTF8LengthAtLeast(*minLength),
		})
	} else if maxLength != nil {
		result = append(result, schema.StringValidator{
			Custom: frameworkvalidators.StringValidatorUTF8LengthAtMost(*maxLength),
		})
	}

	if s.Schema.Pattern != "" {
		// Friendly regex message could be added later via configuration or
		// custom annotation.
		customValidator := frameworkvalidators.StringValidatorRegexMatches(s.Schema.Pattern, "")
		if customValidator == nil {
			slog.Warn("skipping pattern validator: unsupported Go regexp syntax", "pattern", s.Schema.Pattern)
		} else {
			result = append(result, schema.StringValidator{
				Custom: customValidator,
			})
		}
	}

	return result
}
