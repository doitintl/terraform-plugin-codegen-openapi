// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package oas

import (
	"context"
	"fmt"

	"github.com/doitintl/terraform-plugin-codegen-openapi/internal/mapper/attrmapper"
	"github.com/doitintl/terraform-plugin-codegen-openapi/internal/mapper/util"
	"github.com/doitintl/terraform-plugin-codegen-spec/schema"
	"github.com/pb33f/libopenapi/datamodel/high/base"
	"github.com/pb33f/libopenapi/orderedmap"
)

func (s *OASSchema) BuildResourceAttributes() (attrmapper.ResourceAttributes, *SchemaError) {
	objectAttributes := attrmapper.ResourceAttributes{}
	// Keep inspecting request properties after an error. Otherwise an unsupported
	// field earlier in sort order can hide a later write-only PATCH annotation.
	var firstErr *SchemaError

	sortedProperties := orderedmap.SortAlpha(s.Schema.Properties)
	for pair := range orderedmap.Iterate(context.TODO(), sortedProperties) {
		name := pair.Key()

		if s.IsPropertyIgnored(name) {
			continue
		}

		attribute, err := s.buildResourceProperty(name, pair.Value())
		if err != nil {
			if s.GlobalSchemaOpts.RequestProperties == nil {
				return nil, err
			}
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		objectAttributes = append(objectAttributes, attribute)
	}

	if firstErr != nil {
		return nil, firstErr
	}
	return objectAttributes, nil
}

func (s *OASSchema) buildResourceProperty(name string, proxy *base.SchemaProxy) (attrmapper.ResourceAttribute, *SchemaError) {
	opts := s.GlobalSchemaOpts
	if opts.RequestProperties != nil {
		opts.RequestProperties = opts.RequestProperties.property(name)
	}
	prop := opts.RequestProperties
	child, err := BuildSchema(proxy, SchemaOpts{Ignores: s.GetIgnoresForNested(name)}, opts)
	if err != nil {
		if prop != nil {
			prop.observe(proxy.Schema())
		}
		return nil, s.NestSchemaError(err, name)
	}

	if prop != nil {
		prop.observe(child.Schema)
	}
	mode := s.GetComputability(name)
	attribute, err := child.BuildResourceAttribute(name, mode)
	if err != nil {
		return nil, err
	}
	if prop != nil {
		prop.record(attribute, mode)
	}
	return attribute, nil
}

func (s *OASSchema) BuildResourceAttribute(name string, computability schema.ComputedOptionalRequired) (attrmapper.ResourceAttribute, *SchemaError) {
	if util.TerraformIdentifier(name) == "" {
		return nil, s.SchemaErrorFromProperty(fmt.Errorf("'%s' cannot be converted to a valid Terraform identifier", name), name)
	}

	switch s.Type {
	case util.OAS_type_string:
		return s.BuildStringResource(name, computability)
	case util.OAS_type_integer:
		return s.BuildIntegerResource(name, computability)
	case util.OAS_type_number:
		return s.BuildNumberResource(name, computability)
	case util.OAS_type_boolean:
		return s.BuildBoolResource(name, computability)
	case util.OAS_type_array:
		return s.BuildCollectionResource(name, computability)
	case util.OAS_type_object:
		if s.IsMap() {
			return s.BuildMapResource(name, computability)
		}
		if s.IsFreeformObject() {
			return s.BuildFreeformResource(name, computability)
		}
		return s.BuildSingleNestedResource(name, computability)
	default:
		return nil, s.SchemaErrorFromProperty(fmt.Errorf("invalid schema type '%s'", s.Type), name)
	}
}

func (s *OASSchema) BuildDataSourceAttributes() (attrmapper.DataSourceAttributes, *SchemaError) {
	objectAttributes := attrmapper.DataSourceAttributes{}

	sortedProperties := orderedmap.SortAlpha(s.Schema.Properties)
	for pair := range orderedmap.Iterate(context.TODO(), sortedProperties) {
		name := pair.Key()

		if s.IsPropertyIgnored(name) {
			continue
		}

		pProxy := pair.Value()
		schemaOpts := SchemaOpts{
			Ignores: s.GetIgnoresForNested(name),
		}

		pSchema, err := BuildSchema(pProxy, schemaOpts, s.GlobalSchemaOpts)
		if err != nil {
			return nil, s.NestSchemaError(err, name)
		}

		attribute, err := pSchema.BuildDataSourceAttribute(name, s.GetComputability(name))
		if err != nil {
			return nil, err
		}

		objectAttributes = append(objectAttributes, attribute)
	}

	return objectAttributes, nil
}

func (s *OASSchema) BuildDataSourceAttribute(name string, computability schema.ComputedOptionalRequired) (attrmapper.DataSourceAttribute, *SchemaError) {
	if util.TerraformIdentifier(name) == "" {
		return nil, s.SchemaErrorFromProperty(fmt.Errorf("'%s' cannot be converted to a valid Terraform identifier", name), name)
	}

	switch s.Type {
	case util.OAS_type_string:
		return s.BuildStringDataSource(name, computability)
	case util.OAS_type_integer:
		return s.BuildIntegerDataSource(name, computability)
	case util.OAS_type_number:
		return s.BuildNumberDataSource(name, computability)
	case util.OAS_type_boolean:
		return s.BuildBoolDataSource(name, computability)
	case util.OAS_type_array:
		return s.BuildCollectionDataSource(name, computability)
	case util.OAS_type_object:
		if s.IsMap() {
			return s.BuildMapDataSource(name, computability)
		}
		if s.IsFreeformObject() {
			return s.BuildFreeformDataSource(name, computability)
		}
		return s.BuildSingleNestedDataSource(name, computability)
	default:
		return nil, s.SchemaErrorFromProperty(fmt.Errorf("invalid schema type '%s'", s.Type), name)
	}
}

func (s *OASSchema) BuildProviderAttributes() (attrmapper.ProviderAttributes, *SchemaError) {
	objectAttributes := attrmapper.ProviderAttributes{}

	sortedProperties := orderedmap.SortAlpha(s.Schema.Properties)
	for pair := range orderedmap.Iterate(context.TODO(), sortedProperties) {
		name := pair.Key()

		if s.IsPropertyIgnored(name) {
			continue
		}

		pProxy := pair.Value()
		schemaOpts := SchemaOpts{
			Ignores: s.GetIgnoresForNested(name),
		}

		pSchema, err := BuildSchema(pProxy, schemaOpts, s.GlobalSchemaOpts)
		if err != nil {
			return nil, s.NestSchemaError(err, name)
		}

		attribute, err := pSchema.BuildProviderAttribute(name, s.GetOptionalOrRequired(name))
		if err != nil {
			return nil, err
		}

		objectAttributes = append(objectAttributes, attribute)
	}

	return objectAttributes, nil
}

func (s *OASSchema) BuildProviderAttribute(name string, optionalOrRequired schema.OptionalRequired) (attrmapper.ProviderAttribute, *SchemaError) {
	if util.TerraformIdentifier(name) == "" {
		return nil, s.SchemaErrorFromProperty(fmt.Errorf("'%s' cannot be converted to a valid Terraform identifier", name), name)
	}

	switch s.Type {
	case util.OAS_type_string:
		return s.BuildStringProvider(name, optionalOrRequired)
	case util.OAS_type_integer:
		return s.BuildIntegerProvider(name, optionalOrRequired)
	case util.OAS_type_number:
		return s.BuildNumberProvider(name, optionalOrRequired)
	case util.OAS_type_boolean:
		return s.BuildBoolProvider(name, optionalOrRequired)
	case util.OAS_type_array:
		return s.BuildCollectionProvider(name, optionalOrRequired)
	case util.OAS_type_object:
		if s.IsMap() {
			return s.BuildMapProvider(name, optionalOrRequired)
		}
		if s.IsFreeformObject() {
			return s.BuildFreeformProvider(name, optionalOrRequired)
		}
		return s.BuildSingleNestedProvider(name, optionalOrRequired)
	default:
		return nil, s.SchemaErrorFromProperty(fmt.Errorf("invalid schema type '%s'", s.Type), name)
	}
}
