// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package oas

import (
	"log/slog"
	"math"
	"math/big"

	"github.com/doitintl/terraform-plugin-codegen-openapi/internal/mapper/attrmapper"
	"github.com/doitintl/terraform-plugin-codegen-openapi/internal/mapper/frameworkvalidators"
	"github.com/hashicorp/terraform-plugin-codegen-spec/schema"
	"github.com/pb33f/go-yaml"
	lowbase "github.com/pb33f/libopenapi/datamodel/low/base"
)

func (s *OASSchema) BuildIntegerResource(name string, computability schema.ComputedOptionalRequired) (attrmapper.ResourceAttribute, *SchemaError) {
	result := &attrmapper.ResourceInt64Attribute{
		Name:                     name,
		ComputedOptionalRequired: computability,
		DeprecationMessage:       s.GetDeprecationMessage(),
		Description:              s.GetDescription(),
	}

	if s.Schema.Default != nil && !s.GlobalSchemaOpts.IgnoreDefaults {
		var staticDefault int64
		if err := s.Schema.Default.Decode(&staticDefault); err == nil {
			if computability == schema.Required {
				result.ComputedOptionalRequired = schema.ComputedOptional
			}

			result.Default = &schema.Int64Default{
				Static: &staticDefault,
			}
		}
	}

	if computability != schema.Computed {
		result.Validators = s.GetIntegerValidators()
	}

	return result, nil
}

func (s *OASSchema) BuildIntegerDataSource(name string, computability schema.ComputedOptionalRequired) (attrmapper.DataSourceAttribute, *SchemaError) {
	result := &attrmapper.DataSourceInt64Attribute{
		Name:                     name,
		ComputedOptionalRequired: computability,
		DeprecationMessage:       s.GetDeprecationMessage(),
		Description:              s.GetDescription(),
	}

	if computability != schema.Computed {
		result.Validators = s.GetIntegerValidators()
	}

	return result, nil
}

func (s *OASSchema) BuildIntegerProvider(name string, optionalOrRequired schema.OptionalRequired) (attrmapper.ProviderAttribute, *SchemaError) {
	result := &attrmapper.ProviderInt64Attribute{
		Name:               name,
		OptionalRequired:   optionalOrRequired,
		DeprecationMessage: s.GetDeprecationMessage(),
		Description:        s.GetDescription(),
		Validators:         s.GetIntegerValidators(),
	}

	return result, nil
}

func (s *OASSchema) BuildIntegerElementType() (schema.ElementType, *SchemaError) {
	return schema.ElementType{
		Int64: &schema.Int64Type{},
	}, nil
}

func (s *OASSchema) GetIntegerValidators() []schema.Int64Validator {
	var result []schema.Int64Validator

	if len(s.Schema.Enum) > 0 {
		var enum []int64

		for _, valueNode := range s.Schema.Enum {
			// A nullable enum lists null (OpenAPI 3.0 requires it), but Terraform represents null as an unset value,
			// not an allowed one. Decoding null would otherwise yield the zero value.
			if valueNode.ShortTag() == "!!null" {
				continue
			}

			var value int64
			if err := valueNode.Decode(&value); err != nil {
				// could consider error/panic here to notify developers
				continue
			}

			enum = append(enum, value)
		}

		customValidator := frameworkvalidators.Int64ValidatorOneOf(enum)

		if customValidator != nil {
			result = append(result, schema.Int64Validator{
				Custom: customValidator,
			})
		}
	}

	minInt, hasMin, maxInt, hasMax := s.resolveInt64Bounds()
	if hasMin && hasMax {
		if minInt <= maxInt {
			result = append(result, schema.Int64Validator{
				Custom: frameworkvalidators.Int64ValidatorBetween(minInt, maxInt),
			})
		} else {
			result = append(result,
				schema.Int64Validator{
					Custom: frameworkvalidators.Int64ValidatorAtLeast(minInt),
				},
				schema.Int64Validator{
					Custom: frameworkvalidators.Int64ValidatorAtMost(maxInt),
				},
			)
		}
	} else if hasMin {
		result = append(result, schema.Int64Validator{
			Custom: frameworkvalidators.Int64ValidatorAtLeast(minInt),
		})
	} else if hasMax {
		result = append(result, schema.Int64Validator{
			Custom: frameworkvalidators.Int64ValidatorAtMost(maxInt),
		})
	}

	return result
}

