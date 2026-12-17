// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package oas_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-codegen-spec/code"
	"github.com/hashicorp/terraform-plugin-codegen-spec/schema"

	"github.com/doitintl/terraform-plugin-codegen-openapi/internal/mapper/attrmapper"
	"github.com/doitintl/terraform-plugin-codegen-openapi/internal/mapper/oas"

	"github.com/google/go-cmp/cmp"
	"github.com/pb33f/go-yaml"
	"github.com/pb33f/libopenapi/datamodel/high/base"
	"github.com/pb33f/libopenapi/orderedmap"
)

// TODO: add error tests

func TestBuildCollectionResource(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		schema             *base.Schema
		expectedAttributes attrmapper.ResourceAttributes
	}{
		"list nested attributes": {
			schema: &base.Schema{
				Type:     []string{"object"},
				Required: []string{"nested_list_prop_required"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"nested_list_prop_required": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"array"},
						Description: "hey there! I'm a list nested array type, required.",
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type:     []string{"object"},
								Required: []string{"nested_int64_required"},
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
						},
					}),
				}),
			},
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceListNestedAttribute{
					Name:                     "nested_list_prop_required",
					ComputedOptionalRequired: schema.Required,
					Description:              new("hey there! I'm a list nested array type, required."),
					NestedObject: attrmapper.ResourceNestedAttributeObject{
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
					},
				},
			},
		},
		"list nested attributes deprecated": {
			schema: &base.Schema{
				Type: []string{"object"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"nested_list_prop": base.CreateSchemaProxy(&base.Schema{
						Type:       []string{"array"},
						Deprecated: new(true),
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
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
				&attrmapper.ResourceListNestedAttribute{
					Name:                     "nested_list_prop",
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
		"list nested attributes validators": {
			schema: &base.Schema{
				Type:     []string{"object"},
				Required: []string{"nested_list_prop_required"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"nested_list_prop_required": base.CreateSchemaProxy(&base.Schema{
						Type:     []string{"array"},
						MinItems: new(int64(1)),
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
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
				&attrmapper.ResourceListNestedAttribute{
					Name: "nested_list_prop_required",
					NestedObject: attrmapper.ResourceNestedAttributeObject{
						Attributes: attrmapper.ResourceAttributes{
							&attrmapper.ResourceInt64Attribute{
								Name:                     "nested_int64_required",
								ComputedOptionalRequired: schema.Required,
							},
						},
					},
					ComputedOptionalRequired: schema.Required,
					Validators: []schema.ListValidator{
						{
							Custom: &schema.CustomValidator{
								Imports: []code.Import{
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/listvalidator",
									},
								},
								SchemaDefinition: "listvalidator.SizeAtLeast(1)",
							},
						},
					},
				},
			},
		},
		"set nested attributes": {
			schema: &base.Schema{
				Type:     []string{"object"},
				Required: []string{"nested_set_prop_required"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"nested_set_prop_required": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"array"},
						Format:      "set",
						Description: "hey there! I'm a set nested array type, required.",
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type:     []string{"object"},
								Required: []string{"nested_int64_required"},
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
						},
					}),
				}),
			},
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceSetNestedAttribute{
					Name:                     "nested_set_prop_required",
					ComputedOptionalRequired: schema.Required,
					Description:              new("hey there! I'm a set nested array type, required."),
					NestedObject: attrmapper.ResourceNestedAttributeObject{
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
					},
				},
			},
		},
		"set nested attributes deprecated": {
			schema: &base.Schema{
				Type: []string{"object"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"nested_set_prop": base.CreateSchemaProxy(&base.Schema{
						Type:       []string{"array"},
						Format:     "set",
						Deprecated: new(true),
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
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
				&attrmapper.ResourceSetNestedAttribute{
					Name:                     "nested_set_prop",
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
		"set nested attributes validators": {
			schema: &base.Schema{
				Type:     []string{"object"},
				Required: []string{"nested_set_prop_required"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"nested_set_prop_required": base.CreateSchemaProxy(&base.Schema{
						Type:     []string{"array"},
						Format:   "set",
						MinItems: new(int64(1)),
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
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
				&attrmapper.ResourceSetNestedAttribute{
					Name: "nested_set_prop_required",
					NestedObject: attrmapper.ResourceNestedAttributeObject{
						Attributes: attrmapper.ResourceAttributes{
							&attrmapper.ResourceInt64Attribute{
								Name:                     "nested_int64_required",
								ComputedOptionalRequired: schema.Required,
							},
						},
					},
					ComputedOptionalRequired: schema.Required,
					Validators: []schema.SetValidator{
						{
							Custom: &schema.CustomValidator{
								Imports: []code.Import{
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/setvalidator",
									},
								},
								SchemaDefinition: "setvalidator.SizeAtLeast(1)",
							},
						},
					},
				},
			},
		},
		"list attributes with list and nested object element type": {
			schema: &base.Schema{
				Type:     []string{"object"},
				Required: []string{"nested_list_prop_required"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"nested_list_prop": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"array"},
						Description: "hey there! I'm a list of lists.",
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type: []string{"array"},
								Items: &base.DynamicValue[*base.SchemaProxy, bool]{
									A: base.CreateSchemaProxy(&base.Schema{
										Type: []string{"object"},
										Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
											"float64_prop": base.CreateSchemaProxy(&base.Schema{
												Type:   []string{"number"},
												Format: "double",
											}),
											"int64_prop": base.CreateSchemaProxy(&base.Schema{
												Type:   []string{"integer"},
												Format: "int64",
											}),
										}),
									}),
								},
							}),
						},
					}),
					"nested_list_prop_required": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"array"},
						Description: "hey there! I'm a list of lists, required.",
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type: []string{"array"},
								Items: &base.DynamicValue[*base.SchemaProxy, bool]{
									A: base.CreateSchemaProxy(&base.Schema{
										Type: []string{"object"},
										Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
											"bool_prop": base.CreateSchemaProxy(&base.Schema{
												Type: []string{"boolean"},
											}),
											"string_prop": base.CreateSchemaProxy(&base.Schema{
												Type: []string{"string"},
											}),
										}),
									}),
								},
							}),
						},
					}),
				}),
			},
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceListAttribute{
					Name:                     "nested_list_prop",
					ComputedOptionalRequired: schema.ComputedOptional,
					Description:              new("hey there! I'm a list of lists."),
					ElementType: schema.ElementType{
						List: &schema.ListType{
							ElementType: schema.ElementType{
								Object: &schema.ObjectType{
									AttributeTypes: []schema.ObjectAttributeType{
										{
											Name:    "float64_prop",
											Float64: &schema.Float64Type{},
										},
										{
											Name:  "int64_prop",
											Int64: &schema.Int64Type{},
										},
									},
								},
							},
						},
					},
				},
				&attrmapper.ResourceListAttribute{
					Name:                     "nested_list_prop_required",
					ComputedOptionalRequired: schema.Required,
					Description:              new("hey there! I'm a list of lists, required."),
					ElementType: schema.ElementType{
						List: &schema.ListType{
							ElementType: schema.ElementType{
								Object: &schema.ObjectType{
									AttributeTypes: []schema.ObjectAttributeType{
										{
											Name: "bool_prop",
											Bool: &schema.BoolType{},
										},
										{
											Name:   "string_prop",
											String: &schema.StringType{},
										},
									},
								},
							},
						},
					},
				},
			},
		},
		"set attributes with set and nested object element type": {
			schema: &base.Schema{
				Type:     []string{"object"},
				Required: []string{"nested_set_prop_required"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"nested_set_prop": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"array"},
						Format:      "set",
						Description: "hey there! I'm a set of sets.",
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type:   []string{"array"},
								Format: "set",
								Items: &base.DynamicValue[*base.SchemaProxy, bool]{
									A: base.CreateSchemaProxy(&base.Schema{
										Type: []string{"object"},
										Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
											"float64_prop": base.CreateSchemaProxy(&base.Schema{
												Type:   []string{"number"},
												Format: "double",
											}),
											"int64_prop": base.CreateSchemaProxy(&base.Schema{
												Type:   []string{"integer"},
												Format: "int64",
											}),
										}),
									}),
								},
							}),
						},
					}),
					"nested_set_prop_required": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"array"},
						Format:      "set",
						Description: "hey there! I'm a set of sets, required.",
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type:   []string{"array"},
								Format: "set",
								Items: &base.DynamicValue[*base.SchemaProxy, bool]{
									A: base.CreateSchemaProxy(&base.Schema{
										Type: []string{"object"},
										Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
											"bool_prop": base.CreateSchemaProxy(&base.Schema{
												Type: []string{"boolean"},
											}),
											"string_prop": base.CreateSchemaProxy(&base.Schema{
												Type: []string{"string"},
											}),
										}),
									}),
								},
							}),
						},
					}),
				}),
			},
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceSetAttribute{
					Name:                     "nested_set_prop",
					ComputedOptionalRequired: schema.ComputedOptional,
					Description:              new("hey there! I'm a set of sets."),
					ElementType: schema.ElementType{
						Set: &schema.SetType{
							ElementType: schema.ElementType{
								Object: &schema.ObjectType{
									AttributeTypes: []schema.ObjectAttributeType{
										{
											Name:    "float64_prop",
											Float64: &schema.Float64Type{},
										},
										{
											Name:  "int64_prop",
											Int64: &schema.Int64Type{},
										},
									},
								},
							},
						},
					},
				},
				&attrmapper.ResourceSetAttribute{
					Name:                     "nested_set_prop_required",
					ComputedOptionalRequired: schema.Required,
					Description:              new("hey there! I'm a set of sets, required."),
					ElementType: schema.ElementType{
						Set: &schema.SetType{
							ElementType: schema.ElementType{
								Object: &schema.ObjectType{
									AttributeTypes: []schema.ObjectAttributeType{
										{
											Name: "bool_prop",
											Bool: &schema.BoolType{},
										},
										{
											Name:   "string_prop",
											String: &schema.StringType{},
										},
									},
								},
							},
						},
					},
				},
			},
		},
		"list and set attribute - nested map results in element type": {
			schema: &base.Schema{
				Type: []string{"object"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"list_with_map": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"array"},
						Description: "hey there! I'm a list with a nested map of objects.",
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type: []string{"object"},
								AdditionalProperties: &base.DynamicValue[*base.SchemaProxy, bool]{
									A: base.CreateSchemaProxy(&base.Schema{
										Type: []string{"object"},
										Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
											"nested_boolean": base.CreateSchemaProxy(&base.Schema{
												Type:        []string{"boolean"},
												Description: "this won't be added, since it will map to element type",
											}),
											"nested_string": base.CreateSchemaProxy(&base.Schema{
												Type:        []string{"string"},
												Description: "this won't be added, since it will map to element type",
											}),
										}),
									}),
								},
							}),
						},
					}),
					"set_with_map": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"array"},
						Format:      "set",
						Description: "hey there! I'm a set with a nested map of objects.",
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type: []string{"object"},
								AdditionalProperties: &base.DynamicValue[*base.SchemaProxy, bool]{
									A: base.CreateSchemaProxy(&base.Schema{
										Type: []string{"object"},
										Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
											"nested_float64": base.CreateSchemaProxy(&base.Schema{
												Type:        []string{"number"},
												Format:      "double",
												Description: "this won't be added, since it will map to element type",
											}),
											"nested_int64": base.CreateSchemaProxy(&base.Schema{
												Type:        []string{"integer"},
												Format:      "int64",
												Description: "this won't be added, since it will map to element type",
											}),
										}),
									}),
								},
							}),
						},
					}),
				}),
			},
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceListAttribute{
					Name:                     "list_with_map",
					ComputedOptionalRequired: schema.ComputedOptional,
					Description:              new("hey there! I'm a list with a nested map of objects."),
					ElementType: schema.ElementType{
						Map: &schema.MapType{
							ElementType: schema.ElementType{
								Object: &schema.ObjectType{
									AttributeTypes: []schema.ObjectAttributeType{
										{
											Name: "nested_boolean",
											Bool: &schema.BoolType{},
										},
										{
											Name:   "nested_string",
											String: &schema.StringType{},
										},
									},
								},
							},
						},
					},
				},
				&attrmapper.ResourceSetAttribute{
					Name:                     "set_with_map",
					ComputedOptionalRequired: schema.ComputedOptional,
					Description:              new("hey there! I'm a set with a nested map of objects."),
					ElementType: schema.ElementType{
						Map: &schema.MapType{
							ElementType: schema.ElementType{
								Object: &schema.ObjectType{
									AttributeTypes: []schema.ObjectAttributeType{
										{
											Name:    "nested_float64",
											Float64: &schema.Float64Type{},
										},
										{
											Name:  "nested_int64",
											Int64: &schema.Int64Type{},
										},
									},
								},
							},
						},
					},
				},
			},
		},
		"list and set attributes with element validators": {
			schema: &base.Schema{
				Type: []string{"object"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"list_string_enum": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"array"},
						UniqueItems: new(true),
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type: []string{"string"},
								Enum: []*yaml.Node{
									{Kind: yaml.ScalarNode, Value: "monday"},
									{Kind: yaml.ScalarNode, Value: "tuesday"},
								},
							}),
						},
					}),
					"set_string_length_pattern": base.CreateSchemaProxy(&base.Schema{
						Type:     []string{"array"},
						Format:   "set",
						MinItems: new(int64(1)),
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type:      []string{"string"},
								MinLength: new(int64(2)),
								MaxLength: new(int64(10)),
								Pattern:   "^[a-z]+$",
							}),
						},
					}),
					"list_int64_enum_bounds": base.CreateSchemaProxy(&base.Schema{
						Type: []string{"array"},
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type:    []string{"integer"},
								Format:  "int64",
								Minimum: new(1.0),
								Maximum: new(10.0),
								Enum: []*yaml.Node{
									{Kind: yaml.ScalarNode, Value: "1"},
									{Kind: yaml.ScalarNode, Value: "5"},
								},
							}),
						},
					}),
					"set_float64_enum": base.CreateSchemaProxy(&base.Schema{
						Type:   []string{"array"},
						Format: "set",
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type:   []string{"number"},
								Format: "double",
								Enum: []*yaml.Node{
									{Kind: yaml.ScalarNode, Value: "1.5"},
									{Kind: yaml.ScalarNode, Value: "2.5"},
								},
							}),
						},
					}),
					"list_untyped_number_enum": base.CreateSchemaProxy(&base.Schema{
						Type: []string{"array"},
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type: []string{"number"},
								Enum: []*yaml.Node{
									{Kind: yaml.ScalarNode, Value: "1.5"},
								},
							}),
						},
					}),
					"list_nullable_enum": base.CreateSchemaProxy(&base.Schema{
						Type: []string{"array"},
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type: []string{"string"},
								Enum: []*yaml.Node{
									{Kind: yaml.ScalarNode, Value: "one"},
									{Kind: yaml.ScalarNode, Tag: "!!null", Value: "null"},
								},
							}),
						},
					}),
					"list_null_only_enum": base.CreateSchemaProxy(&base.Schema{
						Type: []string{"array"},
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type: []string{"string"},
								Enum: []*yaml.Node{
									{Kind: yaml.ScalarNode, Tag: "!!null", Value: "null"},
								},
							}),
						},
					}),
					"nested_list_of_list_enum": base.CreateSchemaProxy(&base.Schema{
						Type: []string{"array"},
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type: []string{"array"},
								Items: &base.DynamicValue[*base.SchemaProxy, bool]{
									A: base.CreateSchemaProxy(&base.Schema{
										Type: []string{"string"},
										Enum: []*yaml.Node{
											{Kind: yaml.ScalarNode, Value: "a"},
											{Kind: yaml.ScalarNode, Value: "b"},
										},
									}),
								},
							}),
						},
					}),
				}),
			},
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceListAttribute{
					Name:                     "list_int64_enum_bounds",
					ComputedOptionalRequired: schema.ComputedOptional,
					ElementType: schema.ElementType{
						Int64: &schema.Int64Type{},
					},
					Validators: []schema.ListValidator{
						{
							Custom: &schema.CustomValidator{
								Imports: []code.Import{
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/listvalidator",
									},
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/int64validator",
									},
								},
								SchemaDefinition: "listvalidator.ValueInt64sAre(\nint64validator.OneOf(\n1,\n5,\n),\nint64validator.Between(1, 10),\n)",
							},
						},
					},
				},
				&attrmapper.ResourceListAttribute{
					Name:                     "list_null_only_enum",
					ComputedOptionalRequired: schema.ComputedOptional,
					ElementType: schema.ElementType{
						String: &schema.StringType{},
					},
				},
				&attrmapper.ResourceListAttribute{
					Name:                     "list_nullable_enum",
					ComputedOptionalRequired: schema.ComputedOptional,
					ElementType: schema.ElementType{
						String: &schema.StringType{},
					},
					Validators: []schema.ListValidator{
						{
							Custom: &schema.CustomValidator{
								Imports: []code.Import{
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/listvalidator",
									},
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator",
									},
								},
								SchemaDefinition: "listvalidator.ValueStringsAre(\nstringvalidator.OneOf(\n\"one\",\n),\n)",
							},
						},
					},
				},
				&attrmapper.ResourceListAttribute{
					Name:                     "list_string_enum",
					ComputedOptionalRequired: schema.ComputedOptional,
					ElementType: schema.ElementType{
						String: &schema.StringType{},
					},
					Validators: []schema.ListValidator{
						{
							Custom: &schema.CustomValidator{
								Imports: []code.Import{
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/listvalidator",
									},
								},
								SchemaDefinition: "listvalidator.UniqueValues()",
							},
						},
						{
							Custom: &schema.CustomValidator{
								Imports: []code.Import{
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/listvalidator",
									},
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator",
									},
								},
								SchemaDefinition: "listvalidator.ValueStringsAre(\nstringvalidator.OneOf(\n\"monday\",\n\"tuesday\",\n),\n)",
							},
						},
					},
				},
				&attrmapper.ResourceListAttribute{
					Name:                     "list_untyped_number_enum",
					ComputedOptionalRequired: schema.ComputedOptional,
					ElementType: schema.ElementType{
						Number: &schema.NumberType{},
					},
				},
				&attrmapper.ResourceListAttribute{
					Name:                     "nested_list_of_list_enum",
					ComputedOptionalRequired: schema.ComputedOptional,
					ElementType: schema.ElementType{
						List: &schema.ListType{
							ElementType: schema.ElementType{
								String: &schema.StringType{},
							},
						},
					},
					Validators: []schema.ListValidator{
						{
							Custom: &schema.CustomValidator{
								Imports: []code.Import{
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/listvalidator",
									},
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator",
									},
								},
								SchemaDefinition: "listvalidator.ValueListsAre(\nlistvalidator.ValueStringsAre(\nstringvalidator.OneOf(\n\"a\",\n\"b\",\n),\n),\n)",
							},
						},
					},
				},
				&attrmapper.ResourceSetAttribute{
					Name:                     "set_float64_enum",
					ComputedOptionalRequired: schema.ComputedOptional,
					ElementType: schema.ElementType{
						Float64: &schema.Float64Type{},
					},
					Validators: []schema.SetValidator{
						{
							Custom: &schema.CustomValidator{
								Imports: []code.Import{
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/setvalidator",
									},
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/float64validator",
									},
								},
								SchemaDefinition: "setvalidator.ValueFloat64sAre(\nfloat64validator.OneOf(\n1.5,\n2.5,\n),\n)",
							},
						},
					},
				},
				&attrmapper.ResourceSetAttribute{
					Name:                     "set_string_length_pattern",
					ComputedOptionalRequired: schema.ComputedOptional,
					ElementType: schema.ElementType{
						String: &schema.StringType{},
					},
					Validators: []schema.SetValidator{
						{
							Custom: &schema.CustomValidator{
								Imports: []code.Import{
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/setvalidator",
									},
								},
								SchemaDefinition: "setvalidator.SizeAtLeast(1)",
							},
						},
						{
							Custom: &schema.CustomValidator{
								Imports: []code.Import{
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/setvalidator",
									},
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator",
									},
									{
										Path: "regexp",
									},
								},
								SchemaDefinition: "setvalidator.ValueStringsAre(\nstringvalidator.UTF8LengthBetween(2, 10),\nstringvalidator.RegexMatches(regexp.MustCompile(\"^[a-z]+$\"), \"\"),\n)",
							},
						},
					},
				},
			},
		},
		"unsupported-and-bounds-edge-cases": {
			schema: &base.Schema{
				Type: []string{"object"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"float64_bounds": base.CreateSchemaProxy(&base.Schema{
						Type: []string{"array"},
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type:    []string{"number"},
								Format:  "double",
								Minimum: new(0.5),
								Maximum: new(9.5),
							}),
						},
					}),
					"float64_exclusive_bounds": base.CreateSchemaProxy(&base.Schema{
						Type: []string{"array"},
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type:             []string{"number"},
								Format:           "double",
								Minimum:          new(1.0),
								ExclusiveMinimum: &base.DynamicValue[bool, float64]{N: 0, A: true},
							}),
						},
					}),
					"int64_fractional_min": base.CreateSchemaProxy(&base.Schema{
						Type: []string{"array"},
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type:    []string{"integer"},
								Format:  "int64",
								Minimum: new(1.5),
							}),
						},
					}),
					"mixed_type_pattern_items": base.CreateSchemaProxy(&base.Schema{
						Type: []string{"array"},
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type:      []string{"string", "integer"},
								MinLength: new(int64(3)),
								Pattern:   "^[a-z]+$",
							}),
						},
					}),
					"stringable_union_items": base.CreateSchemaProxy(&base.Schema{
						Type: []string{"array"},
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								AnyOf: []*base.SchemaProxy{
									base.CreateSchemaProxy(&base.Schema{
										Type: []string{"string"},
										Enum: []*yaml.Node{
											{Kind: yaml.ScalarNode, Value: "auto"},
										},
									}),
									base.CreateSchemaProxy(&base.Schema{
										Type: []string{"integer"},
									}),
								},
							}),
						},
					}),
					"unsupported_pattern_items": base.CreateSchemaProxy(&base.Schema{
						Type: []string{"array"},
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type:      []string{"string"},
								MinLength: new(int64(2)),
								Pattern:   "^(?=.*[A-Z]).+$",
							}),
						},
					}),
				}),
			},
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceListAttribute{
					Name:                     "float64_bounds",
					ComputedOptionalRequired: schema.ComputedOptional,
					ElementType: schema.ElementType{
						Float64: &schema.Float64Type{},
					},
					Validators: []schema.ListValidator{
						{
							Custom: &schema.CustomValidator{
								Imports: []code.Import{
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/listvalidator",
									},
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/float64validator",
									},
								},
								SchemaDefinition: "listvalidator.ValueFloat64sAre(\nfloat64validator.Between(0.5, 9.5),\n)",
							},
						},
					},
				},
				&attrmapper.ResourceListAttribute{
					Name:                     "float64_exclusive_bounds",
					ComputedOptionalRequired: schema.ComputedOptional,
					ElementType: schema.ElementType{
						Float64: &schema.Float64Type{},
					},
					Validators: []schema.ListValidator{
						{
							Custom: &schema.CustomValidator{
								Imports: []code.Import{
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/listvalidator",
									},
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/float64validator",
									},
								},
								SchemaDefinition: "listvalidator.ValueFloat64sAre(\nfloat64validator.AtLeast(1),\nfloat64validator.NoneOf(\n1,\n),\n)",
							},
						},
					},
				},
				&attrmapper.ResourceListAttribute{
					Name:                     "int64_fractional_min",
					ComputedOptionalRequired: schema.ComputedOptional,
					ElementType: schema.ElementType{
						Int64: &schema.Int64Type{},
					},
					Validators: []schema.ListValidator{
						{
							Custom: &schema.CustomValidator{
								Imports: []code.Import{
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/listvalidator",
									},
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/int64validator",
									},
								},
								SchemaDefinition: "listvalidator.ValueInt64sAre(\nint64validator.AtLeast(2),\n)",
							},
						},
					},
				},
				&attrmapper.ResourceListAttribute{
					Name:                     "mixed_type_pattern_items",
					ComputedOptionalRequired: schema.ComputedOptional,
					ElementType: schema.ElementType{
						String: &schema.StringType{},
					},
				},
				&attrmapper.ResourceListAttribute{
					Name:                     "stringable_union_items",
					ComputedOptionalRequired: schema.ComputedOptional,
					ElementType: schema.ElementType{
						String: &schema.StringType{},
					},
				},
				&attrmapper.ResourceListAttribute{
					Name:                     "unsupported_pattern_items",
					ComputedOptionalRequired: schema.ComputedOptional,
					ElementType: schema.ElementType{
						String: &schema.StringType{},
					},
					Validators: []schema.ListValidator{
						{
							Custom: &schema.CustomValidator{
								Imports: []code.Import{
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/listvalidator",
									},
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator",
									},
								},
								SchemaDefinition: "listvalidator.ValueStringsAre(\nstringvalidator.UTF8LengthAtLeast(2),\n)",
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

	t.Run("computed resource collection drops element validators", func(t *testing.T) {
		t.Parallel()

		s := oas.OASSchema{
			GlobalSchemaOpts: oas.GlobalSchemaOpts{
				OverrideComputability: schema.Computed,
			},
			Schema: &base.Schema{
				Type: []string{"object"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"days": base.CreateSchemaProxy(&base.Schema{
						Type: []string{"array"},
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type: []string{"string"},
								Enum: []*yaml.Node{
									{Kind: yaml.ScalarNode, Value: "monday"},
								},
							}),
						},
					}),
				}),
			},
		}

		attributes, err := s.BuildResourceAttributes()
		if err != nil {
			t.Fatalf("unexpected error: %s", err)
		}

		expected := attrmapper.ResourceAttributes{
			&attrmapper.ResourceListAttribute{
				Name:                     "days",
				ComputedOptionalRequired: schema.Computed,
				ElementType: schema.ElementType{
					String: &schema.StringType{},
				},
			},
		}

		if diff := cmp.Diff(attributes, expected); diff != "" {
			t.Errorf("unexpected difference: %s", diff)
		}
	})
}

