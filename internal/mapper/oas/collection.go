// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package oas

import (
	"errors"

	"github.com/doitintl/terraform-plugin-codegen-openapi/internal/mapper/attrmapper"
	"github.com/doitintl/terraform-plugin-codegen-openapi/internal/mapper/frameworkvalidators"
	"github.com/doitintl/terraform-plugin-codegen-openapi/internal/mapper/util"
	"github.com/doitintl/terraform-plugin-codegen-spec/schema"
)

func (s *OASSchema) BuildCollectionResource(name string, computability schema.ComputedOptionalRequired) (attrmapper.ResourceAttribute, *SchemaError) {
	if !s.Schema.Items.IsA() {
		return nil, s.SchemaErrorFromProperty(errors.New("invalid array items property, doesn't have a schema"), name)
	}

	schemaOpts := SchemaOpts{
		Ignores: s.SchemaOpts.Ignores,
	}
	itemSchema, err := BuildSchema(s.Schema.Items.A, schemaOpts, s.GlobalSchemaOpts)
	if err != nil {
		return nil, s.NestSchemaError(err, name)
	}

	// If the items schema is a map (i.e. additionalProperties set to a schema), it cannot be a NestedAttribute
	if itemSchema.Type == util.OAS_type_object && !itemSchema.IsMap() {
		itemSchema.checkWriteOnlyElement()
		objectAttributes, err := itemSchema.BuildResourceAttributes()
		if err != nil {
			return nil, s.NestSchemaError(err, name)
		}

		if s.Format == util.TF_format_set {
			result := &attrmapper.ResourceSetNestedAttribute{
				Name: name,
				NestedObject: attrmapper.ResourceNestedAttributeObject{
					Attributes: objectAttributes,
				},
				ComputedOptionalRequired: computability,
				DeprecationMessage:       s.GetDeprecationMessage(),
				Description:              s.GetDescription(),
			}

			if computability != schema.Computed {
				result.Validators = s.getSetValidators(nil)
			}

			return result, nil
		}

		result := &attrmapper.ResourceListNestedAttribute{
			Name: name,
			NestedObject: attrmapper.ResourceNestedAttributeObject{
				Attributes: objectAttributes,
			},
			ComputedOptionalRequired: computability,
			DeprecationMessage:       s.GetDeprecationMessage(),
			Description:              s.GetDescription(),
		}

		if computability != schema.Computed {
			result.Validators = s.getListValidators(nil)
		}

		return result, nil
	}

	elemType, err := itemSchema.BuildElementType()
	if err != nil {
		return nil, s.NestSchemaError(err, name)
	}

	if s.Format == util.TF_format_set {
		result := &attrmapper.ResourceSetAttribute{
			Name:                     name,
			ElementType:              elemType,
			ComputedOptionalRequired: computability,
			DeprecationMessage:       s.GetDeprecationMessage(),
			Description:              s.GetDescription(),
		}

		if computability != schema.Computed {
			result.Validators = s.getSetValidators(itemSchema)
		}

		return result, nil
	}

	result := &attrmapper.ResourceListAttribute{
		Name:                     name,
		ElementType:              elemType,
		ComputedOptionalRequired: computability,
		DeprecationMessage:       s.GetDeprecationMessage(),
		Description:              s.GetDescription(),
	}

	if computability != schema.Computed {
		result.Validators = s.getListValidators(itemSchema)
	}

	return result, nil
}