func (s *OASSchema) resolveInt64Bounds() (minInt int64, hasMin bool, maxInt int64, hasMax bool) {
	lowSchema := s.Schema.GoLow()

	var lowerBound *big.Int
	var lowerPosInf bool

	if s.Schema.Minimum != nil {
		exclusive := s.Schema.ExclusiveMinimum != nil && s.Schema.ExclusiveMinimum.IsA() && s.Schema.ExclusiveMinimum.A
		var lowNode *yaml.Node
		var lowVal float64
		var hasLow bool
		if lowSchema != nil && !lowSchema.Minimum.IsEmpty() {
			lowNode = lowSchema.Minimum.ValueNode
			lowVal = lowSchema.Minimum.Value
			hasLow = true
		}
		lowerBound, lowerPosInf = applyIntegerLowerBound(lowerBound, lowerPosInf, *s.Schema.Minimum, lowNode, lowVal, hasLow, exclusive)
	}

	if s.Schema.ExclusiveMinimum != nil && s.Schema.ExclusiveMinimum.IsB() {
		lowNode, lowVal, hasLow := lowExclusiveMinFloat(lowSchema)
		lowerBound, lowerPosInf = applyIntegerLowerBound(lowerBound, lowerPosInf, s.Schema.ExclusiveMinimum.B, lowNode, lowVal, hasLow, true)
	}

	var upperBound *big.Int
	var upperNegInf bool

	if s.Schema.Maximum != nil {
		exclusive := s.Schema.ExclusiveMaximum != nil && s.Schema.ExclusiveMaximum.IsA() && s.Schema.ExclusiveMaximum.A
		var lowNode *yaml.Node
		var lowVal float64
		var hasLow bool
		if lowSchema != nil && !lowSchema.Maximum.IsEmpty() {
			lowNode = lowSchema.Maximum.ValueNode
			lowVal = lowSchema.Maximum.Value
			hasLow = true
		}
		upperBound, upperNegInf = applyIntegerUpperBound(upperBound, upperNegInf, *s.Schema.Maximum, lowNode, lowVal, hasLow, exclusive)
	}

	if s.Schema.ExclusiveMaximum != nil && s.Schema.ExclusiveMaximum.IsB() {
		lowNode, lowVal, hasLow := lowExclusiveMaxFloat(lowSchema)
		upperBound, upperNegInf = applyIntegerUpperBound(upperBound, upperNegInf, s.Schema.ExclusiveMaximum.B, lowNode, lowVal, hasLow, true)
	}

	minInt64Big := big.NewInt(math.MinInt64)
	maxInt64Big := big.NewInt(math.MaxInt64)

	if lowerPosInf {
		slog.Warn("skipping integer minimum validator: bound exceeds int64 range", "bound", "+Inf")
	} else if lowerBound != nil {
		if lowerBound.Cmp(maxInt64Big) > 0 {
			slog.Warn("skipping integer minimum validator: bound exceeds int64 range", "bound", lowerBound.String())
		} else if lowerBound.Cmp(minInt64Big) >= 0 {
			minInt = lowerBound.Int64()
			hasMin = true
		}
	}

	if upperNegInf {
		slog.Warn("skipping integer maximum validator: bound exceeds int64 range", "bound", "-Inf")
	} else if upperBound != nil {
		if upperBound.Cmp(minInt64Big) < 0 {
			slog.Warn("skipping integer maximum validator: bound exceeds int64 range", "bound", upperBound.String())
		} else if upperBound.Cmp(maxInt64Big) <= 0 {
			maxInt = upperBound.Int64()
			hasMax = true
		}
	}

	return minInt, hasMin, maxInt, hasMax
}