func TestBuildCollectionDataSource(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		schema             *base.Schema
		expectedAttributes attrmapper.DataSourceAttributes
	}{
		"list nested attributes": {
			schema: &base.Schema{
				Type:     []string{"object"},
				Required: []string{"nested_list_prop_required"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"nested_list_prop_required": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"array"},
						Description: "hey there! I'm a list nested array type, required.",
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type:     []string{"object"},
								Required: []string{"nested_int64_required"},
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
						},
					}),
				}),
			},
			expectedAttributes: attrmapper.DataSourceAttributes{
				&attrmapper.DataSourceListNestedAttribute{
					Name:                     "nested_list_prop_required",
					ComputedOptionalRequired: schema.Required,
					Description:              new("hey there! I'm a list nested array type, required."),
					NestedObject: attrmapper.DataSourceNestedAttributeObject{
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
					},
				},
			},
		},
		"list nested attributes deprecated": {
			schema: &base.Schema{
				Type: []string{"object"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"nested_list_prop": base.CreateSchemaProxy(&base.Schema{
						Type:       []string{"array"},
						Deprecated: new(true),
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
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
				&attrmapper.DataSourceListNestedAttribute{
					Name:                     "nested_list_prop",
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
		"list nested attributes validators": {
			schema: &base.Schema{
				Type:     []string{"object"},
				Required: []string{"nested_list_prop_required"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"nested_list_prop_required": base.CreateSchemaProxy(&base.Schema{
						Type:     []string{"array"},
						MinItems: new(int64(1)),
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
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
				&attrmapper.DataSourceListNestedAttribute{
					Name: "nested_list_prop_required",
					NestedObject: attrmapper.DataSourceNestedAttributeObject{
						Attributes: attrmapper.DataSourceAttributes{
							&attrmapper.DataSourceInt64Attribute{
								Name:                     "nested_int64_required",
								ComputedOptionalRequired: schema.Required,
							},
						},
					},
					ComputedOptionalRequired: schema.Required,
					Validators: []schema.ListValidator{
						{
							Custom: &schema.CustomValidator{
								Imports: []code.Import{
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/listvalidator",
									},
								},
								SchemaDefinition: "listvalidator.SizeAtLeast(1)",
							},
						},
					},
				},
			},
		},
		"set nested attributes": {
			schema: &base.Schema{
				Type:     []string{"object"},
				Required: []string{"nested_set_prop_required"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"nested_set_prop_required": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"array"},
						Format:      "set",
						Description: "hey there! I'm a set nested array type, required.",
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type:     []string{"object"},
								Required: []string{"nested_int64_required"},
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
						},
					}),
				}),
			},
			expectedAttributes: attrmapper.DataSourceAttributes{
				&attrmapper.DataSourceSetNestedAttribute{
					Name:                     "nested_set_prop_required",
					ComputedOptionalRequired: schema.Required,
					Description:              new("hey there! I'm a set nested array type, required."),
					NestedObject: attrmapper.DataSourceNestedAttributeObject{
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
					},
				},
			},
		},
		"set nested attributes deprecated": {
			schema: &base.Schema{
				Type: []string{"object"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"nested_set_prop": base.CreateSchemaProxy(&base.Schema{
						Type:       []string{"array"},
						Format:     "set",
						Deprecated: new(true),
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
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
				&attrmapper.DataSourceSetNestedAttribute{
					Name:                     "nested_set_prop",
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
		"set nested attributes validators": {
			schema: &base.Schema{
				Type:     []string{"object"},
				Required: []string{"nested_set_prop_required"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"nested_set_prop_required": base.CreateSchemaProxy(&base.Schema{
						Type:     []string{"array"},
						Format:   "set",
						MinItems: new(int64(1)),
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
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
				&attrmapper.DataSourceSetNestedAttribute{
					Name: "nested_set_prop_required",
					NestedObject: attrmapper.DataSourceNestedAttributeObject{
						Attributes: attrmapper.DataSourceAttributes{
							&attrmapper.DataSourceInt64Attribute{
								Name:                     "nested_int64_required",
								ComputedOptionalRequired: schema.Required,
							},
						},
					},
					ComputedOptionalRequired: schema.Required,
					Validators: []schema.SetValidator{
						{
							Custom: &schema.CustomValidator{
								Imports: []code.Import{
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/setvalidator",
									},
								},
								SchemaDefinition: "setvalidator.SizeAtLeast(1)",
							},
						},
					},
				},
			},
		},
		"list attributes with list and nested object element type": {
			schema: &base.Schema{
				Type:     []string{"object"},
				Required: []string{"nested_list_prop_required"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"nested_list_prop": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"array"},
						Description: "hey there! I'm a list of lists.",
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type: []string{"array"},
								Items: &base.DynamicValue[*base.SchemaProxy, bool]{
									A: base.CreateSchemaProxy(&base.Schema{
										Type: []string{"object"},
										Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
											"float64_prop": base.CreateSchemaProxy(&base.Schema{
												Type:   []string{"number"},
												Format: "double",
											}),
											"int64_prop": base.CreateSchemaProxy(&base.Schema{
												Type:   []string{"integer"},
												Format: "int64",
											}),
										}),
									}),
								},
							}),
						},
					}),
					"nested_list_prop_required": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"array"},
						Description: "hey there! I'm a list of lists, required.",
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type: []string{"array"},
								Items: &base.DynamicValue[*base.SchemaProxy, bool]{
									A: base.CreateSchemaProxy(&base.Schema{
										Type: []string{"object"},
										Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
											"bool_prop": base.CreateSchemaProxy(&base.Schema{
												Type: []string{"boolean"},
											}),
											"string_prop": base.CreateSchemaProxy(&base.Schema{
												Type: []string{"string"},
											}),
										}),
									}),
								},
							}),
						},
					}),
				}),
			},
			expectedAttributes: attrmapper.DataSourceAttributes{
				&attrmapper.DataSourceListAttribute{
					Name:                     "nested_list_prop",
					ComputedOptionalRequired: schema.ComputedOptional,
					Description:              new("hey there! I'm a list of lists."),
					ElementType: schema.ElementType{
						List: &schema.ListType{
							ElementType: schema.ElementType{
								Object: &schema.ObjectType{
									AttributeTypes: []schema.ObjectAttributeType{
										{
											Name:    "float64_prop",
											Float64: &schema.Float64Type{},
										},
										{
											Name:  "int64_prop",
											Int64: &schema.Int64Type{},
										},
									},
								},
							},
						},
					},
				},
				&attrmapper.DataSourceListAttribute{
					Name:                     "nested_list_prop_required",
					ComputedOptionalRequired: schema.Required,
					Description:              new("hey there! I'm a list of lists, required."),
					ElementType: schema.ElementType{
						List: &schema.ListType{
							ElementType: schema.ElementType{
								Object: &schema.ObjectType{
									AttributeTypes: []schema.ObjectAttributeType{
										{
											Name: "bool_prop",
											Bool: &schema.BoolType{},
										},
										{
											Name:   "string_prop",
											String: &schema.StringType{},
										},
									},
								},
							},
						},
					},
				},
			},
		},
		"set attributes with set and nested object element type": {
			schema: &base.Schema{
				Type:     []string{"object"},
				Required: []string{"nested_set_prop_required"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"nested_set_prop": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"array"},
						Format:      "set",
						Description: "hey there! I'm a set of sets.",
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type:   []string{"array"},
								Format: "set",
								Items: &base.DynamicValue[*base.SchemaProxy, bool]{
									A: base.CreateSchemaProxy(&base.Schema{
										Type: []string{"object"},
										Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
											"float64_prop": base.CreateSchemaProxy(&base.Schema{
												Type:   []string{"number"},
												Format: "double",
											}),
											"int64_prop": base.CreateSchemaProxy(&base.Schema{
												Type:   []string{"integer"},
												Format: "int64",
											}),
										}),
									}),
								},
							}),
						},
					}),
					"nested_set_prop_required": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"array"},
						Format:      "set",
						Description: "hey there! I'm a set of sets, required.",
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type:   []string{"array"},
								Format: "set",
								Items: &base.DynamicValue[*base.SchemaProxy, bool]{
									A: base.CreateSchemaProxy(&base.Schema{
										Type: []string{"object"},
										Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
											"bool_prop": base.CreateSchemaProxy(&base.Schema{
												Type: []string{"boolean"},
											}),
											"string_prop": base.CreateSchemaProxy(&base.Schema{
												Type: []string{"string"},
											}),
										}),
									}),
								},
							}),
						},
					}),
				}),
			},
			expectedAttributes: attrmapper.DataSourceAttributes{
				&attrmapper.DataSourceSetAttribute{
					Name:                     "nested_set_prop",
					ComputedOptionalRequired: schema.ComputedOptional,
					Description:              new("hey there! I'm a set of sets."),
					ElementType: schema.ElementType{
						Set: &schema.SetType{
							ElementType: schema.ElementType{
								Object: &schema.ObjectType{
									AttributeTypes: []schema.ObjectAttributeType{
										{
											Name:    "float64_prop",
											Float64: &schema.Float64Type{},
										},
										{
											Name:  "int64_prop",
											Int64: &schema.Int64Type{},
										},
									},
								},
							},
						},
					},
				},
				&attrmapper.DataSourceSetAttribute{
					Name:                     "nested_set_prop_required",
					ComputedOptionalRequired: schema.Required,
					Description:              new("hey there! I'm a set of sets, required."),
					ElementType: schema.ElementType{
						Set: &schema.SetType{
							ElementType: schema.ElementType{
								Object: &schema.ObjectType{
									AttributeTypes: []schema.ObjectAttributeType{
										{
											Name: "bool_prop",
											Bool: &schema.BoolType{},
										},
										{
											Name:   "string_prop",
											String: &schema.StringType{},
										},
									},
								},
							},
						},
					},
				},
			},
		},
		"list and set attribute - nested map results in element type": {
			schema: &base.Schema{
				Type: []string{"object"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"list_with_map": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"array"},
						Description: "hey there! I'm a list with a nested map of objects.",
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type: []string{"object"},
								AdditionalProperties: &base.DynamicValue[*base.SchemaProxy, bool]{
									A: base.CreateSchemaProxy(&base.Schema{
										Type: []string{"object"},
										Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
											"nested_boolean": base.CreateSchemaProxy(&base.Schema{
												Type:        []string{"boolean"},
												Description: "this won't be added, since it will map to element type",
											}),
											"nested_string": base.CreateSchemaProxy(&base.Schema{
												Type:        []string{"string"},
												Description: "this won't be added, since it will map to element type",
											}),
										}),
									}),
								},
							}),
						},
					}),
					"set_with_map": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"array"},
						Format:      "set",
						Description: "hey there! I'm a set with a nested map of objects.",
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type: []string{"object"},
								AdditionalProperties: &base.DynamicValue[*base.SchemaProxy, bool]{
									A: base.CreateSchemaProxy(&base.Schema{
										Type: []string{"object"},
										Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
											"nested_float64": base.CreateSchemaProxy(&base.Schema{
												Type:        []string{"number"},
												Format:      "double",
												Description: "this won't be added, since it will map to element type",
											}),
											"nested_int64": base.CreateSchemaProxy(&base.Schema{
												Type:        []string{"integer"},
												Format:      "int64",
												Description: "this won't be added, since it will map to element type",
											}),
										}),
									}),
								},
							}),
						},
					}),
				}),
			},
			expectedAttributes: attrmapper.DataSourceAttributes{
				&attrmapper.DataSourceListAttribute{
					Name:                     "list_with_map",
					ComputedOptionalRequired: schema.ComputedOptional,
					Description:              new("hey there! I'm a list with a nested map of objects."),
					ElementType: schema.ElementType{
						Map: &schema.MapType{
							ElementType: schema.ElementType{
								Object: &schema.ObjectType{
									AttributeTypes: []schema.ObjectAttributeType{
										{
											Name: "nested_boolean",
											Bool: &schema.BoolType{},
										},
										{
											Name:   "nested_string",
											String: &schema.StringType{},
										},
									},
								},
							},
						},
					},
				},
				&attrmapper.DataSourceSetAttribute{
					Name:                     "set_with_map",
					ComputedOptionalRequired: schema.ComputedOptional,
					Description:              new("hey there! I'm a set with a nested map of objects."),
					ElementType: schema.ElementType{
						Map: &schema.MapType{
							ElementType: schema.ElementType{
								Object: &schema.ObjectType{
									AttributeTypes: []schema.ObjectAttributeType{
										{
											Name:    "nested_float64",
											Float64: &schema.Float64Type{},
										},
										{
											Name:  "nested_int64",
											Int64: &schema.Int64Type{},
										},
									},
								},
							},
						},
					},
				},
			},
		},
		"list and set attributes with element validators": {
			schema: &base.Schema{
				Type: []string{"object"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"list_string_enum": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"array"},
						UniqueItems: new(true),
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type: []string{"string"},
								Enum: []*yaml.Node{
									{Kind: yaml.ScalarNode, Value: "monday"},
									{Kind: yaml.ScalarNode, Value: "tuesday"},
								},
							}),
						},
					}),
					"set_int64_enum": base.CreateSchemaProxy(&base.Schema{
						Type:   []string{"array"},
						Format: "set",
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type:   []string{"integer"},
								Format: "int64",
								Enum: []*yaml.Node{
									{Kind: yaml.ScalarNode, Value: "1"},
									{Kind: yaml.ScalarNode, Value: "2"},
								},
							}),
						},
					}),
				}),
			},
			expectedAttributes: attrmapper.DataSourceAttributes{
				&attrmapper.DataSourceListAttribute{
					Name:                     "list_string_enum",
					ComputedOptionalRequired: schema.ComputedOptional,
					ElementType: schema.ElementType{
						String: &schema.StringType{},
					},
					Validators: []schema.ListValidator{
						{
							Custom: &schema.CustomValidator{
								Imports: []code.Import{
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/listvalidator",
									},
								},
								SchemaDefinition: "listvalidator.UniqueValues()",
							},
						},
						{
							Custom: &schema.CustomValidator{
								Imports: []code.Import{
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/listvalidator",
									},
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator",
									},
								},
								SchemaDefinition: "listvalidator.ValueStringsAre(\nstringvalidator.OneOf(\n\"monday\",\n\"tuesday\",\n),\n)",
							},
						},
					},
				},
				&attrmapper.DataSourceSetAttribute{
					Name:                     "set_int64_enum",
					ComputedOptionalRequired: schema.ComputedOptional,
					ElementType: schema.ElementType{
						Int64: &schema.Int64Type{},
					},
					Validators: []schema.SetValidator{
						{
							Custom: &schema.CustomValidator{
								Imports: []code.Import{
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/setvalidator",
									},
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/int64validator",
									},
								},
								SchemaDefinition: "setvalidator.ValueInt64sAre(\nint64validator.OneOf(\n1,\n2,\n),\n)",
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

	t.Run("computed data source collection drops element validators", func(t *testing.T) {
		t.Parallel()

		s := oas.OASSchema{
			GlobalSchemaOpts: oas.GlobalSchemaOpts{
				OverrideComputability: schema.Computed,
			},
			Schema: &base.Schema{
				Type: []string{"object"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"days": base.CreateSchemaProxy(&base.Schema{
						Type: []string{"array"},
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type: []string{"string"},
								Enum: []*yaml.Node{
									{Kind: yaml.ScalarNode, Value: "monday"},
								},
							}),
						},
					}),
				}),
			},
		}

		attributes, err := s.BuildDataSourceAttributes()
		if err != nil {
			t.Fatalf("unexpected error: %s", err)
		}

		expected := attrmapper.DataSourceAttributes{
			&attrmapper.DataSourceListAttribute{
				Name:                     "days",
				ComputedOptionalRequired: schema.Computed,
				ElementType: schema.ElementType{
					String: &schema.StringType{},
				},
			},
		}

		if diff := cmp.Diff(attributes, expected); diff != "" {
			t.Errorf("unexpected difference: %s", diff)
		}
	})
}

