// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package oas_test

import (
	"math"
	"testing"

	"github.com/hashicorp/terraform-plugin-codegen-spec/code"
	"github.com/hashicorp/terraform-plugin-codegen-spec/schema"
	"github.com/pb33f/go-yaml"

	"github.com/doitintl/terraform-plugin-codegen-openapi/internal/mapper/attrmapper"
	"github.com/doitintl/terraform-plugin-codegen-openapi/internal/mapper/oas"

	"github.com/google/go-cmp/cmp"
	"github.com/pb33f/libopenapi"
	"github.com/pb33f/libopenapi/datamodel/high/base"
	"github.com/pb33f/libopenapi/orderedmap"
)

func TestBuildIntegerResource(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		schema             *base.Schema
		expectedAttributes attrmapper.ResourceAttributes
	}{
		"int64 attributes": {
			schema: &base.Schema{
				Type:     []string{"object"},
				Required: []string{"int64_prop_required"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"int64_prop": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"integer"},
						Description: "hey there! I'm an int64 type.",
					}),
					"int64_prop_required": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"integer"},
						Description: "hey there! I'm an int64 type, required.",
					}),
				}),
			},
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceInt64Attribute{
					Name:                     "int64_prop",
					ComputedOptionalRequired: schema.ComputedOptional,
					Description:              new("hey there! I'm an int64 type."),
				},
				&attrmapper.ResourceInt64Attribute{
					Name:                     "int64_prop_required",
					ComputedOptionalRequired: schema.Required,
					Description:              new("hey there! I'm an int64 type, required."),
				},
			},
		},
		"int64 attributes default": {
			schema: &base.Schema{
				Type:     []string{"object"},
				Required: []string{"int64_prop_required_default_non_zero"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"int64_prop_default_non_zero": base.CreateSchemaProxy(&base.Schema{
						Type:    []string{"integer"},
						Default: &yaml.Node{Kind: yaml.ScalarNode, Value: "123"},
					}),
					"int64_prop_default_zero": base.CreateSchemaProxy(&base.Schema{
						Type:    []string{"integer"},
						Default: &yaml.Node{Kind: yaml.ScalarNode, Value: "0"},
					}),
					"int64_prop_required_default_non_zero": base.CreateSchemaProxy(&base.Schema{
						Type:    []string{"integer"},
						Default: &yaml.Node{Kind: yaml.ScalarNode, Value: "123"},
					}),
				}),
			},
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceInt64Attribute{
					Name:                     "int64_prop_default_non_zero",
					ComputedOptionalRequired: schema.ComputedOptional,
					Default: &schema.Int64Default{
						Static: new(int64(123)),
					},
				},
				&attrmapper.ResourceInt64Attribute{
					Name:                     "int64_prop_default_zero",
					ComputedOptionalRequired: schema.ComputedOptional,
					Default: &schema.Int64Default{
						Static: new(int64(0)),
					},
				},
				&attrmapper.ResourceInt64Attribute{
					Name: "int64_prop_required_default_non_zero",
					// Intentionally not required due to default
					ComputedOptionalRequired: schema.ComputedOptional,
					Default: &schema.Int64Default{
						Static: new(int64(123)),
					},
				},
			},
		},
		"int64 attributes deprecated": {
			schema: &base.Schema{
				Type: []string{"object"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"int64_prop": base.CreateSchemaProxy(&base.Schema{
						Type:       []string{"integer"},
						Deprecated: new(true),
					}),
				}),
			},
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceInt64Attribute{
					Name:                     "int64_prop",
					ComputedOptionalRequired: schema.ComputedOptional,
					DeprecationMessage:       new("This attribute is deprecated."),
				},
			},
		},
		"list attributes with int64 element type": {
			schema: &base.Schema{
				Type:     []string{"object"},
				Required: []string{"int64_list_prop_required"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"int64_list_prop": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"array"},
						Description: "hey there! I'm a list of int64s.",
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type: []string{"integer"},
							}),
						},
					}),
					"int64_list_prop_required": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"array"},
						Description: "hey there! I'm a list of int64s, required.",
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type: []string{"integer"},
							}),
						},
					}),
				}),
			},
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceListAttribute{
					Name:                     "int64_list_prop",
					ComputedOptionalRequired: schema.ComputedOptional,
					Description:              new("hey there! I'm a list of int64s."),
					ElementType: schema.ElementType{
						Int64: &schema.Int64Type{},
					},
				},
				&attrmapper.ResourceListAttribute{
					Name:                     "int64_list_prop_required",
					ComputedOptionalRequired: schema.Required,
					Description:              new("hey there! I'm a list of int64s, required."),
					ElementType: schema.ElementType{
						Int64: &schema.Int64Type{},
					},
				},
			},
		},
		"validators": {
			schema: &base.Schema{
				Type:     []string{"object"},
				Required: []string{"int64_prop"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"int64_prop": base.CreateSchemaProxy(&base.Schema{
						Type: []string{"integer"},
						Enum: []*yaml.Node{
							{Kind: yaml.ScalarNode, Value: "1"},
							{Kind: yaml.ScalarNode, Value: "2"},
						},
					}),
				}),
			},
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceInt64Attribute{
					Name:                     "int64_prop",
					ComputedOptionalRequired: schema.Required,
					Validators: []schema.Int64Validator{
						{
							Custom: &schema.CustomValidator{
								Imports: []code.Import{
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/int64validator",
									},
								},
								SchemaDefinition: "int64validator.OneOf(\n1,\n2,\n)",
							},
						},
					},
				},
			},
		},
	}

	for name, testCase := range testCases {

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			schema := oas.OASSchema{Schema: testCase.schema}
			attributes, err := schema.BuildResourceAttributes()
			if err != nil {
				t.Fatalf("unexpected error: %s", err)
			}

			if diff := cmp.Diff(attributes, testCase.expectedAttributes); diff != "" {
				t.Errorf("unexpected difference: %s", diff)
			}
		})
	}
}

