// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package oas

import (
	"log/slog"
	"math"

	"github.com/doitintl/terraform-plugin-codegen-openapi/internal/mapper/attrmapper"
	"github.com/doitintl/terraform-plugin-codegen-openapi/internal/mapper/frameworkvalidators"
	"github.com/doitintl/terraform-plugin-codegen-openapi/internal/mapper/util"
	"github.com/hashicorp/terraform-plugin-codegen-spec/schema"
)

func (s *OASSchema) BuildNumberResource(name string, computability schema.ComputedOptionalRequired) (attrmapper.ResourceAttribute, *SchemaError) {
	if s.Format == util.OAS_format_double || s.Format == util.OAS_format_float {
		result := &attrmapper.ResourceFloat64Attribute{
			Name:                     name,
			ComputedOptionalRequired: computability,
			DeprecationMessage:       s.GetDeprecationMessage(),
			Description:              s.GetDescription(),
		}

		if s.Schema.Default != nil && !s.GlobalSchemaOpts.IgnoreDefaults {
			var staticDefault float64
			if err := s.Schema.Default.Decode(&staticDefault); err == nil {
				if computability == schema.Required {
					result.ComputedOptionalRequired = schema.ComputedOptional
				}

				result.Default = &schema.Float64Default{
					Static: &staticDefault,
				}
			}
		}

		if computability != schema.Computed {
			result.Validators = s.GetFloatValidators()
		}

		return result, nil
	}

	return &attrmapper.ResourceNumberAttribute{
		Name:                     name,
		ComputedOptionalRequired: computability,
		DeprecationMessage:       s.GetDeprecationMessage(),
		Description:              s.GetDescription(),
	}, nil
}

func (s *OASSchema) BuildNumberDataSource(name string, computability schema.ComputedOptionalRequired) (attrmapper.DataSourceAttribute, *SchemaError) {
	if s.Format == util.OAS_format_double || s.Format == util.OAS_format_float {
		result := &attrmapper.DataSourceFloat64Attribute{
			Name:                     name,
			ComputedOptionalRequired: computability,
			DeprecationMessage:       s.GetDeprecationMessage(),
			Description:              s.GetDescription(),
		}

		if computability != schema.Computed {
			result.Validators = s.GetFloatValidators()
		}

		return result, nil
	}
	result := &attrmapper.DataSourceNumberAttribute{
		Name:                     name,
		ComputedOptionalRequired: computability,
		DeprecationMessage:       s.GetDeprecationMessage(),
		Description:              s.GetDescription(),
	}

	return result, nil
}

func (s *OASSchema) BuildNumberProvider(name string, optionalOrRequired schema.OptionalRequired) (attrmapper.ProviderAttribute, *SchemaError) {
	if s.Format == util.OAS_format_double || s.Format == util.OAS_format_float {
		result := &attrmapper.ProviderFloat64Attribute{
			Name:               name,
			OptionalRequired:   optionalOrRequired,
			DeprecationMessage: s.GetDeprecationMessage(),
			Description:        s.GetDescription(),
			Validators:         s.GetFloatValidators(),
		}

		return result, nil
	}
	result := &attrmapper.ProviderNumberAttribute{
		Name:               name,
		OptionalRequired:   optionalOrRequired,
		DeprecationMessage: s.GetDeprecationMessage(),
		Description:        s.GetDescription(),
	}

	return result, nil
}

func (s *OASSchema) BuildNumberElementType() (schema.ElementType, *SchemaError) {
	if s.Format == util.OAS_format_double || s.Format == util.OAS_format_float {
		return schema.ElementType{
			Float64: &schema.Float64Type{},
		}, nil
	}

	return schema.ElementType{
		Number: &schema.NumberType{},
	}, nil
}