func TestBuildCollectionProvider(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		schema             *base.Schema
		expectedAttributes attrmapper.ProviderAttributes
	}{
		"list nested attributes": {
			schema: &base.Schema{
				Type:     []string{"object"},
				Required: []string{"nested_list_prop_required"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"nested_list_prop_required": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"array"},
						Description: "hey there! I'm a list nested array type, required.",
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type:     []string{"object"},
								Required: []string{"nested_int64_required"},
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
						},
					}),
				}),
			},
			expectedAttributes: attrmapper.ProviderAttributes{
				&attrmapper.ProviderListNestedAttribute{
					Name:             "nested_list_prop_required",
					OptionalRequired: schema.Required,
					Description:      new("hey there! I'm a list nested array type, required."),
					NestedObject: attrmapper.ProviderNestedAttributeObject{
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
					},
				},
			},
		},
		"list nested attributes deprecated": {
			schema: &base.Schema{
				Type: []string{"object"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"nested_list_prop": base.CreateSchemaProxy(&base.Schema{
						Type:       []string{"array"},
						Deprecated: new(true),
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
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
				&attrmapper.ProviderListNestedAttribute{
					Name:               "nested_list_prop",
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
		"list nested attributes validators": {
			schema: &base.Schema{
				Type:     []string{"object"},
				Required: []string{"nested_list_prop_required"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"nested_list_prop_required": base.CreateSchemaProxy(&base.Schema{
						Type:     []string{"array"},
						MinItems: new(int64(1)),
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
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
				&attrmapper.ProviderListNestedAttribute{
					Name: "nested_list_prop_required",
					NestedObject: attrmapper.ProviderNestedAttributeObject{
						Attributes: attrmapper.ProviderAttributes{
							&attrmapper.ProviderInt64Attribute{
								Name:             "nested_int64_required",
								OptionalRequired: schema.Required,
							},
						},
					},
					OptionalRequired: schema.Required,
					Validators: []schema.ListValidator{
						{
							Custom: &schema.CustomValidator{
								Imports: []code.Import{
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/listvalidator",
									},
								},
								SchemaDefinition: "listvalidator.SizeAtLeast(1)",
							},
						},
					},
				},
			},
		},
		"set nested attributes": {
			schema: &base.Schema{
				Type:     []string{"object"},
				Required: []string{"nested_set_prop_required"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"nested_set_prop_required": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"array"},
						Format:      "set",
						Description: "hey there! I'm a set nested array type, required.",
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type:     []string{"object"},
								Required: []string{"nested_int64_required"},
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
						},
					}),
				}),
			},
			expectedAttributes: attrmapper.ProviderAttributes{
				&attrmapper.ProviderSetNestedAttribute{
					Name:             "nested_set_prop_required",
					OptionalRequired: schema.Required,
					Description:      new("hey there! I'm a set nested array type, required."),
					NestedObject: attrmapper.ProviderNestedAttributeObject{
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
					},
				},
			},
		},
		"set nested attributes deprecated": {
			schema: &base.Schema{
				Type: []string{"object"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"nested_set_prop": base.CreateSchemaProxy(&base.Schema{
						Type:       []string{"array"},
						Format:     "set",
						Deprecated: new(true),
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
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
				&attrmapper.ProviderSetNestedAttribute{
					Name:               "nested_set_prop",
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
		"set nested attributes validators": {
			schema: &base.Schema{
				Type:     []string{"object"},
				Required: []string{"nested_set_prop_required"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"nested_set_prop_required": base.CreateSchemaProxy(&base.Schema{
						Type:     []string{"array"},
						Format:   "set",
						MinItems: new(int64(1)),
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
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
				&attrmapper.ProviderSetNestedAttribute{
					Name: "nested_set_prop_required",
					NestedObject: attrmapper.ProviderNestedAttributeObject{
						Attributes: attrmapper.ProviderAttributes{
							&attrmapper.ProviderInt64Attribute{
								Name:             "nested_int64_required",
								OptionalRequired: schema.Required,
							},
						},
					},
					OptionalRequired: schema.Required,
					Validators: []schema.SetValidator{
						{
							Custom: &schema.CustomValidator{
								Imports: []code.Import{
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/setvalidator",
									},
								},
								SchemaDefinition: "setvalidator.SizeAtLeast(1)",
							},
						},
					},
				},
			},
		},
		"list attributes with list and nested object element type": {
			schema: &base.Schema{
				Type:     []string{"object"},
				Required: []string{"nested_list_prop_required"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"nested_list_prop": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"array"},
						Description: "hey there! I'm a list of lists.",
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type: []string{"array"},
								Items: &base.DynamicValue[*base.SchemaProxy, bool]{
									A: base.CreateSchemaProxy(&base.Schema{
										Type: []string{"object"},
										Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
											"float64_prop": base.CreateSchemaProxy(&base.Schema{
												Type:   []string{"number"},
												Format: "double",
											}),
											"int64_prop": base.CreateSchemaProxy(&base.Schema{
												Type:   []string{"integer"},
												Format: "int64",
											}),
										}),
									}),
								},
							}),
						},
					}),
					"nested_list_prop_required": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"array"},
						Description: "hey there! I'm a list of lists, required.",
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type: []string{"array"},
								Items: &base.DynamicValue[*base.SchemaProxy, bool]{
									A: base.CreateSchemaProxy(&base.Schema{
										Type: []string{"object"},
										Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
											"bool_prop": base.CreateSchemaProxy(&base.Schema{
												Type: []string{"boolean"},
											}),
											"string_prop": base.CreateSchemaProxy(&base.Schema{
												Type: []string{"string"},
											}),
										}),
									}),
								},
							}),
						},
					}),
				}),
			},
			expectedAttributes: attrmapper.ProviderAttributes{
				&attrmapper.ProviderListAttribute{
					Name:             "nested_list_prop",
					OptionalRequired: schema.Optional,
					Description:      new("hey there! I'm a list of lists."),
					ElementType: schema.ElementType{
						List: &schema.ListType{
							ElementType: schema.ElementType{
								Object: &schema.ObjectType{
									AttributeTypes: []schema.ObjectAttributeType{
										{
											Name:    "float64_prop",
											Float64: &schema.Float64Type{},
										},
										{
											Name:  "int64_prop",
											Int64: &schema.Int64Type{},
										},
									},
								},
							},
						},
					},
				},
				&attrmapper.ProviderListAttribute{
					Name:             "nested_list_prop_required",
					OptionalRequired: schema.Required,
					Description:      new("hey there! I'm a list of lists, required."),
					ElementType: schema.ElementType{
						List: &schema.ListType{
							ElementType: schema.ElementType{
								Object: &schema.ObjectType{
									AttributeTypes: []schema.ObjectAttributeType{
										{
											Name: "bool_prop",
											Bool: &schema.BoolType{},
										},
										{
											Name:   "string_prop",
											String: &schema.StringType{},
										},
									},
								},
							},
						},
					},
				},
			},
		},
		"set attributes with set and nested object element type": {
			schema: &base.Schema{
				Type:     []string{"object"},
				Required: []string{"nested_set_prop_required"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"nested_set_prop": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"array"},
						Format:      "set",
						Description: "hey there! I'm a set of sets.",
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type:   []string{"array"},
								Format: "set",
								Items: &base.DynamicValue[*base.SchemaProxy, bool]{
									A: base.CreateSchemaProxy(&base.Schema{
										Type: []string{"object"},
										Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
											"float64_prop": base.CreateSchemaProxy(&base.Schema{
												Type:   []string{"number"},
												Format: "double",
											}),
											"int64_prop": base.CreateSchemaProxy(&base.Schema{
												Type:   []string{"integer"},
												Format: "int64",
											}),
										}),
									}),
								},
							}),
						},
					}),
					"nested_set_prop_required": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"array"},
						Format:      "set",
						Description: "hey there! I'm a set of sets, required.",
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type:   []string{"array"},
								Format: "set",
								Items: &base.DynamicValue[*base.SchemaProxy, bool]{
									A: base.CreateSchemaProxy(&base.Schema{
										Type: []string{"object"},
										Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
											"bool_prop": base.CreateSchemaProxy(&base.Schema{
												Type: []string{"boolean"},
											}),
											"string_prop": base.CreateSchemaProxy(&base.Schema{
												Type: []string{"string"},
											}),
										}),
									}),
								},
							}),
						},
					}),
				}),
			},
			expectedAttributes: attrmapper.ProviderAttributes{
				&attrmapper.ProviderSetAttribute{
					Name:             "nested_set_prop",
					OptionalRequired: schema.Optional,
					Description:      new("hey there! I'm a set of sets."),
					ElementType: schema.ElementType{
						Set: &schema.SetType{
							ElementType: schema.ElementType{
								Object: &schema.ObjectType{
									AttributeTypes: []schema.ObjectAttributeType{
										{
											Name:    "float64_prop",
											Float64: &schema.Float64Type{},
										},
										{
											Name:  "int64_prop",
											Int64: &schema.Int64Type{},
										},
									},
								},
							},
						},
					},
				},
				&attrmapper.ProviderSetAttribute{
					Name:             "nested_set_prop_required",
					OptionalRequired: schema.Required,
					Description:      new("hey there! I'm a set of sets, required."),
					ElementType: schema.ElementType{
						Set: &schema.SetType{
							ElementType: schema.ElementType{
								Object: &schema.ObjectType{
									AttributeTypes: []schema.ObjectAttributeType{
										{
											Name: "bool_prop",
											Bool: &schema.BoolType{},
										},
										{
											Name:   "string_prop",
											String: &schema.StringType{},
										},
									},
								},
							},
						},
					},
				},
			},
		},
		"list and set attribute - nested map results in element type": {
			schema: &base.Schema{
				Type: []string{"object"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"list_with_map": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"array"},
						Description: "hey there! I'm a list with a nested map of objects.",
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type: []string{"object"},
								AdditionalProperties: &base.DynamicValue[*base.SchemaProxy, bool]{
									A: base.CreateSchemaProxy(&base.Schema{
										Type: []string{"object"},
										Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
											"nested_boolean": base.CreateSchemaProxy(&base.Schema{
												Type:        []string{"boolean"},
												Description: "this won't be added, since it will map to element type",
											}),
											"nested_string": base.CreateSchemaProxy(&base.Schema{
												Type:        []string{"string"},
												Description: "this won't be added, since it will map to element type",
											}),
										}),
									}),
								},
							}),
						},
					}),
					"set_with_map": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"array"},
						Format:      "set",
						Description: "hey there! I'm a set with a nested map of objects.",
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type: []string{"object"},
								AdditionalProperties: &base.DynamicValue[*base.SchemaProxy, bool]{
									A: base.CreateSchemaProxy(&base.Schema{
										Type: []string{"object"},
										Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
											"nested_float64": base.CreateSchemaProxy(&base.Schema{
												Type:        []string{"number"},
												Format:      "double",
												Description: "this won't be added, since it will map to element type",
											}),
											"nested_int64": base.CreateSchemaProxy(&base.Schema{
												Type:        []string{"integer"},
												Format:      "int64",
												Description: "this won't be added, since it will map to element type",
											}),
										}),
									}),
								},
							}),
						},
					}),
				}),
			},
			expectedAttributes: attrmapper.ProviderAttributes{
				&attrmapper.ProviderListAttribute{
					Name:             "list_with_map",
					OptionalRequired: schema.Optional,
					Description:      new("hey there! I'm a list with a nested map of objects."),
					ElementType: schema.ElementType{
						Map: &schema.MapType{
							ElementType: schema.ElementType{
								Object: &schema.ObjectType{
									AttributeTypes: []schema.ObjectAttributeType{
										{
											Name: "nested_boolean",
											Bool: &schema.BoolType{},
										},
										{
											Name:   "nested_string",
											String: &schema.StringType{},
										},
									},
								},
							},
						},
					},
				},
				&attrmapper.ProviderSetAttribute{
					Name:             "set_with_map",
					OptionalRequired: schema.Optional,
					Description:      new("hey there! I'm a set with a nested map of objects."),
					ElementType: schema.ElementType{
						Map: &schema.MapType{
							ElementType: schema.ElementType{
								Object: &schema.ObjectType{
									AttributeTypes: []schema.ObjectAttributeType{
										{
											Name:    "nested_float64",
											Float64: &schema.Float64Type{},
										},
										{
											Name:  "nested_int64",
											Int64: &schema.Int64Type{},
										},
									},
								},
							},
						},
					},
				},
			},
		},
		"list and set attributes with element validators": {
			schema: &base.Schema{
				Type: []string{"object"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"list_string_enum": base.CreateSchemaProxy(&base.Schema{
						Type: []string{"array"},
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type: []string{"string"},
								Enum: []*yaml.Node{
									{Kind: yaml.ScalarNode, Value: "monday"},
									{Kind: yaml.ScalarNode, Value: "tuesday"},
								},
							}),
						},
					}),
					"set_float64_enum": base.CreateSchemaProxy(&base.Schema{
						Type:   []string{"array"},
						Format: "set",
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type:   []string{"number"},
								Format: "float",
								Enum: []*yaml.Node{
									{Kind: yaml.ScalarNode, Value: "1.5"},
								},
							}),
						},
					}),
				}),
			},
			expectedAttributes: attrmapper.ProviderAttributes{
				&attrmapper.ProviderListAttribute{
					Name:             "list_string_enum",
					OptionalRequired: schema.Optional,
					ElementType: schema.ElementType{
						String: &schema.StringType{},
					},
					Validators: []schema.ListValidator{
						{
							Custom: &schema.CustomValidator{
								Imports: []code.Import{
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/listvalidator",
									},
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator",
									},
								},
								SchemaDefinition: "listvalidator.ValueStringsAre(\nstringvalidator.OneOf(\n\"monday\",\n\"tuesday\",\n),\n)",
							},
						},
					},
				},
				&attrmapper.ProviderSetAttribute{
					Name:             "set_float64_enum",
					OptionalRequired: schema.Optional,
					ElementType: schema.ElementType{
						Float64: &schema.Float64Type{},
					},
					Validators: []schema.SetValidator{
						{
							Custom: &schema.CustomValidator{
								Imports: []code.Import{
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/setvalidator",
									},
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/float64validator",
									},
								},
								SchemaDefinition: "setvalidator.ValueFloat64sAre(\nfloat64validator.OneOf(\n1.5,\n),\n)",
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

func TestGetListValidators(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		schema   oas.OASSchema
		expected []schema.ListValidator
	}{
		"none": {
			schema: oas.OASSchema{
				Schema: &base.Schema{
					Type: []string{"array"},
				},
			},
			expected: nil,
		},
		"maxItems": {
			schema: oas.OASSchema{
				Schema: &base.Schema{
					Type:     []string{"array"},
					MaxItems: new(int64(123)),
				},
			},
			expected: []schema.ListValidator{
				{
					Custom: &schema.CustomValidator{
						Imports: []code.Import{
							{
								Path: "github.com/hashicorp/terraform-plugin-framework-validators/listvalidator",
							},
						},
						SchemaDefinition: "listvalidator.SizeAtMost(123)",
					},
				},
			},
		},
		"maxItems-and-minItems": {
			schema: oas.OASSchema{
				Schema: &base.Schema{
					Type:     []string{"array"},
					MinItems: new(int64(123)),
					MaxItems: new(int64(456)),
				},
			},
			expected: []schema.ListValidator{
				{
					Custom: &schema.CustomValidator{
						Imports: []code.Import{
							{
								Path: "github.com/hashicorp/terraform-plugin-framework-validators/listvalidator",
							},
						},
						SchemaDefinition: "listvalidator.SizeBetween(123, 456)",
					},
				},
			},
		},
		"minItems": {
			schema: oas.OASSchema{
				Schema: &base.Schema{
					Type:     []string{"array"},
					MinItems: new(int64(123)),
				},
			},
			expected: []schema.ListValidator{
				{
					Custom: &schema.CustomValidator{
						Imports: []code.Import{
							{
								Path: "github.com/hashicorp/terraform-plugin-framework-validators/listvalidator",
							},
						},
						SchemaDefinition: "listvalidator.SizeAtLeast(123)",
					},
				},
			},
		},
		"uniqueItems": {
			schema: oas.OASSchema{
				Schema: &base.Schema{
					Type:        []string{"array"},
					UniqueItems: new(true),
				},
			},
			expected: []schema.ListValidator{
				{
					Custom: &schema.CustomValidator{
						Imports: []code.Import{
							{
								Path: "github.com/hashicorp/terraform-plugin-framework-validators/listvalidator",
							},
						},
						SchemaDefinition: "listvalidator.UniqueValues()",
					},
				},
			},
		},
		"uniqueItems-and-string-enum-items": {
			schema: oas.OASSchema{
				Schema: &base.Schema{
					Type:        []string{"array"},
					UniqueItems: new(true),
					Items: &base.DynamicValue[*base.SchemaProxy, bool]{
						A: base.CreateSchemaProxy(&base.Schema{
							Type: []string{"string"},
							Enum: []*yaml.Node{
								{Kind: yaml.ScalarNode, Value: "monday"},
								{Kind: yaml.ScalarNode, Value: "tuesday"},
							},
						}),
					},
				},
			},
			expected: []schema.ListValidator{
				{
					Custom: &schema.CustomValidator{
						Imports: []code.Import{
							{
								Path: "github.com/hashicorp/terraform-plugin-framework-validators/listvalidator",
							},
						},
						SchemaDefinition: "listvalidator.UniqueValues()",
					},
				},
				{
					Custom: &schema.CustomValidator{
						Imports: []code.Import{
							{
								Path: "github.com/hashicorp/terraform-plugin-framework-validators/listvalidator",
							},
							{
								Path: "github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator",
							},
						},
						SchemaDefinition: "listvalidator.ValueStringsAre(\nstringvalidator.OneOf(\n\"monday\",\n\"tuesday\",\n),\n)",
					},
				},
			},
		},
		"prefixItems-skips-item-validator": {
			schema: oas.OASSchema{
				Schema: &base.Schema{
					Type:     []string{"array"},
					MinItems: new(int64(1)),
					PrefixItems: []*base.SchemaProxy{
						base.CreateSchemaProxy(&base.Schema{
							Type: []string{"string"},
						}),
					},
					Items: &base.DynamicValue[*base.SchemaProxy, bool]{
						A: base.CreateSchemaProxy(&base.Schema{
							Type: []string{"string"},
							Enum: []*yaml.Node{
								{Kind: yaml.ScalarNode, Value: "a"},
								{Kind: yaml.ScalarNode, Value: "b"},
							},
						}),
					},
				},
			},
			expected: []schema.ListValidator{
				{
					Custom: &schema.CustomValidator{
						Imports: []code.Import{
							{
								Path: "github.com/hashicorp/terraform-plugin-framework-validators/listvalidator",
							},
						},
						SchemaDefinition: "listvalidator.SizeAtLeast(1)",
					},
				},
			},
		},
	}

	for name, testCase := range testCases {

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := testCase.schema.GetListValidators()

			if diff := cmp.Diff(got, testCase.expected); diff != "" {
				t.Errorf("unexpected difference: %s", diff)
			}
		})
	}
}

