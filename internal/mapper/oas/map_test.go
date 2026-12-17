// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package oas_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-codegen-spec/code"
	"github.com/hashicorp/terraform-plugin-codegen-spec/schema"
	"github.com/pb33f/go-yaml"
	"github.com/pb33f/libopenapi/datamodel/high/base"
	"github.com/pb33f/libopenapi/orderedmap"

	"github.com/doitintl/terraform-plugin-codegen-openapi/internal/mapper/attrmapper"
	"github.com/doitintl/terraform-plugin-codegen-openapi/internal/mapper/oas"
)

// TODO: add error tests

func TestBuildMapResource(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		schema             *base.Schema
		expectedAttributes attrmapper.ResourceAttributes
	}{
		"map nested attribute with props": {
			schema: &base.Schema{
				Type: []string{"object"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"nested_map_prop": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"object"},
						Description: "hey there! I'm a map nested type.",
						AdditionalProperties: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type:     []string{"object"},
								Required: []string{"nested_password_required"},
								Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
									"nested_obj_prop": base.CreateSchemaProxy(&base.Schema{
										Type:        []string{"object"},
										Required:    []string{"nested_int64_required"},
										Description: "hey there! I'm a single nested object type.",
										Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
											"nested_float64": base.CreateSchemaProxy(&base.Schema{
												Type:        []string{"number"},
												Format:      "double",
												Description: "hey there! I'm a nested float64 type.",
											}),
											"nested_int64_required": base.CreateSchemaProxy(&base.Schema{
												Type:        []string{"integer"},
												Format:      "int64",
												Description: "hey there! I'm a nested int64 type, required.",
											}),
										}),
									}),
									"nested_password_required": base.CreateSchemaProxy(&base.Schema{
										Type:        []string{"string"},
										Format:      "password",
										Description: "hey there! I'm a nested string type, required.",
									}),
								}),
							}),
						},
					}),
				}),
			},
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceMapNestedAttribute{
					Name: "nested_map_prop",
					NestedObject: attrmapper.ResourceNestedAttributeObject{
						Attributes: attrmapper.ResourceAttributes{
							&attrmapper.ResourceSingleNestedAttribute{
								Name: "nested_obj_prop",
								Attributes: attrmapper.ResourceAttributes{
									&attrmapper.ResourceFloat64Attribute{
										Name:                     "nested_float64",
										ComputedOptionalRequired: schema.ComputedOptional,
										Description:              new("hey there! I'm a nested float64 type."),
									},
									&attrmapper.ResourceInt64Attribute{
										Name:                     "nested_int64_required",
										ComputedOptionalRequired: schema.Required,
										Description:              new("hey there! I'm a nested int64 type, required."),
									},
								},
								ComputedOptionalRequired: schema.ComputedOptional,
								Description:              new("hey there! I'm a single nested object type."),
							},
							&attrmapper.ResourceStringAttribute{
								Name:                     "nested_password_required",
								ComputedOptionalRequired: schema.Required,
								Sensitive:                new(true),
								Description:              new("hey there! I'm a nested string type, required."),
							},
						},
					},
					ComputedOptionalRequired: schema.ComputedOptional,
					Description:              new("hey there! I'm a map nested type."),
				},
			},
		},
		"map nested attributes deprecated": {
			schema: &base.Schema{
				Type: []string{"object"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"nested_map_prop": base.CreateSchemaProxy(&base.Schema{
						Type:       []string{"object"},
						Deprecated: new(true),
						AdditionalProperties: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type:     []string{"object"},
								Required: []string{"nested_int64_required"},
								Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
									"nested_int64_required": base.CreateSchemaProxy(&base.Schema{
										Type:   []string{"integer"},
										Format: "int64",
									}),
								}),
							}),
						},
					}),
				}),
			},
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceMapNestedAttribute{
					Name:                     "nested_map_prop",
					ComputedOptionalRequired: schema.ComputedOptional,
					DeprecationMessage:       new("This attribute is deprecated."),
					NestedObject: attrmapper.ResourceNestedAttributeObject{
						Attributes: attrmapper.ResourceAttributes{
							&attrmapper.ResourceInt64Attribute{
								Name:                     "nested_int64_required",
								ComputedOptionalRequired: schema.Required,
							},
						},
					},
				},
			},
		},
		"map nested attributes validators": {
			schema: &base.Schema{
				Type:     []string{"object"},
				Required: []string{"nested_map_prop_required"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"nested_map_prop_required": base.CreateSchemaProxy(&base.Schema{
						Type:          []string{"object"},
						MinProperties: new(int64(1)),
						AdditionalProperties: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type:     []string{"object"},
								Required: []string{"nested_int64_required"},
								Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
									"nested_int64_required": base.CreateSchemaProxy(&base.Schema{
										Type:   []string{"integer"},
										Format: "int64",
									}),
								}),
							}),
						},
					}),
				}),
			},
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceMapNestedAttribute{
					Name: "nested_map_prop_required",
					NestedObject: attrmapper.ResourceNestedAttributeObject{
						Attributes: attrmapper.ResourceAttributes{
							&attrmapper.ResourceInt64Attribute{
								Name:                     "nested_int64_required",
								ComputedOptionalRequired: schema.Required,
							},
						},
					},
					ComputedOptionalRequired: schema.Required,
					Validators: []schema.MapValidator{
						{
							Custom: &schema.CustomValidator{
								Imports: []code.Import{
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator",
									},
								},
								SchemaDefinition: "mapvalidator.SizeAtLeast(1)",
							},
						},
					},
				},
			},
		},
		"map attributes with element types": {
			schema: &base.Schema{
				Type:     []string{"object"},
				Required: []string{"map_with_strings_required"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"map_with_floats": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"object"},
						Description: "hey there! I'm a map type with floats.",
						AdditionalProperties: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type:   []string{"number"},
								Format: "float",
							}),
						},
					}),
					"map_with_strings_required": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"object"},
						Description: "hey there! I'm a map type with strings, required.",
						AdditionalProperties: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type: []string{"string"},
							}),
						},
					}),
				}),
			},
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceMapAttribute{
					Name: "map_with_floats",
					ElementType: schema.ElementType{
						Float64: &schema.Float64Type{},
					},
					ComputedOptionalRequired: schema.ComputedOptional,
					Description:              new("hey there! I'm a map type with floats."),
				},
				&attrmapper.ResourceMapAttribute{
					Name: "map_with_strings_required",
					ElementType: schema.ElementType{
						String: &schema.StringType{},
					},
					ComputedOptionalRequired: schema.Required,
					Description:              new("hey there! I'm a map type with strings, required."),
				},
			},
		},
		"map attribute with string enum element validator": {
			schema: &base.Schema{
				Type: []string{"object"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"map_with_enum_strings": base.CreateSchemaProxy(&base.Schema{
						Type:          []string{"object"},
						MinProperties: new(int64(1)),
						AdditionalProperties: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type: []string{"string"},
								Enum: []*yaml.Node{
									{Kind: yaml.ScalarNode, Value: "read"},
									{Kind: yaml.ScalarNode, Value: "write"},
								},
							}),
						},
					}),
				}),
			},
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceMapAttribute{
					Name: "map_with_enum_strings",
					ElementType: schema.ElementType{
						String: &schema.StringType{},
					},
					ComputedOptionalRequired: schema.ComputedOptional,
					Validators: []schema.MapValidator{
						{
							Custom: &schema.CustomValidator{
								Imports: []code.Import{
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator",
									},
								},
								SchemaDefinition: "mapvalidator.SizeAtLeast(1)",
							},
						},
						{
							Custom: &schema.CustomValidator{
								Imports: []code.Import{
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator",
									},
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator",
									},
								},
								SchemaDefinition: "mapvalidator.ValueStringsAre(\nstringvalidator.OneOf(\n\"read\",\n\"write\",\n),\n)",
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

func TestBuildMapDataSource(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		schema             *base.Schema
		expectedAttributes attrmapper.DataSourceAttributes
	}{

		"map nested attribute with props": {
			schema: &base.Schema{
				Type: []string{"object"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"nested_map_prop": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"object"},
						Description: "hey there! I'm a map nested type.",
						AdditionalProperties: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type:     []string{"object"},
								Required: []string{"nested_password_required"},
								Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
									"nested_obj_prop": base.CreateSchemaProxy(&base.Schema{
										Type:        []string{"object"},
										Required:    []string{"nested_int64_required"},
										Description: "hey there! I'm a single nested object type.",
										Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
											"nested_float64": base.CreateSchemaProxy(&base.Schema{
												Type:        []string{"number"},
												Format:      "double",
												Description: "hey there! I'm a nested float64 type.",
											}),
											"nested_int64_required": base.CreateSchemaProxy(&base.Schema{
												Type:        []string{"integer"},
												Format:      "int64",
												Description: "hey there! I'm a nested int64 type, required.",
											}),
										}),
									}),
									"nested_password_required": base.CreateSchemaProxy(&base.Schema{
										Type:        []string{"string"},
										Format:      "password",
										Description: "hey there! I'm a nested string type, required.",
									}),
								}),
							}),
						},
					}),
				}),
			},
			expectedAttributes: attrmapper.DataSourceAttributes{
				&attrmapper.DataSourceMapNestedAttribute{
					Name: "nested_map_prop",
					NestedObject: attrmapper.DataSourceNestedAttributeObject{
						Attributes: attrmapper.DataSourceAttributes{
							&attrmapper.DataSourceSingleNestedAttribute{
								Name: "nested_obj_prop",
								Attributes: attrmapper.DataSourceAttributes{
									&attrmapper.DataSourceFloat64Attribute{
										Name:                     "nested_float64",
										ComputedOptionalRequired: schema.ComputedOptional,
										Description:              new("hey there! I'm a nested float64 type."),
									},
									&attrmapper.DataSourceInt64Attribute{
										Name:                     "nested_int64_required",
										ComputedOptionalRequired: schema.Required,
										Description:              new("hey there! I'm a nested int64 type, required."),
									},
								},
								ComputedOptionalRequired: schema.ComputedOptional,
								Description:              new("hey there! I'm a single nested object type."),
							},
							&attrmapper.DataSourceStringAttribute{
								Name:                     "nested_password_required",
								ComputedOptionalRequired: schema.Required,
								Sensitive:                new(true),
								Description:              new("hey there! I'm a nested string type, required."),
							},
						},
					},
					ComputedOptionalRequired: schema.ComputedOptional,
					Description:              new("hey there! I'm a map nested type."),
				},
			},
		},
		"map nested attributes deprecated": {
			schema: &base.Schema{
				Type: []string{"object"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"nested_map_prop": base.CreateSchemaProxy(&base.Schema{
						Type:       []string{"object"},
						Deprecated: new(true),
						AdditionalProperties: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type:     []string{"object"},
								Required: []string{"nested_int64_required"},
								Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
									"nested_int64_required": base.CreateSchemaProxy(&base.Schema{
										Type:   []string{"integer"},
										Format: "int64",
									}),
								}),
							}),
						},
					}),
				}),
			},
			expectedAttributes: attrmapper.DataSourceAttributes{
				&attrmapper.DataSourceMapNestedAttribute{
					Name:                     "nested_map_prop",
					ComputedOptionalRequired: schema.ComputedOptional,
					DeprecationMessage:       new("This attribute is deprecated."),
					NestedObject: attrmapper.DataSourceNestedAttributeObject{
						Attributes: attrmapper.DataSourceAttributes{
							&attrmapper.DataSourceInt64Attribute{
								Name:                     "nested_int64_required",
								ComputedOptionalRequired: schema.Required,
							},
						},
					},
				},
			},
		},
		"map nested attributes validators": {
			schema: &base.Schema{
				Type:     []string{"object"},
				Required: []string{"nested_map_prop_required"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"nested_map_prop_required": base.CreateSchemaProxy(&base.Schema{
						Type:          []string{"object"},
						MinProperties: new(int64(1)),
						AdditionalProperties: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type:     []string{"object"},
								Required: []string{"nested_int64_required"},
								Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
									"nested_int64_required": base.CreateSchemaProxy(&base.Schema{
										Type:   []string{"integer"},
										Format: "int64",
									}),
								}),
							}),
						},
					}),
				}),
			},
			expectedAttributes: attrmapper.DataSourceAttributes{
				&attrmapper.DataSourceMapNestedAttribute{
					Name: "nested_map_prop_required",
					NestedObject: attrmapper.DataSourceNestedAttributeObject{
						Attributes: attrmapper.DataSourceAttributes{
							&attrmapper.DataSourceInt64Attribute{
								Name:                     "nested_int64_required",
								ComputedOptionalRequired: schema.Required,
							},
						},
					},
					ComputedOptionalRequired: schema.Required,
					Validators: []schema.MapValidator{
						{
							Custom: &schema.CustomValidator{
								Imports: []code.Import{
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator",
									},
								},
								SchemaDefinition: "mapvalidator.SizeAtLeast(1)",
							},
						},
					},
				},
			},
		},
		"map attributes with element types": {
			schema: &base.Schema{
				Type:     []string{"object"},
				Required: []string{"map_with_strings_required"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"map_with_floats": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"object"},
						Description: "hey there! I'm a map type with floats.",
						AdditionalProperties: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type:   []string{"number"},
								Format: "float",
							}),
						},
					}),
					"map_with_strings_required": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"object"},
						Description: "hey there! I'm a map type with strings, required.",
						AdditionalProperties: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type: []string{"string"},
							}),
						},
					}),
				}),
			},
			expectedAttributes: attrmapper.DataSourceAttributes{
				&attrmapper.DataSourceMapAttribute{
					Name: "map_with_floats",
					ElementType: schema.ElementType{
						Float64: &schema.Float64Type{},
					},
					ComputedOptionalRequired: schema.ComputedOptional,
					Description:              new("hey there! I'm a map type with floats."),
				},
				&attrmapper.DataSourceMapAttribute{
					Name: "map_with_strings_required",
					ElementType: schema.ElementType{
						String: &schema.StringType{},
					},
					ComputedOptionalRequired: schema.Required,
					Description:              new("hey there! I'm a map type with strings, required."),
				},
			},
		},
		"map attribute with string enum element validator": {
			schema: &base.Schema{
				Type: []string{"object"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"map_with_enum_strings": base.CreateSchemaProxy(&base.Schema{
						Type: []string{"object"},
						AdditionalProperties: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type: []string{"string"},
								Enum: []*yaml.Node{
									{Kind: yaml.ScalarNode, Value: "read"},
									{Kind: yaml.ScalarNode, Value: "write"},
								},
							}),
						},
					}),
				}),
			},
			expectedAttributes: attrmapper.DataSourceAttributes{
				&attrmapper.DataSourceMapAttribute{
					Name: "map_with_enum_strings",
					ElementType: schema.ElementType{
						String: &schema.StringType{},
					},
					ComputedOptionalRequired: schema.ComputedOptional,
					Validators: []schema.MapValidator{
						{
							Custom: &schema.CustomValidator{
								Imports: []code.Import{
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator",
									},
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator",
									},
								},
								SchemaDefinition: "mapvalidator.ValueStringsAre(\nstringvalidator.OneOf(\n\"read\",\n\"write\",\n),\n)",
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

func TestBuildMapProvider(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		schema             *base.Schema
		expectedAttributes attrmapper.ProviderAttributes
	}{

		"map nested attribute with props": {
			schema: &base.Schema{
				Type: []string{"object"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"nested_map_prop": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"object"},
						Description: "hey there! I'm a map nested type.",
						AdditionalProperties: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type:     []string{"object"},
								Required: []string{"nested_password_required"},
								Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
									"nested_obj_prop": base.CreateSchemaProxy(&base.Schema{
										Type:        []string{"object"},
										Required:    []string{"nested_int64_required"},
										Description: "hey there! I'm a single nested object type.",
										Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
											"nested_float64": base.CreateSchemaProxy(&base.Schema{
												Type:        []string{"number"},
												Format:      "double",
												Description: "hey there! I'm a nested float64 type.",
											}),
											"nested_int64_required": base.CreateSchemaProxy(&base.Schema{
												Type:        []string{"integer"},
												Format:      "int64",
												Description: "hey there! I'm a nested int64 type, required.",
											}),
										}),
									}),
									"nested_password_required": base.CreateSchemaProxy(&base.Schema{
										Type:        []string{"string"},
										Format:      "password",
										Description: "hey there! I'm a nested string type, required.",
									}),
								}),
							}),
						},
					}),
				}),
			},
			expectedAttributes: attrmapper.ProviderAttributes{
				&attrmapper.ProviderMapNestedAttribute{
					Name: "nested_map_prop",
					NestedObject: attrmapper.ProviderNestedAttributeObject{
						Attributes: attrmapper.ProviderAttributes{
							&attrmapper.ProviderSingleNestedAttribute{
								Name: "nested_obj_prop",
								Attributes: attrmapper.ProviderAttributes{
									&attrmapper.ProviderFloat64Attribute{
										Name:             "nested_float64",
										OptionalRequired: schema.Optional,
										Description:      new("hey there! I'm a nested float64 type."),
									},
									&attrmapper.ProviderInt64Attribute{
										Name:             "nested_int64_required",
										OptionalRequired: schema.Required,
										Description:      new("hey there! I'm a nested int64 type, required."),
									},
								},
								OptionalRequired: schema.Optional,
								Description:      new("hey there! I'm a single nested object type."),
							},
							&attrmapper.ProviderStringAttribute{
								Name:             "nested_password_required",
								OptionalRequired: schema.Required,
								Sensitive:        new(true),
								Description:      new("hey there! I'm a nested string type, required."),
							},
						},
					},
					OptionalRequired: schema.Optional,
					Description:      new("hey there! I'm a map nested type."),
				},
			},
		},
		"map nested attributes deprecated": {
			schema: &base.Schema{
				Type: []string{"object"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"nested_map_prop": base.CreateSchemaProxy(&base.Schema{
						Type:       []string{"object"},
						Deprecated: new(true),
						AdditionalProperties: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type:     []string{"object"},
								Required: []string{"nested_int64_required"},
								Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
									"nested_int64_required": base.CreateSchemaProxy(&base.Schema{
										Type:   []string{"integer"},
										Format: "int64",
									}),
								}),
							}),
						},
					}),
				}),
			},
			expectedAttributes: attrmapper.ProviderAttributes{
				&attrmapper.ProviderMapNestedAttribute{
					Name:               "nested_map_prop",
					OptionalRequired:   schema.Optional,
					DeprecationMessage: new("This attribute is deprecated."),
					NestedObject: attrmapper.ProviderNestedAttributeObject{
						Attributes: attrmapper.ProviderAttributes{
							&attrmapper.ProviderInt64Attribute{
								Name:             "nested_int64_required",
								OptionalRequired: schema.Required,
							},
						},
					},
				},
			},
		},
		"map nested attributes validators": {
			schema: &base.Schema{
				Type:     []string{"object"},
				Required: []string{"nested_map_prop_required"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"nested_map_prop_required": base.CreateSchemaProxy(&base.Schema{
						Type:          []string{"object"},
						MinProperties: new(int64(1)),
						AdditionalProperties: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type:     []string{"object"},
								Required: []string{"nested_int64_required"},
								Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
									"nested_int64_required": base.CreateSchemaProxy(&base.Schema{
										Type:   []string{"integer"},
										Format: "int64",
									}),
								}),
							}),
						},
					}),
				}),
			},
			expectedAttributes: attrmapper.ProviderAttributes{
				&attrmapper.ProviderMapNestedAttribute{
					Name: "nested_map_prop_required",
					NestedObject: attrmapper.ProviderNestedAttributeObject{
						Attributes: attrmapper.ProviderAttributes{
							&attrmapper.ProviderInt64Attribute{
								Name:             "nested_int64_required",
								OptionalRequired: schema.Required,
							},
						},
					},
					OptionalRequired: schema.Required,
					Validators: []schema.MapValidator{
						{
							Custom: &schema.CustomValidator{
								Imports: []code.Import{
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator",
									},
								},
								SchemaDefinition: "mapvalidator.SizeAtLeast(1)",
							},
						},
					},
				},
			},
		},
		"map attributes with element types": {
			schema: &base.Schema{
				Type:     []string{"object"},
				Required: []string{"map_with_strings_required"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"map_with_floats": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"object"},
						Description: "hey there! I'm a map type with floats.",
						AdditionalProperties: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type:   []string{"number"},
								Format: "float",
							}),
						},
					}),
					"map_with_strings_required": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"object"},
						Description: "hey there! I'm a map type with strings, required.",
						AdditionalProperties: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type: []string{"string"},
							}),
						},
					}),
				}),
			},
			expectedAttributes: attrmapper.ProviderAttributes{
				&attrmapper.ProviderMapAttribute{
					Name: "map_with_floats",
					ElementType: schema.ElementType{
						Float64: &schema.Float64Type{},
					},
					OptionalRequired: schema.Optional,
					Description:      new("hey there! I'm a map type with floats."),
				},
				&attrmapper.ProviderMapAttribute{
					Name: "map_with_strings_required",
					ElementType: schema.ElementType{
						String: &schema.StringType{},
					},
					OptionalRequired: schema.Required,
					Description:      new("hey there! I'm a map type with strings, required."),
				},
			},
		},
		"map attribute with string enum element validator": {
			schema: &base.Schema{
				Type: []string{"object"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"map_with_enum_strings": base.CreateSchemaProxy(&base.Schema{
						Type: []string{"object"},
						AdditionalProperties: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type: []string{"string"},
								Enum: []*yaml.Node{
									{Kind: yaml.ScalarNode, Value: "read"},
									{Kind: yaml.ScalarNode, Value: "write"},
								},
							}),
						},
					}),
				}),
			},
			expectedAttributes: attrmapper.ProviderAttributes{
				&attrmapper.ProviderMapAttribute{
					Name: "map_with_enum_strings",
					ElementType: schema.ElementType{
						String: &schema.StringType{},
					},
					OptionalRequired: schema.Optional,
					Validators: []schema.MapValidator{
						{
							Custom: &schema.CustomValidator{
								Imports: []code.Import{
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator",
									},
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator",
									},
								},
								SchemaDefinition: "mapvalidator.ValueStringsAre(\nstringvalidator.OneOf(\n\"read\",\n\"write\",\n),\n)",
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

func TestGetMapValidators(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		schema   oas.OASSchema
		expected []schema.MapValidator
	}{
		"none": {
			schema: oas.OASSchema{
				Schema: &base.Schema{
					Type: []string{"object"},
				},
			},
			expected: nil,
		},
		"maxProperties": {
			schema: oas.OASSchema{
				Schema: &base.Schema{
					Type:          []string{"object"},
					MaxProperties: new(int64(123)),
				},
			},
			expected: []schema.MapValidator{
				{
					Custom: &schema.CustomValidator{
						Imports: []code.Import{
							{
								Path: "github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator",
							},
						},
						SchemaDefinition: "mapvalidator.SizeAtMost(123)",
					},
				},
			},
		},
		"maxProperties-and-minProperties": {
			schema: oas.OASSchema{
				Schema: &base.Schema{
					Type:          []string{"object"},
					MinProperties: new(int64(123)),
					MaxProperties: new(int64(456)),
				},
			},
			expected: []schema.MapValidator{
				{
					Custom: &schema.CustomValidator{
						Imports: []code.Import{
							{
								Path: "github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator",
							},
						},
						SchemaDefinition: "mapvalidator.SizeBetween(123, 456)",
					},
				},
			},
		},
		"minProperties": {
			schema: oas.OASSchema{
				Schema: &base.Schema{
					Type:          []string{"object"},
					MinProperties: new(int64(123)),
				},
			},
			expected: []schema.MapValidator{
				{
					Custom: &schema.CustomValidator{
						Imports: []code.Import{
							{
								Path: "github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator",
							},
						},
						SchemaDefinition: "mapvalidator.SizeAtLeast(123)",
					},
				},
			},
		},
		"minProperties-and-string-enum-values": {
			schema: oas.OASSchema{
				Schema: &base.Schema{
					Type:          []string{"object"},
					MinProperties: new(int64(1)),
					AdditionalProperties: &base.DynamicValue[*base.SchemaProxy, bool]{
						A: base.CreateSchemaProxy(&base.Schema{
							Type: []string{"string"},
							Enum: []*yaml.Node{
								{Kind: yaml.ScalarNode, Value: "read"},
								{Kind: yaml.ScalarNode, Value: "write"},
							},
						}),
					},
				},
			},
			expected: []schema.MapValidator{
				{
					Custom: &schema.CustomValidator{
						Imports: []code.Import{
							{
								Path: "github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator",
							},
						},
						SchemaDefinition: "mapvalidator.SizeAtLeast(1)",
					},
				},
				{
					Custom: &schema.CustomValidator{
						Imports: []code.Import{
							{
								Path: "github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator",
							},
							{
								Path: "github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator",
							},
						},
						SchemaDefinition: "mapvalidator.ValueStringsAre(\nstringvalidator.OneOf(\n\"read\",\n\"write\",\n),\n)",
					},
				},
			},
		},
		"float64-bounds-values": {
			schema: oas.OASSchema{
				Schema: &base.Schema{
					Type: []string{"object"},
					AdditionalProperties: &base.DynamicValue[*base.SchemaProxy, bool]{
						A: base.CreateSchemaProxy(&base.Schema{
							Type:    []string{"number"},
							Format:  "double",
							Minimum: new(0.5),
							Maximum: new(9.5),
						}),
					},
				},
			},
			expected: []schema.MapValidator{
				{
					Custom: &schema.CustomValidator{
						Imports: []code.Import{
							{
								Path: "github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator",
							},
							{
								Path: "github.com/hashicorp/terraform-plugin-framework-validators/float64validator",
							},
						},
						SchemaDefinition: "mapvalidator.ValueFloat64sAre(\nfloat64validator.Between(0.5, 9.5),\n)",
					},
				},
			},
		},
		"declared-properties-skips-additional-properties-value-validator": {
			schema: oas.OASSchema{
				Schema: &base.Schema{
					Type:          []string{"object"},
					MinProperties: new(int64(1)),
					Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
						"protocol": base.CreateSchemaProxy(&base.Schema{
							Type: []string{"string"},
						}),
					}),
					AdditionalProperties: &base.DynamicValue[*base.SchemaProxy, bool]{
						A: base.CreateSchemaProxy(&base.Schema{
							Type: []string{"string"},
							Enum: []*yaml.Node{
								{Kind: yaml.ScalarNode, Value: "read"},
								{Kind: yaml.ScalarNode, Value: "write"},
							},
						}),
					},
				},
			},
			expected: []schema.MapValidator{
				{
					Custom: &schema.CustomValidator{
						Imports: []code.Import{
							{
								Path: "github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator",
							},
						},
						SchemaDefinition: "mapvalidator.SizeAtLeast(1)",
					},
				},
			},
		},
	}

	for name, testCase := range testCases {

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := testCase.schema.GetMapValidators()

			if diff := cmp.Diff(got, testCase.expected); diff != "" {
				t.Errorf("unexpected difference: %s", diff)
			}
		})
	}
}