func (s *OASSchema) GetFloatValidators() []schema.Float64Validator {
	var result []schema.Float64Validator

	if len(s.Schema.Enum) > 0 {
		var enum []float64

		for _, valueNode := range s.Schema.Enum {
			// A nullable enum lists null (OpenAPI 3.0 requires it), but Terraform represents null as an unset value,
			// not an allowed one. Decoding null would otherwise yield the zero value.
			if valueNode.ShortTag() == "!!null" {
				continue
			}

			var value float64
			if err := valueNode.Decode(&value); err != nil {
				// could consider error/panic here to notify developers
				continue
			}

			enum = append(enum, value)
		}

		customValidator := frameworkvalidators.Float64ValidatorOneOf(enum)

		if customValidator != nil {
			result = append(result, schema.Float64Validator{
				Custom: customValidator,
			})
		}
	}

	minVal, hasMin, minExcl, maxVal, hasMax, maxExcl := s.resolveFloat64Bounds()

	if hasMin && hasMax {
		if minVal <= maxVal {
			result = append(result, schema.Float64Validator{
				Custom: frameworkvalidators.Float64ValidatorBetween(minVal, maxVal),
			})
		} else {
			result = append(result,
				schema.Float64Validator{
					Custom: frameworkvalidators.Float64ValidatorAtLeast(minVal),
				},
				schema.Float64Validator{
					Custom: frameworkvalidators.Float64ValidatorAtMost(maxVal),
				},
			)
		}
	} else if hasMin {
		result = append(result, schema.Float64Validator{
			Custom: frameworkvalidators.Float64ValidatorAtLeast(minVal),
		})
	} else if hasMax {
		result = append(result, schema.Float64Validator{
			Custom: frameworkvalidators.Float64ValidatorAtMost(maxVal),
		})
	}

	var excluded []float64
	if hasMin && minExcl {
		excluded = append(excluded, minVal)
	}
	if hasMax && maxExcl && (!hasMin || !minExcl || maxVal != minVal) {
		excluded = append(excluded, maxVal)
	}
	if noneOfValidator := frameworkvalidators.Float64ValidatorNoneOf(excluded); noneOfValidator != nil {
		result = append(result, schema.Float64Validator{
			Custom: noneOfValidator,
		})
	}

	return result
}

func (s *OASSchema) resolveFloat64Bounds() (minVal float64, hasMin, minExcl bool, maxVal float64, hasMax, maxExcl bool) {
	if s.Schema.Minimum != nil {
		excl := s.Schema.ExclusiveMinimum != nil && s.Schema.ExclusiveMinimum.IsA() && s.Schema.ExclusiveMinimum.A
		minVal, hasMin, minExcl = mergeFloatLowerBound(minVal, hasMin, minExcl, *s.Schema.Minimum, excl)
	}
	if s.Schema.ExclusiveMinimum != nil && s.Schema.ExclusiveMinimum.IsB() {
		minVal, hasMin, minExcl = mergeFloatLowerBound(minVal, hasMin, minExcl, s.Schema.ExclusiveMinimum.B, true)
	}

	if s.Schema.Maximum != nil {
		excl := s.Schema.ExclusiveMaximum != nil && s.Schema.ExclusiveMaximum.IsA() && s.Schema.ExclusiveMaximum.A
		maxVal, hasMax, maxExcl = mergeFloatUpperBound(maxVal, hasMax, maxExcl, *s.Schema.Maximum, excl)
	}
	if s.Schema.ExclusiveMaximum != nil && s.Schema.ExclusiveMaximum.IsB() {
		maxVal, hasMax, maxExcl = mergeFloatUpperBound(maxVal, hasMax, maxExcl, s.Schema.ExclusiveMaximum.B, true)
	}

	return minVal, hasMin, minExcl, maxVal, hasMax, maxExcl
}

func mergeFloatLowerBound(cur float64, hasCur, curExcl bool, cand float64, candExcl bool) (float64, bool, bool) {
	if math.IsNaN(cand) || math.IsInf(cand, -1) {
		return cur, hasCur, curExcl
	}
	if math.IsInf(cand, 1) {
		slog.Warn("skipping float64 minimum validator: bound is +Inf")
		return cur, hasCur, curExcl
	}
	if !hasCur || cand > cur || (cand == cur && candExcl && !curExcl) {
		return cand, true, candExcl
	}
	return cur, hasCur, curExcl
}

func mergeFloatUpperBound(cur float64, hasCur, curExcl bool, cand float64, candExcl bool) (float64, bool, bool) {
	if math.IsNaN(cand) || math.IsInf(cand, 1) {
		return cur, hasCur, curExcl
	}
	if math.IsInf(cand, -1) {
		slog.Warn("skipping float64 maximum validator: bound is -Inf")
		return cur, hasCur, curExcl
	}
	if !hasCur || cand < cur || (cand == cur && candExcl && !curExcl) {
		return cand, true, candExcl
	}
	return cur, hasCur, curExcl
}
