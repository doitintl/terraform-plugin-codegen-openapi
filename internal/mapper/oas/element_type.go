// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package oas

import (
	"fmt"

	"github.com/doitintl/terraform-plugin-codegen-openapi/internal/mapper/util"
	"github.com/doitintl/terraform-plugin-codegen-spec/schema"
)

type elementValidatorWrappers struct {
	strings  func(...*schema.CustomValidator) *schema.CustomValidator
	int64s   func(...*schema.CustomValidator) *schema.CustomValidator
	float64s func(...*schema.CustomValidator) *schema.CustomValidator
	lists    func(...*schema.CustomValidator) *schema.CustomValidator
	sets     func(...*schema.CustomValidator) *schema.CustomValidator
	maps     func(...*schema.CustomValidator) *schema.CustomValidator
}

func (s *OASSchema) buildElementValidator(w elementValidatorWrappers) *schema.CustomValidator {
	switch s.Type {
	case util.OAS_type_string:
		return w.strings(customStringValidators(s.GetStringValidators())...)
	case util.OAS_type_integer:
		return w.int64s(customInt64Validators(s.GetIntegerValidators())...)
	case util.OAS_type_number:
		if s.Format == util.OAS_format_double || s.Format == util.OAS_format_float {
			return w.float64s(customFloat64Validators(s.GetFloatValidators())...)
		}
	case util.OAS_type_array:
		if s.Format == util.TF_format_set {
			return w.sets(customSetValidators(s.GetSetValidators())...)
		}
		return w.lists(customListValidators(s.GetListValidators())...)
	case util.OAS_type_object:
		if s.IsMap() {
			return w.maps(customMapValidators(s.GetMapValidators())...)
		}
	}

	return nil
}

func customStringValidators(validators []schema.StringValidator) []*schema.CustomValidator {
	result := make([]*schema.CustomValidator, 0, len(validators))
	for _, v := range validators {
		if v.Custom != nil {
			result = append(result, v.Custom)
		}
	}
	return result
}

func customInt64Validators(validators []schema.Int64Validator) []*schema.CustomValidator {
	result := make([]*schema.CustomValidator, 0, len(validators))
	for _, v := range validators {
		if v.Custom != nil {
			result = append(result, v.Custom)
		}
	}
	return result
}

func customFloat64Validators(validators []schema.Float64Validator) []*schema.CustomValidator {
	result := make([]*schema.CustomValidator, 0, len(validators))
	for _, v := range validators {
		if v.Custom != nil {
			result = append(result, v.Custom)
		}
	}
	return result
}

func customListValidators(validators []schema.ListValidator) []*schema.CustomValidator {
	result := make([]*schema.CustomValidator, 0, len(validators))
	for _, v := range validators {
		if v.Custom != nil {
			result = append(result, v.Custom)
		}
	}
	return result
}

func customSetValidators(validators []schema.SetValidator) []*schema.CustomValidator {
	result := make([]*schema.CustomValidator, 0, len(validators))
	for _, v := range validators {
		if v.Custom != nil {
			result = append(result, v.Custom)
		}
	}
	return result
}

func customMapValidators(validators []schema.MapValidator) []*schema.CustomValidator {
	result := make([]*schema.CustomValidator, 0, len(validators))
	for _, v := range validators {
		if v.Custom != nil {
			result = append(result, v.Custom)
		}
	}
	return result
}

func (s *OASSchema) BuildElementType() (schema.ElementType, *SchemaError) {
	s.checkWriteOnlyElement()
	switch s.Type {
	case util.OAS_type_string:
		return s.BuildStringElementType()
	case util.OAS_type_integer:
		return s.BuildIntegerElementType()
	case util.OAS_type_number:
		return s.BuildNumberElementType()
	case util.OAS_type_boolean:
		return s.BuildBoolElementType()
	case util.OAS_type_array:
		return s.BuildCollectionElementType()
	case util.OAS_type_object:
		if s.IsMap() {
			return s.BuildMapElementType()
		}
		if s.IsFreeformObject() {
			return s.BuildFreeformElementType()
		}
		return s.BuildObjectElementType()

	default:
		return schema.ElementType{}, SchemaErrorFromNode(fmt.Errorf("invalid schema type '%s'", s.Type), s.Schema, Type)
	}
}