func lowExclusiveMinFloat(lowSchema *lowbase.Schema) (*yaml.Node, float64, bool) {
	if lowSchema == nil || lowSchema.ExclusiveMinimum.IsEmpty() || lowSchema.ExclusiveMinimum.Value == nil || !lowSchema.ExclusiveMinimum.Value.IsB() {
		return nil, 0, false
	}
	return lowSchema.ExclusiveMinimum.ValueNode, lowSchema.ExclusiveMinimum.Value.B, true
}

func lowExclusiveMaxFloat(lowSchema *lowbase.Schema) (*yaml.Node, float64, bool) {
	if lowSchema == nil || lowSchema.ExclusiveMaximum.IsEmpty() || lowSchema.ExclusiveMaximum.Value == nil || !lowSchema.ExclusiveMaximum.Value.IsB() {
		return nil, 0, false
	}
	return lowSchema.ExclusiveMaximum.ValueNode, lowSchema.ExclusiveMaximum.Value.B, true
}

func applyIntegerLowerBound(cur *big.Int, curPosInf bool, highVal float64, lowNode *yaml.Node, lowVal float64, hasLow bool, exclusive bool) (*big.Int, bool) {
	if curPosInf {
		return nil, true
	}
	r, posInf, negInf := ratFromBound(highVal, lowNode, lowVal, hasLow)
	if posInf {
		return nil, true
	}
	if negInf || r == nil {
		return cur, false
	}
	cand := integerLowerFromRat(r, exclusive)
	if cur == nil || cand.Cmp(cur) > 0 {
		return cand, false
	}
	return cur, false
}

func applyIntegerUpperBound(cur *big.Int, curNegInf bool, highVal float64, lowNode *yaml.Node, lowVal float64, hasLow bool, exclusive bool) (*big.Int, bool) {
	if curNegInf {
		return nil, true
	}
	r, posInf, negInf := ratFromBound(highVal, lowNode, lowVal, hasLow)
	if negInf {
		return nil, true
	}
	if posInf || r == nil {
		return cur, false
	}
	cand := integerUpperFromRat(r, exclusive)
	if cur == nil || cand.Cmp(cur) < 0 {
		return cand, false
	}
	return cur, false
}

func ratFromBound(highVal float64, lowNode *yaml.Node, lowVal float64, hasLow bool) (rat *big.Rat, posInf, negInf bool) {
	if math.IsNaN(highVal) {
		return nil, false, false
	}
	if math.IsInf(highVal, 1) {
		return nil, true, false
	}
	if math.IsInf(highVal, -1) {
		return nil, false, true
	}
	// When the parsed YAML/JSON node matches the high-level float64 value, parse the original
	// literal so 64-bit integer limits like 9223372036854775807 are not rounded by float64.
	if hasLow && lowNode != nil && lowNode.Value != "" && lowVal == highVal {
		if r, ok := new(big.Rat).SetString(lowNode.Value); ok {
			return r, false, false
		}
	}
	return new(big.Rat).SetFloat64(highVal), false, false
}

func integerLowerFromRat(r *big.Rat, exclusive bool) *big.Int {
	floor, rem := new(big.Int).DivMod(new(big.Int).Set(r.Num()), r.Denom(), new(big.Int))
	if exclusive || rem.Sign() > 0 {
		return floor.Add(floor, big.NewInt(1))
	}
	return floor
}

func integerUpperFromRat(r *big.Rat, exclusive bool) *big.Int {
	floor, rem := new(big.Int).DivMod(new(big.Int).Set(r.Num()), r.Denom(), new(big.Int))
	if exclusive && rem.Sign() == 0 {
		return floor.Sub(floor, big.NewInt(1))
	}
	return floor
}
