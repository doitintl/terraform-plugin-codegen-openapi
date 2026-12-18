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

func (s *OASSchema) BuildMapResource(name string, computability schema.ComputedOptionalRequired) (attrmapper.ResourceAttribute, *SchemaError) {
	// Maps are detected as `type: object`, with an `additionalProperties` field that is a schema. `additionalProperties` can
	// also be a boolean (which we should ignore and map to an SingleNestedAttribute), so calling functions should call s.IsMap() first.
	if !s.IsMap() {
		return nil, s.SchemaErrorFromProperty(errors.New("invalid map, additionalProperties doesn't have a valid schema"), name)
	}

	schemaOpts := SchemaOpts{
		Ignores: s.SchemaOpts.Ignores,
	}
	mapSchema, err := BuildSchema(s.Schema.AdditionalProperties.A, schemaOpts, s.GlobalSchemaOpts)
	if err != nil {
		return nil, s.NestSchemaError(err, name)
	}

	if mapSchema.Type == util.OAS_type_object {
		mapSchema.checkWriteOnlyElement()
		mapAttributes, err := mapSchema.BuildResourceAttributes()
		if err != nil {
			return nil, s.NestSchemaError(err, name)
		}
		result := &attrmapper.ResourceMapNestedAttribute{
			Name: name,
			NestedObject: attrmapper.ResourceNestedAttributeObject{
				Attributes: mapAttributes,
			},
			ComputedOptionalRequired: computability,
			DeprecationMessage:       s.GetDeprecationMessage(),
			Description:              s.GetDescription(),
		}

		if computability != schema.Computed {
			result.Validators = s.getMapValidators(nil)
		}

		return result, nil
	}

	elemType, err := mapSchema.BuildElementType()
	if err != nil {
		return nil, s.NestSchemaError(err, name)
	}

	result := &attrmapper.ResourceMapAttribute{
		Name:                     name,
		ElementType:              elemType,
		ComputedOptionalRequired: computability,
		DeprecationMessage:       s.GetDeprecationMessage(),
		Description:              s.GetDescription(),
	}

	if computability != schema.Computed {
		result.Validators = s.getMapValidators(mapSchema)
	}

	return result, nil
}

func (s *OASSchema) BuildMapDataSource(name string, computability schema.ComputedOptionalRequired) (attrmapper.DataSourceAttribute, *SchemaError) {
	// Maps are detected as `type: object`, with an `additionalProperties` field that is a schema. `additionalProperties` can
	// also be a boolean (which we should ignore and map to an SingleNestedAttribute), so calling functions should call s.IsMap() first.
	if !s.IsMap() {
		return nil, s.SchemaErrorFromProperty(errors.New("invalid map, additionalProperties doesn't have a valid schema"), name)
	}

	schemaOpts := SchemaOpts{
		Ignores: s.SchemaOpts.Ignores,
	}
	mapSchema, err := BuildSchema(s.Schema.AdditionalProperties.A, schemaOpts, s.GlobalSchemaOpts)
	if err != nil {
		return nil, s.NestSchemaError(err, name)
	}

	if mapSchema.Type == util.OAS_type_object {
		mapAttributes, err := mapSchema.BuildDataSourceAttributes()
		if err != nil {
			return nil, s.NestSchemaError(err, name)
		}

		result := &attrmapper.DataSourceMapNestedAttribute{
			Name: name,
			NestedObject: attrmapper.DataSourceNestedAttributeObject{
				Attributes: mapAttributes,
			},
			ComputedOptionalRequired: computability,
			DeprecationMessage:       s.GetDeprecationMessage(),
			Description:              s.GetDescription(),
		}

		if computability != schema.Computed {
			result.Validators = s.getMapValidators(nil)
		}

		return result, nil
	}

	elemType, err := mapSchema.BuildElementType()
	if err != nil {
		return nil, s.NestSchemaError(err, name)
	}

	result := &attrmapper.DataSourceMapAttribute{
		Name:                     name,
		ElementType:              elemType,
		ComputedOptionalRequired: computability,
		DeprecationMessage:       s.GetDeprecationMessage(),
		Description:              s.GetDescription(),
	}

	if computability != schema.Computed {
		result.Validators = s.getMapValidators(mapSchema)
	}

	return result, nil
}