func (s *OASSchema) BuildCollectionDataSource(name string, computability schema.ComputedOptionalRequired) (attrmapper.DataSourceAttribute, *SchemaError) {
	if !s.Schema.Items.IsA() {
		return nil, s.SchemaErrorFromProperty(errors.New("invalid array items property, doesn't have a schema"), name)
	}

	schemaOpts := SchemaOpts{
		Ignores: s.SchemaOpts.Ignores,
	}
	itemSchema, err := BuildSchema(s.Schema.Items.A, schemaOpts, s.GlobalSchemaOpts)
	if err != nil {
		return nil, s.NestSchemaError(err, name)
	}

	// If the items schema is a map (i.e. additionalProperties set to a schema), it cannot be a NestedAttribute
	if itemSchema.Type == util.OAS_type_object && !itemSchema.IsMap() {
		objectAttributes, err := itemSchema.BuildDataSourceAttributes()
		if err != nil {
			return nil, s.NestSchemaError(err, name)
		}

		if s.Format == util.TF_format_set {

			result := &attrmapper.DataSourceSetNestedAttribute{
				Name: name,
				NestedObject: attrmapper.DataSourceNestedAttributeObject{
					Attributes: objectAttributes,
				},
				ComputedOptionalRequired: computability,
				DeprecationMessage:       s.GetDeprecationMessage(),
				Description:              s.GetDescription(),
			}

			if computability != schema.Computed {
				result.Validators = s.getSetValidators(nil)
			}

			return result, nil
		}

		result := &attrmapper.DataSourceListNestedAttribute{
			Name: name,
			NestedObject: attrmapper.DataSourceNestedAttributeObject{
				Attributes: objectAttributes,
			},
			ComputedOptionalRequired: computability,
			DeprecationMessage:       s.GetDeprecationMessage(),
			Description:              s.GetDescription(),
		}

		if computability != schema.Computed {
			result.Validators = s.getListValidators(nil)
		}

		return result, nil
	}

	elemType, err := itemSchema.BuildElementType()
	if err != nil {
		return nil, s.NestSchemaError(err, name)
	}

	if s.Format == util.TF_format_set {

		result := &attrmapper.DataSourceSetAttribute{
			Name:                     name,
			ElementType:              elemType,
			ComputedOptionalRequired: computability,
			DeprecationMessage:       s.GetDeprecationMessage(),
			Description:              s.GetDescription(),
		}

		if computability != schema.Computed {
			result.Validators = s.getSetValidators(itemSchema)
		}

		return result, nil
	}

	result := &attrmapper.DataSourceListAttribute{
		Name:                     name,
		ElementType:              elemType,
		ComputedOptionalRequired: computability,
		DeprecationMessage:       s.GetDeprecationMessage(),
		Description:              s.GetDescription(),
	}

	if computability != schema.Computed {
		result.Validators = s.getListValidators(itemSchema)
	}

	return result, nil
}

func (s *OASSchema) BuildCollectionProvider(name string, optionalOrRequired schema.OptionalRequired) (attrmapper.ProviderAttribute, *SchemaError) {
	if !s.Schema.Items.IsA() {
		return nil, s.SchemaErrorFromProperty(errors.New("invalid array items property, doesn't have a schema"), name)
	}

	schemaOpts := SchemaOpts{
		Ignores: s.SchemaOpts.Ignores,
	}
	itemSchema, err := BuildSchema(s.Schema.Items.A, schemaOpts, s.GlobalSchemaOpts)
	if err != nil {
		return nil, s.NestSchemaError(err, name)
	}

	// If the items schema is a map (i.e. additionalProperties set to a schema), it cannot be a NestedAttribute
	if itemSchema.Type == util.OAS_type_object && !itemSchema.IsMap() {
		objectAttributes, err := itemSchema.BuildProviderAttributes()
		if err != nil {
			return nil, s.NestSchemaError(err, name)
		}

		if s.Format == util.TF_format_set {

			result := &attrmapper.ProviderSetNestedAttribute{
				Name: name,
				NestedObject: attrmapper.ProviderNestedAttributeObject{
					Attributes: objectAttributes,
				},
				OptionalRequired:   optionalOrRequired,
				DeprecationMessage: s.GetDeprecationMessage(),
				Description:        s.GetDescription(),
				Validators:         s.getSetValidators(nil),
			}

			return result, nil
		}

		result := &attrmapper.ProviderListNestedAttribute{
			Name: name,
			NestedObject: attrmapper.ProviderNestedAttributeObject{
				Attributes: objectAttributes,
			},
			OptionalRequired:   optionalOrRequired,
			DeprecationMessage: s.GetDeprecationMessage(),
			Description:        s.GetDescription(),
			Validators:         s.getListValidators(nil),
		}

		return result, nil
	}

	elemType, err := itemSchema.BuildElementType()
	if err != nil {
		return nil, s.NestSchemaError(err, name)
	}

	if s.Format == util.TF_format_set {
		result := &attrmapper.ProviderSetAttribute{
			Name:               name,
			ElementType:        elemType,
			OptionalRequired:   optionalOrRequired,
			DeprecationMessage: s.GetDeprecationMessage(),
			Description:        s.GetDescription(),
			Validators:         s.getSetValidators(itemSchema),
		}

		return result, nil
	}

	result := &attrmapper.ProviderListAttribute{
		Name:               name,
		ElementType:        elemType,
		OptionalRequired:   optionalOrRequired,
		DeprecationMessage: s.GetDeprecationMessage(),
		Description:        s.GetDescription(),
		Validators:         s.getListValidators(itemSchema),
	}

	return result, nil
}

func (s *OASSchema) BuildCollectionElementType() (schema.ElementType, *SchemaError) {
	if !s.Schema.Items.IsA() {
		return schema.ElementType{}, SchemaErrorFromNode(errors.New("invalid array type for nested elem array, doesn't have a schema"), s.Schema, Items)
	}

	schemaOpts := SchemaOpts{
		Ignores: s.SchemaOpts.Ignores,
	}
	itemSchema, err := BuildSchema(s.Schema.Items.A, schemaOpts, s.GlobalSchemaOpts)
	if err != nil {
		return schema.ElementType{}, err
	}

	elemType, err := itemSchema.BuildElementType()
	if err != nil {
		return schema.ElementType{}, err
	}

	if s.Format == util.TF_format_set {
		return schema.ElementType{
			Set: &schema.SetType{
				ElementType: elemType,
			},
		}, nil
	}

	return schema.ElementType{
		List: &schema.ListType{
			ElementType: elemType,
		},
	}, nil
}