func TestBuildSchema_AllOfPatternProperties(t *testing.T) {
	t.Parallel()

	t.Run("allOf with sibling patternProperties and additionalProperties skips ValueStringsAre", func(t *testing.T) {
		t.Parallel()

		targetPatternProps := orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
			"^existing-": base.CreateSchemaProxy(&base.Schema{Type: []string{"string"}}),
		})
		siblingPatternProps := orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
			"^special-": base.CreateSchemaProxy(&base.Schema{Type: []string{"string"}}),
		})
		target := &base.Schema{
			Type:              []string{"object"},
			PatternProperties: targetPatternProps,
		}
		sibling := &base.Schema{
			MinProperties:     new(int64(1)),
			PatternProperties: siblingPatternProps,
			AdditionalProperties: &base.DynamicValue[*base.SchemaProxy, bool]{
				A: base.CreateSchemaProxy(&base.Schema{
					Type: []string{"string"},
					Enum: []*yaml.Node{
						{Kind: yaml.ScalarNode, Value: "read"},
						{Kind: yaml.ScalarNode, Value: "write"},
					},
				}),
			},
			AllOf: []*base.SchemaProxy{base.CreateSchemaProxy(target)},
		}
		root := base.CreateSchemaProxy(&base.Schema{
			Type: []string{"object"},
			Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
				"entries": base.CreateSchemaProxy(sibling),
			}),
		})

		built, err := oas.BuildSchema(root, oas.SchemaOpts{}, oas.GlobalSchemaOpts{})
		if err != nil {
			t.Fatalf("unexpected error: %s", err)
		}
		attrs, err := built.BuildResourceAttributes()
		if err != nil {
			t.Fatalf("unexpected error: %s", err)
		}

		expected := attrmapper.ResourceAttributes{
			&attrmapper.ResourceMapAttribute{
				Name:                     "entries",
				ComputedOptionalRequired: schema.ComputedOptional,
				ElementType:              schema.ElementType{String: &schema.StringType{}},
				Validators: []schema.MapValidator{
					{
						Custom: &schema.CustomValidator{
							Imports:          []code.Import{{Path: "github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator"}},
							SchemaDefinition: "mapvalidator.SizeAtLeast(1)",
						},
					},
				},
			},
		}
		if diff := cmp.Diff(attrs, expected); diff != "" {
			t.Errorf("unexpected difference: %s", diff)
		}

		// Neither target nor sibling PatternProperties should have been mutated.
		if target.PatternProperties.Len() != 1 || sibling.PatternProperties.Len() != 1 {
			t.Errorf("patternProperties mutated: target=%d sibling=%d", target.PatternProperties.Len(), sibling.PatternProperties.Len())
		}
	})

	t.Run("allOf with target patternProperties and sibling additionalProperties skips ValueStringsAre", func(t *testing.T) {
		t.Parallel()

		target := &base.Schema{
			Type: []string{"object"},
			PatternProperties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
				"^special-": base.CreateSchemaProxy(&base.Schema{Type: []string{"string"}}),
			}),
		}
		root := base.CreateSchemaProxy(&base.Schema{
			Type: []string{"object"},
			Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
				"entries": base.CreateSchemaProxy(&base.Schema{
					AdditionalProperties: &base.DynamicValue[*base.SchemaProxy, bool]{
						A: base.CreateSchemaProxy(&base.Schema{
							Type: []string{"string"},
							Enum: []*yaml.Node{
								{Kind: yaml.ScalarNode, Value: "read"},
								{Kind: yaml.ScalarNode, Value: "write"},
							},
						}),
					},
					AllOf: []*base.SchemaProxy{base.CreateSchemaProxy(target)},
				}),
			}),
		})

		built, err := oas.BuildSchema(root, oas.SchemaOpts{}, oas.GlobalSchemaOpts{})
		if err != nil {
			t.Fatalf("unexpected error: %s", err)
		}
		attrs, err := built.BuildResourceAttributes()
		if err != nil {
			t.Fatalf("unexpected error: %s", err)
		}

		expected := attrmapper.ResourceAttributes{
			&attrmapper.ResourceMapAttribute{
				Name:                     "entries",
				ComputedOptionalRequired: schema.ComputedOptional,
				ElementType:              schema.ElementType{String: &schema.StringType{}},
			},
		}
		if diff := cmp.Diff(attrs, expected); diff != "" {
			t.Errorf("unexpected difference: %s", diff)
		}
	})
}