func (s *OASSchema) BuildMapProvider(name string, optionalOrRequired schema.OptionalRequired) (attrmapper.ProviderAttribute, *SchemaError) {
	// Maps are detected as `type: object`, with an `additionalProperties` field that is a schema. `additionalProperties` can
	// also be a boolean (which we should ignore and map to an SingleNestedAttribute), so calling functions should call s.IsMap() first.
	if !s.IsMap() {
		return nil, s.SchemaErrorFromProperty(errors.New("invalid map, additionalProperties doesn't have a valid schema"), name)
	}

	schemaOpts := SchemaOpts{
		Ignores: s.SchemaOpts.Ignores,
	}
	mapSchema, err := BuildSchema(s.Schema.AdditionalProperties.A, schemaOpts, s.GlobalSchemaOpts)
	if err != nil {
		return nil, s.NestSchemaError(err, name)
	}

	if mapSchema.Type == util.OAS_type_object {
		mapAttributes, err := mapSchema.BuildProviderAttributes()
		if err != nil {
			return nil, s.NestSchemaError(err, name)
		}

		result := &attrmapper.ProviderMapNestedAttribute{
			Name: name,
			NestedObject: attrmapper.ProviderNestedAttributeObject{
				Attributes: mapAttributes,
			},
			OptionalRequired:   optionalOrRequired,
			DeprecationMessage: s.GetDeprecationMessage(),
			Description:        s.GetDescription(),
			Validators:         s.getMapValidators(nil),
		}

		return result, nil
	}

	elemType, err := mapSchema.BuildElementType()
	if err != nil {
		return nil, s.NestSchemaError(err, name)
	}

	result := &attrmapper.ProviderMapAttribute{
		Name:               name,
		ElementType:        elemType,
		OptionalRequired:   optionalOrRequired,
		DeprecationMessage: s.GetDeprecationMessage(),
		Description:        s.GetDescription(),
		Validators:         s.getMapValidators(mapSchema),
	}

	return result, nil
}

func (s *OASSchema) BuildMapElementType() (schema.ElementType, *SchemaError) {
	// Maps are detected as `type: object`, with an `additionalProperties` field that is a schema. `additionalProperties` can
	// also be a boolean (which we should ignore and map to an ObjectType), so calling functions should call s.IsMap() first.
	if !s.IsMap() {
		return schema.ElementType{}, SchemaErrorFromNode(errors.New("invalid map, additionalProperties doesn't have a valid schema"), s.Schema, AdditionalProperties)
	}

	schemaOpts := SchemaOpts{
		Ignores: s.SchemaOpts.Ignores,
	}
	mapSchema, err := BuildSchema(s.Schema.AdditionalProperties.A, schemaOpts, s.GlobalSchemaOpts)
	if err != nil {
		return schema.ElementType{}, err
	}

	elemType, err := mapSchema.BuildElementType()
	if err != nil {
		return schema.ElementType{}, err
	}

	return schema.ElementType{
		Map: &schema.MapType{
			ElementType: elemType,
		},
	}, nil
}

var mapElementValidatorWrappers = elementValidatorWrappers{
	strings:  frameworkvalidators.MapValidatorValueStringsAre,
	int64s:   frameworkvalidators.MapValidatorValueInt64sAre,
	float64s: frameworkvalidators.MapValidatorValueFloat64sAre,
	lists:    frameworkvalidators.MapValidatorValueListsAre,
	sets:     frameworkvalidators.MapValidatorValueSetsAre,
	maps:     frameworkvalidators.MapValidatorValueMapsAre,
}

func (s *OASSchema) buildMapValueSchema() *OASSchema {
	if !s.IsMap() {
		return nil
	}

	schemaOpts := SchemaOpts{
		Ignores: s.SchemaOpts.Ignores,
	}
	mapSchema, err := BuildSchema(s.Schema.AdditionalProperties.A, schemaOpts, s.GlobalSchemaOpts)
	if err != nil {
		return nil
	}

	return mapSchema
}

func (s *OASSchema) GetMapValidators() []schema.MapValidator {
	return s.getMapValidators(s.buildMapValueSchema())
}

func (s *OASSchema) getMapValidators(valueSchema *OASSchema) []schema.MapValidator {
	var result []schema.MapValidator

	minProperties := s.Schema.MinProperties
	maxProperties := s.Schema.MaxProperties

	if minProperties != nil && maxProperties != nil {
		result = append(result, schema.MapValidator{
			Custom: frameworkvalidators.MapValidatorSizeBetween(*minProperties, *maxProperties),
		})
	} else if minProperties != nil {
		result = append(result, schema.MapValidator{
			Custom: frameworkvalidators.MapValidatorSizeAtLeast(*minProperties),
		})
	} else if maxProperties != nil {
		result = append(result, schema.MapValidator{
			Custom: frameworkvalidators.MapValidatorSizeAtMost(*maxProperties),
		})
	}

	// OpenAPI additionalProperties only applies to keys not declared in properties or patternProperties;
	// Value*Are validates every map entry, so skip it when named/pattern keys are declared.
	hasDeclaredProperties := (s.Schema.Properties != nil && s.Schema.Properties.Len() > 0) ||
		(s.Schema.PatternProperties != nil && s.Schema.PatternProperties.Len() > 0)
	if valueSchema != nil && !hasDeclaredProperties {
		if elemValidator := valueSchema.buildElementValidator(mapElementValidatorWrappers); elemValidator != nil {
			result = append(result, schema.MapValidator{
				Custom: elemValidator,
			})
		}
	}

	return result
}