func TestBuildIntegerDataSource(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		schema             *base.Schema
		expectedAttributes attrmapper.DataSourceAttributes
	}{
		"int64 attributes": {
			schema: &base.Schema{
				Type:     []string{"object"},
				Required: []string{"int64_prop_required"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"int64_prop": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"integer"},
						Description: "hey there! I'm an int64 type.",
					}),
					"int64_prop_required": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"integer"},
						Description: "hey there! I'm an int64 type, required.",
					}),
				}),
			},
			expectedAttributes: attrmapper.DataSourceAttributes{
				&attrmapper.DataSourceInt64Attribute{
					Name:                     "int64_prop",
					ComputedOptionalRequired: schema.ComputedOptional,
					Description:              new("hey there! I'm an int64 type."),
				},
				&attrmapper.DataSourceInt64Attribute{
					Name:                     "int64_prop_required",
					ComputedOptionalRequired: schema.Required,
					Description:              new("hey there! I'm an int64 type, required."),
				},
			},
		},
		"int64 attributes deprecated": {
			schema: &base.Schema{
				Type: []string{"object"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"int64_prop": base.CreateSchemaProxy(&base.Schema{
						Type:       []string{"integer"},
						Deprecated: new(true),
					}),
				}),
			},
			expectedAttributes: attrmapper.DataSourceAttributes{
				&attrmapper.DataSourceInt64Attribute{
					Name:                     "int64_prop",
					ComputedOptionalRequired: schema.ComputedOptional,
					DeprecationMessage:       new("This attribute is deprecated."),
				},
			},
		},
		"list attributes with int64 element type": {
			schema: &base.Schema{
				Type:     []string{"object"},
				Required: []string{"int64_list_prop_required"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"int64_list_prop": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"array"},
						Description: "hey there! I'm a list of int64s.",
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type: []string{"integer"},
							}),
						},
					}),
					"int64_list_prop_required": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"array"},
						Description: "hey there! I'm a list of int64s, required.",
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type: []string{"integer"},
							}),
						},
					}),
				}),
			},
			expectedAttributes: attrmapper.DataSourceAttributes{
				&attrmapper.DataSourceListAttribute{
					Name:                     "int64_list_prop",
					ComputedOptionalRequired: schema.ComputedOptional,
					Description:              new("hey there! I'm a list of int64s."),
					ElementType: schema.ElementType{
						Int64: &schema.Int64Type{},
					},
				},
				&attrmapper.DataSourceListAttribute{
					Name:                     "int64_list_prop_required",
					ComputedOptionalRequired: schema.Required,
					Description:              new("hey there! I'm a list of int64s, required."),
					ElementType: schema.ElementType{
						Int64: &schema.Int64Type{},
					},
				},
			},
		},
		"validators": {
			schema: &base.Schema{
				Type:     []string{"object"},
				Required: []string{"int64_prop"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"int64_prop": base.CreateSchemaProxy(&base.Schema{
						Type: []string{"integer"},
						Enum: []*yaml.Node{
							{Kind: yaml.ScalarNode, Value: "1"},
							{Kind: yaml.ScalarNode, Value: "2"},
						},
					}),
				}),
			},
			expectedAttributes: attrmapper.DataSourceAttributes{
				&attrmapper.DataSourceInt64Attribute{
					Name:                     "int64_prop",
					ComputedOptionalRequired: schema.Required,
					Validators: []schema.Int64Validator{
						{
							Custom: &schema.CustomValidator{
								Imports: []code.Import{
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/int64validator",
									},
								},
								SchemaDefinition: "int64validator.OneOf(\n1,\n2,\n)",
							},
						},
					},
				},
			},
		},
	}

	for name, testCase := range testCases {

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			schema := oas.OASSchema{Schema: testCase.schema}
			attributes, err := schema.BuildDataSourceAttributes()
			if err != nil {
				t.Fatalf("unexpected error: %s", err)
			}

			if diff := cmp.Diff(attributes, testCase.expectedAttributes); diff != "" {
				t.Errorf("unexpected difference: %s", diff)
			}
		})
	}
}