var (
	listElementValidatorWrappers = elementValidatorWrappers{
		strings:  frameworkvalidators.ListValidatorValueStringsAre,
		int64s:   frameworkvalidators.ListValidatorValueInt64sAre,
		float64s: frameworkvalidators.ListValidatorValueFloat64sAre,
		lists:    frameworkvalidators.ListValidatorValueListsAre,
		sets:     frameworkvalidators.ListValidatorValueSetsAre,
		maps:     frameworkvalidators.ListValidatorValueMapsAre,
	}

	setElementValidatorWrappers = elementValidatorWrappers{
		strings:  frameworkvalidators.SetValidatorValueStringsAre,
		int64s:   frameworkvalidators.SetValidatorValueInt64sAre,
		float64s: frameworkvalidators.SetValidatorValueFloat64sAre,
		lists:    frameworkvalidators.SetValidatorValueListsAre,
		sets:     frameworkvalidators.SetValidatorValueSetsAre,
		maps:     frameworkvalidators.SetValidatorValueMapsAre,
	}
)

func (s *OASSchema) buildItemSchema() *OASSchema {
	if s.Schema.Items == nil || !s.Schema.Items.IsA() {
		return nil
	}

	schemaOpts := SchemaOpts{
		Ignores: s.SchemaOpts.Ignores,
	}
	itemSchema, err := BuildSchema(s.Schema.Items.A, schemaOpts, s.GlobalSchemaOpts)
	if err != nil {
		return nil
	}

	return itemSchema
}

func (s *OASSchema) GetListValidators() []schema.ListValidator {
	return s.getListValidators(s.buildItemSchema())
}

func (s *OASSchema) getListValidators(itemSchema *OASSchema) []schema.ListValidator {
	var result []schema.ListValidator

	minItems := s.Schema.MinItems
	maxItems := s.Schema.MaxItems

	if minItems != nil && maxItems != nil {
		result = append(result, schema.ListValidator{
			Custom: frameworkvalidators.ListValidatorSizeBetween(*minItems, *maxItems),
		})
	} else if minItems != nil {
		result = append(result, schema.ListValidator{
			Custom: frameworkvalidators.ListValidatorSizeAtLeast(*minItems),
		})
	} else if maxItems != nil {
		result = append(result, schema.ListValidator{
			Custom: frameworkvalidators.ListValidatorSizeAtMost(*maxItems),
		})
	}

	if s.Schema.UniqueItems != nil && *s.Schema.UniqueItems {
		result = append(result, schema.ListValidator{
			Custom: frameworkvalidators.ListValidatorUniqueValues(),
		})
	}

	// OpenAPI 3.1 items only applies to elements after prefixItems, whereas Value*Are checks
	// every list element, so skip item validators when prefixItems are declared.
	if itemSchema != nil && len(s.Schema.PrefixItems) == 0 {
		if elemValidator := itemSchema.buildElementValidator(listElementValidatorWrappers); elemValidator != nil {
			result = append(result, schema.ListValidator{
				Custom: elemValidator,
			})
		}
	}

	return result
}

func (s *OASSchema) GetSetValidators() []schema.SetValidator {
	return s.getSetValidators(s.buildItemSchema())
}

func (s *OASSchema) getSetValidators(itemSchema *OASSchema) []schema.SetValidator {
	var result []schema.SetValidator

	minItems := s.Schema.MinItems
	maxItems := s.Schema.MaxItems

	if minItems != nil && maxItems != nil {
		result = append(result, schema.SetValidator{
			Custom: frameworkvalidators.SetValidatorSizeBetween(*minItems, *maxItems),
		})
	} else if minItems != nil {
		result = append(result, schema.SetValidator{
			Custom: frameworkvalidators.SetValidatorSizeAtLeast(*minItems),
		})
	} else if maxItems != nil {
		result = append(result, schema.SetValidator{
			Custom: frameworkvalidators.SetValidatorSizeAtMost(*maxItems),
		})
	}

	// OpenAPI 3.1 items only applies to elements after prefixItems, whereas Value*Are checks
	// every set element, so skip item validators when prefixItems are declared.
	if itemSchema != nil && len(s.Schema.PrefixItems) == 0 {
		if elemValidator := itemSchema.buildElementValidator(setElementValidatorWrappers); elemValidator != nil {
			result = append(result, schema.SetValidator{
				Custom: elemValidator,
			})
		}
	}

	return result
}