func TestGetSetValidators(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		schema   oas.OASSchema
		expected []schema.SetValidator
	}{
		"none": {
			schema: oas.OASSchema{
				Schema: &base.Schema{
					Type:   []string{"array"},
					Format: "set",
				},
			},
			expected: nil,
		},
		"maxItems": {
			schema: oas.OASSchema{
				Schema: &base.Schema{
					Type:     []string{"array"},
					Format:   "set",
					MaxItems: new(int64(123)),
				},
			},
			expected: []schema.SetValidator{
				{
					Custom: &schema.CustomValidator{
						Imports: []code.Import{
							{
								Path: "github.com/hashicorp/terraform-plugin-framework-validators/setvalidator",
							},
						},
						SchemaDefinition: "setvalidator.SizeAtMost(123)",
					},
				},
			},
		},
		"maxItems-and-minItems": {
			schema: oas.OASSchema{
				Schema: &base.Schema{
					Type:     []string{"array"},
					Format:   "set",
					MinItems: new(int64(123)),
					MaxItems: new(int64(456)),
				},
			},
			expected: []schema.SetValidator{
				{
					Custom: &schema.CustomValidator{
						Imports: []code.Import{
							{
								Path: "github.com/hashicorp/terraform-plugin-framework-validators/setvalidator",
							},
						},
						SchemaDefinition: "setvalidator.SizeBetween(123, 456)",
					},
				},
			},
		},
		"minItems": {
			schema: oas.OASSchema{
				Schema: &base.Schema{
					Type:     []string{"array"},
					Format:   "set",
					MinItems: new(int64(123)),
				},
			},
			expected: []schema.SetValidator{
				{
					Custom: &schema.CustomValidator{
						Imports: []code.Import{
							{
								Path: "github.com/hashicorp/terraform-plugin-framework-validators/setvalidator",
							},
						},
						SchemaDefinition: "setvalidator.SizeAtLeast(123)",
					},
				},
			},
		},
		"minItems-and-string-enum-items": {
			schema: oas.OASSchema{
				Schema: &base.Schema{
					Type:     []string{"array"},
					Format:   "set",
					MinItems: new(int64(1)),
					Items: &base.DynamicValue[*base.SchemaProxy, bool]{
						A: base.CreateSchemaProxy(&base.Schema{
							Type: []string{"string"},
							Enum: []*yaml.Node{
								{Kind: yaml.ScalarNode, Value: "monday"},
								{Kind: yaml.ScalarNode, Value: "tuesday"},
							},
						}),
					},
				},
			},
			expected: []schema.SetValidator{
				{
					Custom: &schema.CustomValidator{
						Imports: []code.Import{
							{
								Path: "github.com/hashicorp/terraform-plugin-framework-validators/setvalidator",
							},
						},
						SchemaDefinition: "setvalidator.SizeAtLeast(1)",
					},
				},
				{
					Custom: &schema.CustomValidator{
						Imports: []code.Import{
							{
								Path: "github.com/hashicorp/terraform-plugin-framework-validators/setvalidator",
							},
							{
								Path: "github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator",
							},
						},
						SchemaDefinition: "setvalidator.ValueStringsAre(\nstringvalidator.OneOf(\n\"monday\",\n\"tuesday\",\n),\n)",
					},
				},
			},
		},
		"prefixItems-skips-item-validator": {
			schema: oas.OASSchema{
				Schema: &base.Schema{
					Type:     []string{"array"},
					Format:   "set",
					MinItems: new(int64(1)),
					PrefixItems: []*base.SchemaProxy{
						base.CreateSchemaProxy(&base.Schema{
							Type: []string{"string"},
						}),
					},
					Items: &base.DynamicValue[*base.SchemaProxy, bool]{
						A: base.CreateSchemaProxy(&base.Schema{
							Type: []string{"string"},
							Enum: []*yaml.Node{
								{Kind: yaml.ScalarNode, Value: "a"},
								{Kind: yaml.ScalarNode, Value: "b"},
							},
						}),
					},
				},
			},
			expected: []schema.SetValidator{
				{
					Custom: &schema.CustomValidator{
						Imports: []code.Import{
							{
								Path: "github.com/hashicorp/terraform-plugin-framework-validators/setvalidator",
							},
						},
						SchemaDefinition: "setvalidator.SizeAtLeast(1)",
					},
				},
			},
		},
	}

	for name, testCase := range testCases {

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := testCase.schema.GetSetValidators()

			if diff := cmp.Diff(got, testCase.expected); diff != "" {
				t.Errorf("unexpected difference: %s", diff)
			}
		})
	}
}