func TestBuildIntegerProvider(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		schema             *base.Schema
		expectedAttributes attrmapper.ProviderAttributes
	}{
		"int64 attributes": {
			schema: &base.Schema{
				Type:     []string{"object"},
				Required: []string{"int64_prop_required"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"int64_prop": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"integer"},
						Description: "hey there! I'm an int64 type.",
					}),
					"int64_prop_required": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"integer"},
						Description: "hey there! I'm an int64 type, required.",
					}),
				}),
			},
			expectedAttributes: attrmapper.ProviderAttributes{
				&attrmapper.ProviderInt64Attribute{
					Name:             "int64_prop",
					OptionalRequired: schema.Optional,
					Description:      new("hey there! I'm an int64 type."),
				},
				&attrmapper.ProviderInt64Attribute{
					Name:             "int64_prop_required",
					OptionalRequired: schema.Required,
					Description:      new("hey there! I'm an int64 type, required."),
				},
			},
		},
		"int64 attributes deprecated": {
			schema: &base.Schema{
				Type: []string{"object"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"int64_prop": base.CreateSchemaProxy(&base.Schema{
						Type:       []string{"integer"},
						Deprecated: new(true),
					}),
				}),
			},
			expectedAttributes: attrmapper.ProviderAttributes{
				&attrmapper.ProviderInt64Attribute{
					Name:               "int64_prop",
					OptionalRequired:   schema.Optional,
					DeprecationMessage: new("This attribute is deprecated."),
				},
			},
		},
		"list attributes with int64 element type": {
			schema: &base.Schema{
				Type:     []string{"object"},
				Required: []string{"int64_list_prop_required"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"int64_list_prop": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"array"},
						Description: "hey there! I'm a list of int64s.",
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type: []string{"integer"},
							}),
						},
					}),
					"int64_list_prop_required": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"array"},
						Description: "hey there! I'm a list of int64s, required.",
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type: []string{"integer"},
							}),
						},
					}),
				}),
			},
			expectedAttributes: attrmapper.ProviderAttributes{
				&attrmapper.ProviderListAttribute{
					Name:             "int64_list_prop",
					OptionalRequired: schema.Optional,
					Description:      new("hey there! I'm a list of int64s."),
					ElementType: schema.ElementType{
						Int64: &schema.Int64Type{},
					},
				},
				&attrmapper.ProviderListAttribute{
					Name:             "int64_list_prop_required",
					OptionalRequired: schema.Required,
					Description:      new("hey there! I'm a list of int64s, required."),
					ElementType: schema.ElementType{
						Int64: &schema.Int64Type{},
					},
				},
			},
		},
		"validators": {
			schema: &base.Schema{
				Type:     []string{"object"},
				Required: []string{"int64_prop"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"int64_prop": base.CreateSchemaProxy(&base.Schema{
						Type: []string{"integer"},
						Enum: []*yaml.Node{
							{Kind: yaml.ScalarNode, Value: "1"},
							{Kind: yaml.ScalarNode, Value: "2"},
						},
					}),
				}),
			},
			expectedAttributes: attrmapper.ProviderAttributes{
				&attrmapper.ProviderInt64Attribute{
					Name:             "int64_prop",
					OptionalRequired: schema.Required,
					Validators: []schema.Int64Validator{
						{
							Custom: &schema.CustomValidator{
								Imports: []code.Import{
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/int64validator",
									},
								},
								SchemaDefinition: "int64validator.OneOf(\n1,\n2,\n)",
							},
						},
					},
				},
			},
		},
	}

	for name, testCase := range testCases {

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			schema := oas.OASSchema{Schema: testCase.schema}
			attributes, err := schema.BuildProviderAttributes()
			if err != nil {
				t.Fatalf("unexpected error: %s", err)
			}

			if diff := cmp.Diff(attributes, testCase.expectedAttributes); diff != "" {
				t.Errorf("unexpected difference: %s", diff)
			}
		})
	}
}

func TestGetIntegerValidators(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		schema   oas.OASSchema
		expected []schema.Int64Validator
	}{
		"none": {
			schema: oas.OASSchema{
				Schema: &base.Schema{
					Type: []string{"integer"},
				},
			},
			expected: nil,
		},
		"enum": {
			schema: oas.OASSchema{
				Schema: &base.Schema{
					Type: []string{"integer"},
					Enum: []*yaml.Node{
						{Kind: yaml.ScalarNode, Value: "1"},
						{Kind: yaml.ScalarNode, Value: "2"},
					},
				},
			},
			expected: []schema.Int64Validator{
				{
					Custom: &schema.CustomValidator{
						Imports: []code.Import{
							{
								Path: "github.com/hashicorp/terraform-plugin-framework-validators/int64validator",
							},
						},
						SchemaDefinition: "int64validator.OneOf(\n1,\n2,\n)",
					},
				},
			},
		},
		"enum-with-null": {
			schema: oas.OASSchema{
				Schema: &base.Schema{
					Type: []string{"integer"},
					Enum: []*yaml.Node{
						{Kind: yaml.ScalarNode, Value: "1"},
						{Kind: yaml.ScalarNode, Value: "2"},
						{Kind: yaml.ScalarNode, Tag: "!!null", Value: "null"},
					},
				},
			},
			expected: []schema.Int64Validator{
				{
					Custom: &schema.CustomValidator{
						Imports: []code.Import{
							{
								Path: "github.com/hashicorp/terraform-plugin-framework-validators/int64validator",
							},
						},
						SchemaDefinition: "int64validator.OneOf(\n1,\n2,\n)",
					},
				},
			},
		},
		"enum-only-null": {
			schema: oas.OASSchema{
				Schema: &base.Schema{
					Type: []string{"integer"},
					Enum: []*yaml.Node{
						{Kind: yaml.ScalarNode, Tag: "!!null", Value: "null"},
					},
				},
			},
			expected: nil,
		},
		"maximum": {
			schema: oas.OASSchema{
				Schema: &base.Schema{
					Type:    []string{"integer"},
					Maximum: new(float64(123)),
				},
			},
			expected: []schema.Int64Validator{
				{
					Custom: &schema.CustomValidator{
						Imports: []code.Import{
							{
								Path: "github.com/hashicorp/terraform-plugin-framework-validators/int64validator",
							},
						},
						SchemaDefinition: "int64validator.AtMost(123)",
					},
				},
			},
		},
		"maximum-and-minimum": {
			schema: oas.OASSchema{
				Schema: &base.Schema{
					Type:    []string{"integer"},
					Minimum: new(float64(123.2)),
					Maximum: new(float64(456.2)),
				},
			},
			expected: []schema.Int64Validator{
				{
					Custom: &schema.CustomValidator{
						Imports: []code.Import{
							{
								Path: "github.com/hashicorp/terraform-plugin-framework-validators/int64validator",
							},
						},
						SchemaDefinition: "int64validator.Between(124, 456)",
					},
				},
			},
		},
		"minimum-fractional-positive": {
			schema: oas.OASSchema{
				Schema: &base.Schema{
					Type:    []string{"integer"},
					Minimum: new(float64(1.5)),
				},
			},
			expected: []schema.Int64Validator{
				{
					Custom: &schema.CustomValidator{
						Imports: []code.Import{
							{
								Path: "github.com/hashicorp/terraform-plugin-framework-validators/int64validator",
							},
						},
						SchemaDefinition: "int64validator.AtLeast(2)",
					},
				},
			},
		},
		"maximum-fractional-negative": {
			schema: oas.OASSchema{
				Schema: &base.Schema{
					Type:    []string{"integer"},
					Maximum: new(float64(-1.5)),
				},
			},
			expected: []schema.Int64Validator{
				{
					Custom: &schema.CustomValidator{
						Imports: []code.Import{
							{
								Path: "github.com/hashicorp/terraform-plugin-framework-validators/int64validator",
							},
						},
						SchemaDefinition: "int64validator.AtMost(-2)",
					},
				},
			},
		},
		"minimum-and-maximum-fractional-symmetric": {
			schema: oas.OASSchema{
				Schema: &base.Schema{
					Type:    []string{"integer"},
					Minimum: new(float64(-1.5)),
					Maximum: new(float64(1.5)),
				},
			},
			expected: []schema.Int64Validator{
				{
					Custom: &schema.CustomValidator{
						Imports: []code.Import{
							{
								Path: "github.com/hashicorp/terraform-plugin-framework-validators/int64validator",
							},
						},
						SchemaDefinition: "int64validator.Between(-1, 1)",
					},
				},
			},
		},
		"minimum-and-maximum-fractional-inverted": {
			schema: oas.OASSchema{
				Schema: &base.Schema{
					Type:    []string{"integer"},
					Minimum: new(float64(1.5)),
					Maximum: new(float64(1.8)),
				},
			},
			expected: []schema.Int64Validator{
				{
					Custom: &schema.CustomValidator{
						Imports: []code.Import{
							{
								Path: "github.com/hashicorp/terraform-plugin-framework-validators/int64validator",
							},
						},
						SchemaDefinition: "int64validator.AtLeast(2)",
					},
				},
				{
					Custom: &schema.CustomValidator{
						Imports: []code.Import{
							{
								Path: "github.com/hashicorp/terraform-plugin-framework-validators/int64validator",
							},
						},
						SchemaDefinition: "int64validator.AtMost(1)",
					},
				},
			},
		},
		"minimum": {
			schema: oas.OASSchema{
				Schema: &base.Schema{
					Type:    []string{"integer"},
					Minimum: new(float64(123)),
				},
			},
			expected: []schema.Int64Validator{
				{
					Custom: &schema.CustomValidator{
						Imports: []code.Import{
							{
								Path: "github.com/hashicorp/terraform-plugin-framework-validators/int64validator",
							},
						},
						SchemaDefinition: "int64validator.AtLeast(123)",
					},
				},
			},
		},
		"maximum-float64-rounded-past-maxint64-omitted": {
			schema: oas.OASSchema{
				Schema: &base.Schema{
					Type:    []string{"integer"},
					Maximum: new(float64(math.MaxInt64)),
				},
			},
			expected: nil,
		},
		"minimum-exceeds-maxint64-omitted": {
			schema: oas.OASSchema{
				Schema: &base.Schema{
					Type:    []string{"integer"},
					Minimum: new(float64(math.MaxInt64)),
				},
			},
			expected: nil,
		},
		"exclusive-minimum-oas30-integer": {
			schema: oas.OASSchema{
				Schema: &base.Schema{
					Type:             []string{"integer"},
					Minimum:          new(float64(1)),
					ExclusiveMinimum: &base.DynamicValue[bool, float64]{N: 0, A: true},
				},
			},
			expected: []schema.Int64Validator{
				{
					Custom: &schema.CustomValidator{
						Imports: []code.Import{
							{
								Path: "github.com/hashicorp/terraform-plugin-framework-validators/int64validator",
							},
						},
						SchemaDefinition: "int64validator.AtLeast(2)",
					},
				},
			},
		},
		"exclusive-maximum-oas30-integer": {
			schema: oas.OASSchema{
				Schema: &base.Schema{
					Type:             []string{"integer"},
					Maximum:          new(float64(10)),
					ExclusiveMaximum: &base.DynamicValue[bool, float64]{N: 0, A: true},
				},
			},
			expected: []schema.Int64Validator{
				{
					Custom: &schema.CustomValidator{
						Imports: []code.Import{
							{
								Path: "github.com/hashicorp/terraform-plugin-framework-validators/int64validator",
							},
						},
						SchemaDefinition: "int64validator.AtMost(9)",
					},
				},
			},
		},
		"exclusive-fractional-bounds-oas30": {
			schema: oas.OASSchema{
				Schema: &base.Schema{
					Type:             []string{"integer"},
					Minimum:          new(1.5),
					Maximum:          new(1.5),
					ExclusiveMinimum: &base.DynamicValue[bool, float64]{N: 0, A: true},
					ExclusiveMaximum: &base.DynamicValue[bool, float64]{N: 0, A: true},
				},
			},
			expected: []schema.Int64Validator{
				{
					Custom: &schema.CustomValidator{
						Imports: []code.Import{
							{
								Path: "github.com/hashicorp/terraform-plugin-framework-validators/int64validator",
							},
						},
						SchemaDefinition: "int64validator.AtLeast(2)",
					},
				},
				{
					Custom: &schema.CustomValidator{
						Imports: []code.Import{
							{
								Path: "github.com/hashicorp/terraform-plugin-framework-validators/int64validator",
							},
						},
						SchemaDefinition: "int64validator.AtMost(1)",
					},
				},
			},
		},
		"exclusive-bounds-oas31-and-tighter-combination": {
			schema: oas.OASSchema{
				Schema: &base.Schema{
					Type:             []string{"integer"},
					Minimum:          new(float64(1)),
					ExclusiveMinimum: &base.DynamicValue[bool, float64]{N: 1, B: 5},
					ExclusiveMaximum: &base.DynamicValue[bool, float64]{N: 1, B: 10},
				},
			},
			expected: []schema.Int64Validator{
				{
					Custom: &schema.CustomValidator{
						Imports: []code.Import{
							{
								Path: "github.com/hashicorp/terraform-plugin-framework-validators/int64validator",
							},
						},
						SchemaDefinition: "int64validator.Between(6, 9)",
					},
				},
			},
		},
	}

	for name, testCase := range testCases {

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := testCase.schema.GetIntegerValidators()

			if diff := cmp.Diff(got, testCase.expected); diff != "" {
				t.Errorf("unexpected difference: %s", diff)
			}
		})
	}
}