func TestBuildSchema_AllOfPrefixItems(t *testing.T) {
	t.Parallel()

	t.Run("allOf list preserves sibling prefixItems and skips ValueStringsAre", func(t *testing.T) {
		t.Parallel()

		targetPrefix := []*base.SchemaProxy{}
		siblingPrefix := []*base.SchemaProxy{
			base.CreateSchemaProxy(&base.Schema{Type: []string{"string"}}),
		}
		target := base.CreateSchemaProxy(&base.Schema{
			Type:        []string{"array"},
			PrefixItems: targetPrefix,
			Items: &base.DynamicValue[*base.SchemaProxy, bool]{
				A: base.CreateSchemaProxy(&base.Schema{
					Type: []string{"string"},
					Enum: []*yaml.Node{
						{Kind: yaml.ScalarNode, Value: "a"},
						{Kind: yaml.ScalarNode, Value: "b"},
					},
				}),
			},
		})
		root := base.CreateSchemaProxy(&base.Schema{
			Type: []string{"object"},
			Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
				"tuple_list": base.CreateSchemaProxy(&base.Schema{
					MinItems:    new(int64(1)),
					PrefixItems: siblingPrefix,
					AllOf:       []*base.SchemaProxy{target},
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
			&attrmapper.ResourceListAttribute{
				Name:                     "tuple_list",
				ComputedOptionalRequired: schema.ComputedOptional,
				ElementType:              schema.ElementType{String: &schema.StringType{}},
				Validators: []schema.ListValidator{
					{
						Custom: &schema.CustomValidator{
							Imports:          []code.Import{{Path: "github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"}},
							SchemaDefinition: "listvalidator.SizeAtLeast(1)",
						},
					},
				},
			},
		}
		if diff := cmp.Diff(attrs, expected); diff != "" {
			t.Errorf("unexpected difference: %s", diff)
		}
	})

	t.Run("allOf set with target prefixItems and sibling items skips ValueStringsAre", func(t *testing.T) {
		t.Parallel()

		target := base.CreateSchemaProxy(&base.Schema{
			Type:   []string{"array"},
			Format: "set",
			PrefixItems: []*base.SchemaProxy{
				base.CreateSchemaProxy(&base.Schema{Type: []string{"string"}}),
			},
		})
		root := base.CreateSchemaProxy(&base.Schema{
			Type: []string{"object"},
			Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
				"tuple_set": base.CreateSchemaProxy(&base.Schema{
					MinItems: new(int64(1)),
					Items: &base.DynamicValue[*base.SchemaProxy, bool]{
						A: base.CreateSchemaProxy(&base.Schema{
							Type: []string{"string"},
							Enum: []*yaml.Node{
								{Kind: yaml.ScalarNode, Value: "a"},
								{Kind: yaml.ScalarNode, Value: "b"},
							},
						}),
					},
					AllOf: []*base.SchemaProxy{target},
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
			&attrmapper.ResourceSetAttribute{
				Name:                     "tuple_set",
				ComputedOptionalRequired: schema.ComputedOptional,
				ElementType:              schema.ElementType{String: &schema.StringType{}},
				Validators: []schema.SetValidator{
					{
						Custom: &schema.CustomValidator{
							Imports:          []code.Import{{Path: "github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"}},
							SchemaDefinition: "setvalidator.SizeAtLeast(1)",
						},
					},
				},
			},
		}
		if diff := cmp.Diff(attrs, expected); diff != "" {
			t.Errorf("unexpected difference: %s", diff)
		}
	})
}