func TestGetIntegerValidators_Int64LimitsFromYAML(t *testing.T) {
	t.Parallel()

	specYAML := `openapi: 3.1.0
info:
  title: int64 bounds
  version: "1.0"
components:
  schemas:
    ExactMaxInt64:
      type: integer
      format: int64
      maximum: 9223372036854775807
    ExactMinInt64:
      type: integer
      format: int64
      minimum: -9223372036854775808
    MinExceedsMaxInt64:
      type: integer
      format: int64
      minimum: 9223372036854775808
`
	doc, err := libopenapi.NewDocument([]byte(specYAML))
	if err != nil {
		t.Fatalf("unexpected error creating document: %v", err)
	}
	model, err := doc.BuildV3Model()
	if err != nil {
		t.Fatalf("unexpected error building v3 model: %v", err)
	}

	testCases := map[string]struct {
		schemaName string
		expected   []schema.Int64Validator
	}{
		"exact maxInt64 recovered from YAML node": {
			schemaName: "ExactMaxInt64",
			expected: []schema.Int64Validator{
				{
					Custom: &schema.CustomValidator{
						Imports: []code.Import{
							{
								Path: "github.com/hashicorp/terraform-plugin-framework-validators/int64validator",
							},
						},
						SchemaDefinition: "int64validator.AtMost(9223372036854775807)",
					},
				},
			},
		},
		"exact minInt64 recovered from YAML node": {
			schemaName: "ExactMinInt64",
			expected: []schema.Int64Validator{
				{
					Custom: &schema.CustomValidator{
						Imports: []code.Import{
							{
								Path: "github.com/hashicorp/terraform-plugin-framework-validators/int64validator",
							},
						},
						SchemaDefinition: "int64validator.AtLeast(-9223372036854775808)",
					},
				},
			},
		},
		"minimum above maxInt64 omitted instead of overflowing": {
			schemaName: "MinExceedsMaxInt64",
			expected:   nil,
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			proxy, ok := model.Model.Components.Schemas.Get(testCase.schemaName)
			if !ok {
				t.Fatalf("schema %q not found", testCase.schemaName)
			}
			s, schemaErr := oas.BuildSchema(proxy, oas.SchemaOpts{}, oas.GlobalSchemaOpts{})
			if schemaErr != nil {
				t.Fatalf("unexpected BuildSchema error: %v", schemaErr)
			}

			got := s.GetIntegerValidators()
			if diff := cmp.Diff(got, testCase.expected); diff != "" {
				t.Errorf("unexpected difference: %s", diff)
			}
		})
	}
}
