// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package oas_test

import (
	"errors"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-codegen-spec/code"
	"github.com/hashicorp/terraform-plugin-codegen-spec/schema"
	"github.com/pb33f/go-yaml"

	"github.com/doitintl/terraform-plugin-codegen-openapi/internal/mapper/attrmapper"
	"github.com/doitintl/terraform-plugin-codegen-openapi/internal/mapper/oas"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/pb33f/libopenapi/datamodel/high/base"
	high "github.com/pb33f/libopenapi/datamodel/high/v3"
	"github.com/pb33f/libopenapi/orderedmap"
)

func TestBuildSchemaFromRequest(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		op             *high.Operation
		expectedSchema *oas.OASSchema
	}{
		"default to application/json": {
			op: &high.Operation{
				RequestBody: &high.RequestBody{
					Content: orderedmap.ToOrderedMap(map[string]*high.MediaType{
						"application/xml": {
							Schema: base.CreateSchemaProxy(&base.Schema{
								Description: "this is the wrong one!",
								Type:        []string{"boolean"},
							}),
						},
						"application/json": {
							Schema: base.CreateSchemaProxy(&base.Schema{
								Description: "this is the correct one!",
								Type:        []string{"string"},
							}),
						},
					}),
				},
			},
			expectedSchema: &oas.OASSchema{
				Type: "string",
				Schema: &base.Schema{
					Description: "this is the correct one!",
					Type:        []string{"string"},
				},
			},
		},
		"utilizes other media types in sorted order": {
			op: &high.Operation{
				RequestBody: &high.RequestBody{
					Content: orderedmap.ToOrderedMap(map[string]*high.MediaType{
						"application/xml": {
							Schema: base.CreateSchemaProxy(&base.Schema{
								Description: "this won't be used because of sorting!",
								Type:        []string{"boolean"},
							}),
						},
						"application/jay-son": {
							Schema: base.CreateSchemaProxy(&base.Schema{
								Description: "this is will get used because of sorting!",
								Type:        []string{"string"},
							}),
						},
					}),
				},
			},
			expectedSchema: &oas.OASSchema{
				Type: "string",
				Schema: &base.Schema{
					Description: "this is will get used because of sorting!",
					Type:        []string{"string"},
				},
			},
		},
		"utilizes other media types when nil schemas in priority media types": {
			op: &high.Operation{
				RequestBody: &high.RequestBody{
					Content: orderedmap.ToOrderedMap(map[string]*high.MediaType{
						"application/json": {
							Schema: nil,
						},
						"application/starts-with-ayyy-son": {
							Schema: nil,
						},
						"application/xml": {
							Schema: base.CreateSchemaProxy(&base.Schema{
								Description: "this will get used!",
								Type:        []string{"string"},
							}),
						},
					}),
				},
			},
			expectedSchema: &oas.OASSchema{
				Type: "string",
				Schema: &base.Schema{
					Description: "this will get used!",
					Type:        []string{"string"},
				},
			},
		},
	}

	for name, testCase := range testCases {

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := oas.BuildSchemaFromRequest(testCase.op, oas.SchemaOpts{}, oas.GlobalSchemaOpts{})
			if err != nil {
				t.Fatalf("unexpected error: %s", err)
			}

			if diff := cmp.Diff(got, testCase.expectedSchema, cmpopts.IgnoreUnexported(base.Schema{}, oas.OASSchema{})); diff != "" {
				t.Errorf("unexpected difference: %s", diff)
			}
		})
	}
}

func TestBuildSchemaFromRequest_Errors(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		op               *high.Operation
		expectedErrRegex string
	}{
		"nil op": {
			op:               nil,
			expectedErrRegex: oas.ErrSchemaNotFound.Error(),
		},
		"nil request body": {
			op: &high.Operation{
				RequestBody: nil,
			},
			expectedErrRegex: oas.ErrSchemaNotFound.Error(),
		},
		"empty request body content": {
			op: &high.Operation{
				RequestBody: &high.RequestBody{},
			},
			expectedErrRegex: oas.ErrSchemaNotFound.Error(),
		},
		"no media type schemas": {
			op: &high.Operation{
				RequestBody: &high.RequestBody{
					Content: orderedmap.ToOrderedMap(map[string]*high.MediaType{
						"application/json": {
							Schema: nil,
						},
						"application/xml": {
							Schema: nil,
						},
					}),
				},
			},
			expectedErrRegex: oas.ErrSchemaNotFound.Error(),
		},
	}

	for name, testCase := range testCases {

		errRegex := regexp.MustCompile(testCase.expectedErrRegex)

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, err := oas.BuildSchemaFromRequest(testCase.op, oas.SchemaOpts{}, oas.GlobalSchemaOpts{})

			if err == nil {
				t.Errorf("Expected err to match %q, got nil", testCase.expectedErrRegex)
				return
			}
			if !errRegex.Match([]byte(err.Error())) {
				t.Errorf("Expected error to match %q, got %q", testCase.expectedErrRegex, err.Error())
			}
		})
	}
}

func TestBuildSchemaFromResponse(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		op             *high.Operation
		expectedSchema *oas.OASSchema
	}{
		"default to 200 and application/json": {
			op: &high.Operation{
				Responses: &high.Responses{
					Codes: orderedmap.ToOrderedMap(map[string]*high.Response{
						"201": {
							Content: orderedmap.ToOrderedMap(map[string]*high.MediaType{
								"application/json": {
									Schema: base.CreateSchemaProxy(&base.Schema{
										Description: "this is the wrong one!",
										Type:        []string{"boolean"},
									}),
								},
							}),
						},
						"200": {
							Content: orderedmap.ToOrderedMap(map[string]*high.MediaType{
								"application/xml": {
									Schema: base.CreateSchemaProxy(&base.Schema{
										Description: "this is the wrong one!",
										Type:        []string{"boolean"},
									}),
								},
								"application/json": {
									Schema: base.CreateSchemaProxy(&base.Schema{
										Description: "this is the correct one!",
										Type:        []string{"string"},
									}),
								},
							}),
						},
					}),
				},
			},
			expectedSchema: &oas.OASSchema{
				Type: "string",
				Schema: &base.Schema{
					Description: "this is the correct one!",
					Type:        []string{"string"},
				},
			},
		},
		"fallback to 201 and application/json": {
			op: &high.Operation{
				Responses: &high.Responses{
					Codes: orderedmap.ToOrderedMap(map[string]*high.Response{
						"204": {
							Content: orderedmap.ToOrderedMap(map[string]*high.MediaType{
								"application/json": {
									Schema: base.CreateSchemaProxy(&base.Schema{
										Description: "this is the wrong one!",
										Type:        []string{"boolean"},
									}),
								},
							}),
						},
						"201": {
							Content: orderedmap.ToOrderedMap(map[string]*high.MediaType{
								"application/xml": {
									Schema: base.CreateSchemaProxy(&base.Schema{
										Description: "this is the wrong one!",
										Type:        []string{"boolean"},
									}),
								},
								"application/json": {
									Schema: base.CreateSchemaProxy(&base.Schema{
										Description: "this is the correct one!",
										Type:        []string{"string"},
									}),
								},
							}),
						},
					}),
				},
			},
			expectedSchema: &oas.OASSchema{
				Type: "string",
				Schema: &base.Schema{
					Description: "this is the correct one!",
					Type:        []string{"string"},
				},
			},
		},
		"fallback to success code and any media type in sorted order": {
			op: &high.Operation{
				Responses: &high.Responses{
					Codes: orderedmap.ToOrderedMap(map[string]*high.Response{
						"304": {
							Content: orderedmap.ToOrderedMap(map[string]*high.MediaType{
								"application/json": {
									Schema: base.CreateSchemaProxy(&base.Schema{
										Description: "this is the wrong one!",
										Type:        []string{"boolean"},
									}),
								},
							}),
						},
						"204": {
							Content: orderedmap.ToOrderedMap(map[string]*high.MediaType{
								"application/xml": {
									Schema: base.CreateSchemaProxy(&base.Schema{
										Description: "this is the wrong one!",
										Type:        []string{"boolean"},
									}),
								},
								"application/jay-son": {
									Schema: base.CreateSchemaProxy(&base.Schema{
										Description: "this is the correct one!",
										Type:        []string{"string"},
									}),
								},
							}),
						},
					}),
				},
			},
			expectedSchema: &oas.OASSchema{
				Type: "string",
				Schema: &base.Schema{
					Description: "this is the correct one!",
					Type:        []string{"string"},
				},
			},
		},
	}

	for name, testCase := range testCases {

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := oas.BuildSchemaFromResponse(testCase.op, oas.SchemaOpts{}, oas.GlobalSchemaOpts{})
			if err != nil {
				t.Fatalf("unexpected error: %s", err)
			}

			if diff := cmp.Diff(got, testCase.expectedSchema, cmpopts.IgnoreUnexported(base.Schema{}, oas.OASSchema{})); diff != "" {
				t.Errorf("unexpected difference: %s", diff)
			}
		})
	}
}

func TestBuildSchemaFromCreateResponse(t *testing.T) {
	t.Parallel()

	jsonContent := func(description string) *orderedmap.Map[string, *high.MediaType] {
		return orderedmap.ToOrderedMap(map[string]*high.MediaType{
			"application/json": {
				Schema: base.CreateSchemaProxy(&base.Schema{
					Description: description,
					Type:        []string{"string"},
				}),
			},
		})
	}
	expected := &oas.OASSchema{
		Type: "string",
		Schema: &base.Schema{
			Description: "this is the correct one!",
			Type:        []string{"string"},
		},
	}

	testCases := map[string]struct {
		op             *high.Operation
		expectedSchema *oas.OASSchema
	}{
		"prefer 201 over 200": {
			op: &high.Operation{
				Responses: &high.Responses{
					Codes: orderedmap.ToOrderedMap(map[string]*high.Response{
						"200": {Content: jsonContent("this is the dry-run preview, the wrong one!")},
						"201": {Content: jsonContent("this is the correct one!")},
					}),
				},
			},
			expectedSchema: expected,
		},
		"fallback to 200": {
			op: &high.Operation{
				Responses: &high.Responses{
					Codes: orderedmap.ToOrderedMap(map[string]*high.Response{
						"202": {Content: jsonContent("this is the wrong one!")},
						"200": {Content: jsonContent("this is the correct one!")},
					}),
				},
			},
			expectedSchema: expected,
		},
		"fallback to success code in sorted order": {
			op: &high.Operation{
				Responses: &high.Responses{
					Codes: orderedmap.ToOrderedMap(map[string]*high.Response{
						"304": {Content: jsonContent("this is the wrong one!")},
						"204": {Content: jsonContent("this is the wrong one!")},
						"202": {Content: jsonContent("this is the correct one!")},
					}),
				},
			},
			expectedSchema: expected,
		},
	}

	for name, testCase := range testCases {

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := oas.BuildSchemaFromCreateResponse(testCase.op, oas.SchemaOpts{}, oas.GlobalSchemaOpts{})
			if err != nil {
				t.Fatalf("unexpected error: %s", err)
			}

			if diff := cmp.Diff(got, testCase.expectedSchema, cmpopts.IgnoreUnexported(base.Schema{}, oas.OASSchema{})); diff != "" {
				t.Errorf("unexpected difference: %s", diff)
			}
		})
	}
}

func TestBuildSchemaFromCreateResponse_Errors(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		op *high.Operation
	}{
		"nil op": {
			op: nil,
		},
		"nil responses": {
			op: &high.Operation{
				Responses: nil,
			},
		},
		"empty response codes": {
			op: &high.Operation{
				Responses: &high.Responses{},
			},
		},
		// The 200 next to a 201 is not the created resource, so it must not stand in for a 201 without a schema.
		"201 response code with no valid schema does not fall back to 200": {
			op: &high.Operation{
				Responses: &high.Responses{
					Codes: orderedmap.ToOrderedMap(map[string]*high.Response{
						"200": {
							Content: orderedmap.ToOrderedMap(map[string]*high.MediaType{
								"application/json": {
									Schema: base.CreateSchemaProxy(&base.Schema{
										Description: "this won't be used!",
										Type:        []string{"string"},
									}),
								},
							}),
						},
						"201": {},
					}),
				},
			},
		},
	}

	for name, testCase := range testCases {

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, err := oas.BuildSchemaFromCreateResponse(testCase.op, oas.SchemaOpts{}, oas.GlobalSchemaOpts{})
			if !errors.Is(err, oas.ErrSchemaNotFound) {
				t.Fatalf("expected %q, got %v", oas.ErrSchemaNotFound, err)
			}
		})
	}
}

func TestBuildSchemaFromResponse_Errors(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		op               *high.Operation
		expectedErrRegex string
	}{
		"nil op": {
			op:               nil,
			expectedErrRegex: oas.ErrSchemaNotFound.Error(),
		},
		"nil responses": {
			op: &high.Operation{
				Responses: nil,
			},
			expectedErrRegex: oas.ErrSchemaNotFound.Error(),
		},
		"empty response codes": {
			op: &high.Operation{
				Responses: &high.Responses{},
			},
			expectedErrRegex: oas.ErrSchemaNotFound.Error(),
		},
		"no success response code media type schemas": {
			op: &high.Operation{
				Responses: &high.Responses{
					Codes: orderedmap.ToOrderedMap(map[string]*high.Response{
						"300": {
							Content: orderedmap.ToOrderedMap(map[string]*high.MediaType{
								"application/json": {
									Schema: base.CreateSchemaProxy(&base.Schema{
										Description: "this won't be used!",
										Type:        []string{"string"},
									}),
								},
							}),
						},
						"skip-me!": {
							Content: orderedmap.ToOrderedMap(map[string]*high.MediaType{
								"application/json": {
									Schema: base.CreateSchemaProxy(&base.Schema{
										Description: "this won't be used!",
										Type:        []string{"string"},
									}),
								},
							}),
						},
						"199": {
							Content: orderedmap.ToOrderedMap(map[string]*high.MediaType{
								"application/json": {
									Schema: base.CreateSchemaProxy(&base.Schema{
										Description: "this won't be used!",
										Type:        []string{"string"},
									}),
								},
							}),
						},
					}),
				},
			},
			expectedErrRegex: oas.ErrSchemaNotFound.Error(),
		},
		"200 response code with no valid schema": {
			op: &high.Operation{
				Responses: &high.Responses{
					Codes: orderedmap.ToOrderedMap(map[string]*high.Response{
						"200": {
							Content: orderedmap.ToOrderedMap(map[string]*high.MediaType{
								"application/json": {
									Schema: nil,
								},
							}),
						},
					}),
				},
			},
			expectedErrRegex: oas.ErrSchemaNotFound.Error(),
		},
		"201 response code with no valid schema": {
			op: &high.Operation{
				Responses: &high.Responses{
					Codes: orderedmap.ToOrderedMap(map[string]*high.Response{
						"201": {
							Content: orderedmap.ToOrderedMap(map[string]*high.MediaType{
								"application/json": {
									Schema: nil,
								},
							}),
						},
					}),
				},
			},
			expectedErrRegex: oas.ErrSchemaNotFound.Error(),
		},
		"success response code with no valid schema": {
			op: &high.Operation{
				Responses: &high.Responses{
					Codes: orderedmap.ToOrderedMap(map[string]*high.Response{
						"204": {
							Content: orderedmap.ToOrderedMap(map[string]*high.MediaType{
								"application/json": {
									Schema: nil,
								},
							}),
						},
					}),
				},
			},
			expectedErrRegex: oas.ErrSchemaNotFound.Error(),
		},
	}

	for name, testCase := range testCases {

		errRegex := regexp.MustCompile(testCase.expectedErrRegex)

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, err := oas.BuildSchemaFromResponse(testCase.op, oas.SchemaOpts{}, oas.GlobalSchemaOpts{})

			if err == nil {
				t.Fatalf("Expected err to match %q, got nil", testCase.expectedErrRegex)
			}
			if !errRegex.Match([]byte(err.Error())) {
				t.Errorf("Expected error to match %q, got %q", testCase.expectedErrRegex, err.Error())
			}
		})
	}
}

func TestBuildSchema_MultiTypes(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		schemaProxy        *base.SchemaProxy
		expectedAttributes attrmapper.ResourceAttributes
	}{
		"nullable type - Type array": {
			schemaProxy: base.CreateSchemaProxy(&base.Schema{
				Type:     []string{"object"},
				Required: []string{"nullable_string_two"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"nullable_string_one": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"null", "string"},
						Description: "hey there! I'm a nullable string type.",
					}),
					"nullable_string_two": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"string", "null"},
						Description: "hey there! I'm a nullable string type, required.",
					}),
				}),
			}),
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceStringAttribute{
					Name:                     "nullable_string_one",
					ComputedOptionalRequired: schema.ComputedOptional,
					Description:              new("hey there! I'm a nullable string type."),
				},
				&attrmapper.ResourceStringAttribute{
					Name:                     "nullable_string_two",
					ComputedOptionalRequired: schema.Required,
					Description:              new("hey there! I'm a nullable string type, required."),
				},
			},
		},
		"stringable types - Type array": {
			schemaProxy: base.CreateSchemaProxy(&base.Schema{
				Type:     []string{"object"},
				Required: []string{"stringable_number", "stringable_bool"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"stringable_bool": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"string", "boolean"},
						Description: "hey there! I'm a stringable bool type, required.",
					}),
					"stringable_integer": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"integer", "string"},
						Description: "hey there! I'm a stringable integer type.",
					}),
					"stringable_number": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"string", "number"},
						Description: "hey there! I'm a stringable number type, required.",
					}),
				}),
			}),
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceStringAttribute{
					Name:                     "stringable_bool",
					ComputedOptionalRequired: schema.Required,
					Description:              new("hey there! I'm a stringable bool type, required."),
				},
				&attrmapper.ResourceStringAttribute{
					Name:                     "stringable_integer",
					ComputedOptionalRequired: schema.ComputedOptional,
					Description:              new("hey there! I'm a stringable integer type."),
				},
				&attrmapper.ResourceStringAttribute{
					Name:                     "stringable_number",
					ComputedOptionalRequired: schema.Required,
					Description:              new("hey there! I'm a stringable number type, required."),
				},
			},
		},
		"nullable type - anyOf": {
			schemaProxy: base.CreateSchemaProxy(&base.Schema{
				Type:     []string{"object"},
				Required: []string{"nullable_string_two"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"nullable_string_one": base.CreateSchemaProxy(&base.Schema{
						AnyOf: []*base.SchemaProxy{
							base.CreateSchemaProxy(&base.Schema{
								Type: []string{"null"},
							}),
							base.CreateSchemaProxy(&base.Schema{
								Type:        []string{"string"},
								Description: "hey there! I'm a string type.",
							}),
						},
					}),
					"nullable_string_two": base.CreateSchemaProxy(&base.Schema{
						AnyOf: []*base.SchemaProxy{
							base.CreateSchemaProxy(&base.Schema{
								Type:        []string{"string"},
								Description: "hey there! I'm a string type, required.",
							}),
							base.CreateSchemaProxy(&base.Schema{
								Type: []string{"null"},
							}),
						},
					}),
				}),
			}),
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceStringAttribute{
					Name:                     "nullable_string_one",
					ComputedOptionalRequired: schema.ComputedOptional,
					Description:              new("hey there! I'm a string type."),
				},
				&attrmapper.ResourceStringAttribute{
					Name:                     "nullable_string_two",
					ComputedOptionalRequired: schema.Required,
					Description:              new("hey there! I'm a string type, required."),
				},
			},
		},
		"stringable types - anyOf": {
			schemaProxy: base.CreateSchemaProxy(&base.Schema{
				Type:     []string{"object"},
				Required: []string{"stringable_number", "stringable_bool"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"stringable_bool": base.CreateSchemaProxy(&base.Schema{
						AnyOf: []*base.SchemaProxy{
							base.CreateSchemaProxy(&base.Schema{
								Type: []string{"boolean"},
							}),
							base.CreateSchemaProxy(&base.Schema{
								Type:        []string{"string"},
								Description: "hey there! I'm a stringable bool type, required.",
							}),
						},
					}),
					"stringable_integer": base.CreateSchemaProxy(&base.Schema{
						AnyOf: []*base.SchemaProxy{
							base.CreateSchemaProxy(&base.Schema{
								Type:        []string{"string"},
								Description: "hey there! I'm a stringable integer type.",
							}),
							base.CreateSchemaProxy(&base.Schema{
								Type: []string{"integer"},
							}),
						},
					}),
					"stringable_number": base.CreateSchemaProxy(&base.Schema{
						AnyOf: []*base.SchemaProxy{
							base.CreateSchemaProxy(&base.Schema{
								Type:        []string{"string"},
								Description: "hey there! I'm a stringable number type, required.",
							}),
							base.CreateSchemaProxy(&base.Schema{
								Type: []string{"number"},
							}),
						},
					}),
				}),
			}),
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceStringAttribute{
					Name:                     "stringable_bool",
					ComputedOptionalRequired: schema.Required,
					Description:              new("hey there! I'm a stringable bool type, required."),
				},
				&attrmapper.ResourceStringAttribute{
					Name:                     "stringable_integer",
					ComputedOptionalRequired: schema.ComputedOptional,
					Description:              new("hey there! I'm a stringable integer type."),
				},
				&attrmapper.ResourceStringAttribute{
					Name:                     "stringable_number",
					ComputedOptionalRequired: schema.Required,
					Description:              new("hey there! I'm a stringable number type, required."),
				},
			},
		},
		"nullable type - oneOf": {
			schemaProxy: base.CreateSchemaProxy(&base.Schema{
				Type:     []string{"object"},
				Required: []string{"nullable_string_two"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"nullable_string_one": base.CreateSchemaProxy(&base.Schema{
						OneOf: []*base.SchemaProxy{
							base.CreateSchemaProxy(&base.Schema{
								Type: []string{"null"},
							}),
							base.CreateSchemaProxy(&base.Schema{
								Type:        []string{"string"},
								Description: "hey there! I'm a string type.",
							}),
						},
					}),
					"nullable_string_two": base.CreateSchemaProxy(&base.Schema{
						OneOf: []*base.SchemaProxy{
							base.CreateSchemaProxy(&base.Schema{
								Type:        []string{"string"},
								Description: "hey there! I'm a string type, required.",
							}),
							base.CreateSchemaProxy(&base.Schema{
								Type: []string{"null"},
							}),
						},
					}),
				}),
			}),
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceStringAttribute{
					Name:                     "nullable_string_one",
					ComputedOptionalRequired: schema.ComputedOptional,
					Description:              new("hey there! I'm a string type."),
				},
				&attrmapper.ResourceStringAttribute{
					Name:                     "nullable_string_two",
					ComputedOptionalRequired: schema.Required,
					Description:              new("hey there! I'm a string type, required."),
				},
			},
		},
		"stringable types - oneOf": {
			schemaProxy: base.CreateSchemaProxy(&base.Schema{
				Type:     []string{"object"},
				Required: []string{"stringable_number", "stringable_bool"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"stringable_bool": base.CreateSchemaProxy(&base.Schema{
						OneOf: []*base.SchemaProxy{
							base.CreateSchemaProxy(&base.Schema{
								Type: []string{"boolean"},
							}),
							base.CreateSchemaProxy(&base.Schema{
								Type:        []string{"string"},
								Description: "hey there! I'm a stringable bool type, required.",
							}),
						},
					}),
					"stringable_integer": base.CreateSchemaProxy(&base.Schema{
						OneOf: []*base.SchemaProxy{
							base.CreateSchemaProxy(&base.Schema{
								Type:        []string{"string"},
								Description: "hey there! I'm a stringable integer type.",
							}),
							base.CreateSchemaProxy(&base.Schema{
								Type: []string{"integer"},
							}),
						},
					}),
					"stringable_number": base.CreateSchemaProxy(&base.Schema{
						OneOf: []*base.SchemaProxy{
							base.CreateSchemaProxy(&base.Schema{
								Type:        []string{"string"},
								Description: "hey there! I'm a stringable number type, required.",
							}),
							base.CreateSchemaProxy(&base.Schema{
								Type: []string{"number"},
							}),
						},
					}),
				}),
			}),
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceStringAttribute{
					Name:                     "stringable_bool",
					ComputedOptionalRequired: schema.Required,
					Description:              new("hey there! I'm a stringable bool type, required."),
				},
				&attrmapper.ResourceStringAttribute{
					Name:                     "stringable_integer",
					ComputedOptionalRequired: schema.ComputedOptional,
					Description:              new("hey there! I'm a stringable integer type."),
				},
				&attrmapper.ResourceStringAttribute{
					Name:                     "stringable_number",
					ComputedOptionalRequired: schema.Required,
					Description:              new("hey there! I'm a stringable number type, required."),
				},
			},
		},
		"list attributes with nullable element type - Type array": {
			schemaProxy: base.CreateSchemaProxy(&base.Schema{
				Type:     []string{"object"},
				Required: []string{"string_list_prop_required"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"string_list_prop": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"array"},
						Description: "hey there! I'm a list of nullable strings.",
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type: []string{"null", "string"},
							}),
						},
					}),
					"string_list_prop_required": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"array"},
						Description: "hey there! I'm a list of nullable strings, required.",
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Type: []string{"string", "null"},
							}),
						},
					}),
				}),
			}),
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceListAttribute{
					Name:                     "string_list_prop",
					ComputedOptionalRequired: schema.ComputedOptional,
					Description:              new("hey there! I'm a list of nullable strings."),
					ElementType: schema.ElementType{
						String: &schema.StringType{},
					},
				},
				&attrmapper.ResourceListAttribute{
					Name:                     "string_list_prop_required",
					ComputedOptionalRequired: schema.Required,
					Description:              new("hey there! I'm a list of nullable strings, required."),
					ElementType: schema.ElementType{
						String: &schema.StringType{},
					},
				},
			},
		},
		"list attributes with nullable element type - anyOf": {
			schemaProxy: base.CreateSchemaProxy(&base.Schema{
				Type:     []string{"object"},
				Required: []string{"string_list_prop_required"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"string_list_prop": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"array"},
						Description: "hey there! I'm a list of nullable strings.",
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								AnyOf: []*base.SchemaProxy{
									base.CreateSchemaProxy(&base.Schema{
										Type: []string{"null"},
									}),
									base.CreateSchemaProxy(&base.Schema{
										Type: []string{"string"},
									}),
								},
							}),
						},
					}),
					"string_list_prop_required": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"array"},
						Description: "hey there! I'm a list of nullable strings, required.",
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								AnyOf: []*base.SchemaProxy{
									base.CreateSchemaProxy(&base.Schema{
										Type: []string{"string"},
									}),
									base.CreateSchemaProxy(&base.Schema{
										Type: []string{"null"},
									}),
								},
							}),
						},
					}),
				}),
			}),
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceListAttribute{
					Name:                     "string_list_prop",
					ComputedOptionalRequired: schema.ComputedOptional,
					Description:              new("hey there! I'm a list of nullable strings."),
					ElementType: schema.ElementType{
						String: &schema.StringType{},
					},
				},
				&attrmapper.ResourceListAttribute{
					Name:                     "string_list_prop_required",
					ComputedOptionalRequired: schema.Required,
					Description:              new("hey there! I'm a list of nullable strings, required."),
					ElementType: schema.ElementType{
						String: &schema.StringType{},
					},
				},
			},
		},
		"list attributes with nullable element type - oneOf": {
			schemaProxy: base.CreateSchemaProxy(&base.Schema{
				Type:     []string{"object"},
				Required: []string{"string_list_prop_required"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"string_list_prop": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"array"},
						Description: "hey there! I'm a list of nullable strings.",
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								OneOf: []*base.SchemaProxy{
									base.CreateSchemaProxy(&base.Schema{
										Type: []string{"null"},
									}),
									base.CreateSchemaProxy(&base.Schema{
										Type: []string{"string"},
									}),
								},
							}),
						},
					}),
					"string_list_prop_required": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"array"},
						Description: "hey there! I'm a list of nullable strings, required.",
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								OneOf: []*base.SchemaProxy{
									base.CreateSchemaProxy(&base.Schema{
										Type: []string{"string"},
									}),
									base.CreateSchemaProxy(&base.Schema{
										Type: []string{"null"},
									}),
								},
							}),
						},
					}),
				}),
			}),
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceListAttribute{
					Name:                     "string_list_prop",
					ComputedOptionalRequired: schema.ComputedOptional,
					Description:              new("hey there! I'm a list of nullable strings."),
					ElementType: schema.ElementType{
						String: &schema.StringType{},
					},
				},
				&attrmapper.ResourceListAttribute{
					Name:                     "string_list_prop_required",
					ComputedOptionalRequired: schema.Required,
					Description:              new("hey there! I'm a list of nullable strings, required."),
					ElementType: schema.ElementType{
						String: &schema.StringType{},
					},
				},
			},
		},
	}

	for name, testCase := range testCases {

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			schema, err := oas.BuildSchema(testCase.schemaProxy, oas.SchemaOpts{}, oas.GlobalSchemaOpts{})
			if err != nil {
				t.Fatalf("unexpected error: %s", err)
			}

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

func TestBuildSchema_AllOfSchemaComposition(t *testing.T) {
	t.Parallel()

	// Hoisted so that both properties of the "shared subschema is not mutated" case compose over the exact same
	// *base.SchemaProxy, which is what libopenapi hands out for repeated references to one $ref target.
	sharedTarget := base.CreateSchemaProxy(&base.Schema{
		Type:        []string{"string"},
		Description: "hey there! I'm the shared $ref target.",
	})

	// Same idea for the structural overlays: if unionRequired or mergeProperties wrote through the resolved schema
	// -- appending into its `required` backing array, or Set-ing into its properties map -- the composer's additions
	// would leak into every other reference to this target.
	sharedObjectTarget := base.CreateSchemaProxy(&base.Schema{
		Type:     []string{"object"},
		Required: []string{"from_target"},
		Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
			"from_target": base.CreateSchemaProxy(&base.Schema{
				Type: []string{"string"},
			}),
		}),
	})

	testCases := map[string]struct {
		schemaProxy        *base.SchemaProxy
		expectedAttributes attrmapper.ResourceAttributes
	}{
		"allOf with one element - use subschema": {
			schemaProxy: base.CreateSchemaProxy(&base.Schema{
				AllOf: []*base.SchemaProxy{
					base.CreateSchemaProxy(&base.Schema{
						Type: []string{"object"},
						Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
							"nested_object": base.CreateSchemaProxy(&base.Schema{
								Type:        []string{"object"},
								Required:    []string{"string"},
								Description: "hey there! I'm an object type.",
								Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
									"bool": base.CreateSchemaProxy(&base.Schema{
										Type:        []string{"boolean"},
										Description: "hey there! I'm a bool type.",
									}),
									"string": base.CreateSchemaProxy(&base.Schema{
										Type:        []string{"string"},
										Description: "hey there! I'm a string type, required.",
									}),
								}),
							}),
						}),
					}),
				},
			}),
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceSingleNestedAttribute{
					Name: "nested_object",
					Attributes: attrmapper.ResourceAttributes{
						&attrmapper.ResourceBoolAttribute{
							Name:                     "bool",
							ComputedOptionalRequired: schema.ComputedOptional,
							Description:              new("hey there! I'm a bool type."),
						},
						&attrmapper.ResourceStringAttribute{
							Name:                     "string",
							ComputedOptionalRequired: schema.Required,
							Description:              new("hey there! I'm a string type, required."),
						},
					},
					ComputedOptionalRequired: schema.ComputedOptional,
					Description:              new("hey there! I'm an object type."),
				},
			},
		},
		"allOf with one element - use subschema and override description": {
			schemaProxy: base.CreateSchemaProxy(&base.Schema{
				Type:     []string{"object"},
				Required: []string{"string_allof_override"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"bool_allof_override": base.CreateSchemaProxy(&base.Schema{
						Description: "Override the bool's description",
						AllOf: []*base.SchemaProxy{
							base.CreateSchemaProxy(&base.Schema{
								Type:        []string{"boolean"},
								Description: "hey there! I'm a bool type.",
							}),
						},
					}),
					"string_allof_override": base.CreateSchemaProxy(&base.Schema{
						Description: "Override the string's description",
						AllOf: []*base.SchemaProxy{
							base.CreateSchemaProxy(&base.Schema{
								Type:        []string{"string"},
								Description: "hey there! I'm a string type.",
							}),
						},
					}),
				}),
			}),
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceBoolAttribute{
					Name:                     "bool_allof_override",
					ComputedOptionalRequired: schema.ComputedOptional,
					Description:              new("Override the bool's description"),
				},
				&attrmapper.ResourceStringAttribute{
					Name:                     "string_allof_override",
					ComputedOptionalRequired: schema.Required,
					Description:              new("Override the string's description"),
				},
			},
		},
		"allOf with one element - deprecated sibling": {
			schemaProxy: base.CreateSchemaProxy(&base.Schema{
				Type: []string{"object"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"deprecated_object": base.CreateSchemaProxy(&base.Schema{
						Deprecated:  new(true),
						Description: "Deprecated: use 'other_object' instead.",
						AllOf: []*base.SchemaProxy{
							base.CreateSchemaProxy(&base.Schema{
								Type: []string{"object"},
								Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
									"string": base.CreateSchemaProxy(&base.Schema{
										Type:        []string{"string"},
										Description: "hey there! I'm a string type.",
									}),
								}),
							}),
						},
					}),
					"deprecated_false_sibling": base.CreateSchemaProxy(&base.Schema{
						Deprecated: new(false),
						AllOf: []*base.SchemaProxy{
							base.CreateSchemaProxy(&base.Schema{
								Type: []string{"boolean"},
							}),
						},
					}),
				}),
			}),
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceBoolAttribute{
					Name:                     "deprecated_false_sibling",
					ComputedOptionalRequired: schema.ComputedOptional,
				},
				&attrmapper.ResourceSingleNestedAttribute{
					Name: "deprecated_object",
					Attributes: attrmapper.ResourceAttributes{
						&attrmapper.ResourceStringAttribute{
							Name:                     "string",
							ComputedOptionalRequired: schema.ComputedOptional,
							Description:              new("hey there! I'm a string type."),
						},
					},
					ComputedOptionalRequired: schema.ComputedOptional,
					Description:              new("Deprecated: use 'other_object' instead."),
					DeprecationMessage:       new("This attribute is deprecated."),
				},
			},
		},
		"allOf with one element - default and enum siblings": {
			schemaProxy: base.CreateSchemaProxy(&base.Schema{
				Type:     []string{"object"},
				Required: []string{"string_with_default"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"string_with_default": base.CreateSchemaProxy(&base.Schema{
						Default: &yaml.Node{Kind: yaml.ScalarNode, Value: "one"},
						Enum: []*yaml.Node{
							{Kind: yaml.ScalarNode, Value: "one"},
							{Kind: yaml.ScalarNode, Value: "two"},
						},
						AllOf: []*base.SchemaProxy{
							base.CreateSchemaProxy(&base.Schema{
								Type: []string{"string"},
							}),
						},
					}),
				}),
			}),
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceStringAttribute{
					Name: "string_with_default",
					// Intentionally not required due to default
					ComputedOptionalRequired: schema.ComputedOptional,
					Default: &schema.StringDefault{
						Static: new("one"),
					},
					Validators: []schema.StringValidator{
						{
							Custom: &schema.CustomValidator{
								Imports: []code.Import{
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator",
									},
								},
								SchemaDefinition: "stringvalidator.OneOf(\n\"one\",\n\"two\",\n)",
							},
						},
					},
				},
			},
		},
		"allOf with one element - validation keyword siblings": {
			schemaProxy: base.CreateSchemaProxy(&base.Schema{
				Type: []string{"object"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"constrained_string": base.CreateSchemaProxy(&base.Schema{
						MinLength: new(int64(2)),
						MaxLength: new(int64(10)),
						Pattern:   "^[a-z]+$",
						AllOf: []*base.SchemaProxy{
							base.CreateSchemaProxy(&base.Schema{
								Type: []string{"string"},
							}),
						},
					}),
					"constrained_integer": base.CreateSchemaProxy(&base.Schema{
						Minimum: new(float64(1)),
						Maximum: new(float64(100)),
						AllOf: []*base.SchemaProxy{
							base.CreateSchemaProxy(&base.Schema{
								Type: []string{"integer"},
							}),
						},
					}),
					"constrained_list": base.CreateSchemaProxy(&base.Schema{
						MinItems: new(int64(1)),
						MaxItems: new(int64(3)),
						AllOf: []*base.SchemaProxy{
							base.CreateSchemaProxy(&base.Schema{
								Type: []string{"array"},
								Items: &base.DynamicValue[*base.SchemaProxy, bool]{
									A: base.CreateSchemaProxy(&base.Schema{
										Type: []string{"string"},
									}),
								},
							}),
						},
					}),
				}),
			}),
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceInt64Attribute{
					Name:                     "constrained_integer",
					ComputedOptionalRequired: schema.ComputedOptional,
					Validators: []schema.Int64Validator{
						{
							Custom: &schema.CustomValidator{
								Imports: []code.Import{
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/int64validator",
									},
								},
								SchemaDefinition: "int64validator.Between(1, 100)",
							},
						},
					},
				},
				&attrmapper.ResourceListAttribute{
					Name:                     "constrained_list",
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
								SchemaDefinition: "listvalidator.SizeBetween(1, 3)",
							},
						},
					},
				},
				&attrmapper.ResourceStringAttribute{
					Name:                     "constrained_string",
					ComputedOptionalRequired: schema.ComputedOptional,
					Validators: []schema.StringValidator{
						{
							Custom: &schema.CustomValidator{
								Imports: []code.Import{
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator",
									},
								},
								SchemaDefinition: "stringvalidator.UTF8LengthBetween(2, 10)",
							},
						},
						{
							Custom: &schema.CustomValidator{
								Imports: []code.Import{
									{
										Path: "regexp",
									},
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator",
									},
								},
								SchemaDefinition: "stringvalidator.RegexMatches(regexp.MustCompile(\"^[a-z]+$\"), \"\")",
							},
						},
					},
				},
			},
		},
		"allOf with one element - required is unioned, not replaced": {
			schemaProxy: base.CreateSchemaProxy(&base.Schema{
				Type: []string{"object"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"nested_object": base.CreateSchemaProxy(&base.Schema{
						Required: []string{"required_by_composer"},
						AllOf: []*base.SchemaProxy{
							base.CreateSchemaProxy(&base.Schema{
								Type:     []string{"object"},
								Required: []string{"required_by_subschema"},
								Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
									"required_by_composer": base.CreateSchemaProxy(&base.Schema{
										Type: []string{"string"},
									}),
									"required_by_subschema": base.CreateSchemaProxy(&base.Schema{
										Type: []string{"string"},
									}),
									"optional": base.CreateSchemaProxy(&base.Schema{
										Type: []string{"string"},
									}),
								}),
							}),
						},
					}),
				}),
			}),
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceSingleNestedAttribute{
					Name: "nested_object",
					Attributes: attrmapper.ResourceAttributes{
						&attrmapper.ResourceStringAttribute{
							Name:                     "optional",
							ComputedOptionalRequired: schema.ComputedOptional,
						},
						&attrmapper.ResourceStringAttribute{
							Name:                     "required_by_composer",
							ComputedOptionalRequired: schema.Required,
						},
						&attrmapper.ResourceStringAttribute{
							Name:                     "required_by_subschema",
							ComputedOptionalRequired: schema.Required,
						},
					},
					ComputedOptionalRequired: schema.ComputedOptional,
				},
			},
		},
		"allOf with one element - properties are merged": {
			schemaProxy: base.CreateSchemaProxy(&base.Schema{
				Type: []string{"object"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"nested_object": base.CreateSchemaProxy(&base.Schema{
						Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
							"from_composer": base.CreateSchemaProxy(&base.Schema{
								Type: []string{"boolean"},
							}),
							// Collides with the subschema's property; the composer wins.
							"collision": base.CreateSchemaProxy(&base.Schema{
								Type:        []string{"string"},
								Description: "hey there! I'm the composer's collision.",
							}),
						}),
						AllOf: []*base.SchemaProxy{
							base.CreateSchemaProxy(&base.Schema{
								Type: []string{"object"},
								Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
									"from_subschema": base.CreateSchemaProxy(&base.Schema{
										Type: []string{"string"},
									}),
									"collision": base.CreateSchemaProxy(&base.Schema{
										Type:        []string{"string"},
										Description: "hey there! I'm the subschema's collision.",
									}),
								}),
							}),
						},
					}),
				}),
			}),
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceSingleNestedAttribute{
					Name: "nested_object",
					Attributes: attrmapper.ResourceAttributes{
						&attrmapper.ResourceStringAttribute{
							Name:                     "collision",
							ComputedOptionalRequired: schema.ComputedOptional,
							Description:              new("hey there! I'm the composer's collision."),
						},
						&attrmapper.ResourceBoolAttribute{
							Name:                     "from_composer",
							ComputedOptionalRequired: schema.ComputedOptional,
						},
						&attrmapper.ResourceStringAttribute{
							Name:                     "from_subschema",
							ComputedOptionalRequired: schema.ComputedOptional,
						},
					},
					ComputedOptionalRequired: schema.ComputedOptional,
				},
			},
		},
		// The refinement shape: the composing schema tightens something nested without restating the type the
		// $ref already supplies. Replacing rather than composing would leave these nested schemas typeless and
		// the whole attribute would be dropped from the output.
		"allOf with one element - colliding property is composed, not replaced": {
			schemaProxy: base.CreateSchemaProxy(&base.Schema{
				Type: []string{"object"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"refined_object": base.CreateSchemaProxy(&base.Schema{
						Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
							"name": base.CreateSchemaProxy(&base.Schema{
								Deprecated: new(true),
							}),
						}),
						AllOf: []*base.SchemaProxy{
							base.CreateSchemaProxy(&base.Schema{
								Type: []string{"object"},
								Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
									"name": base.CreateSchemaProxy(&base.Schema{
										Type:        []string{"string"},
										Description: "hey there! I'm the target's property.",
										MinLength:   new(int64(3)),
									}),
								}),
							}),
						},
					}),
				}),
			}),
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceSingleNestedAttribute{
					Name: "refined_object",
					Attributes: attrmapper.ResourceAttributes{
						&attrmapper.ResourceStringAttribute{
							Name:                     "name",
							ComputedOptionalRequired: schema.ComputedOptional,
							// Type, description and the length bound all survive from the target.
							Description:        new("hey there! I'm the target's property."),
							DeprecationMessage: new("This attribute is deprecated."),
							Validators: []schema.StringValidator{
								{
									Custom: &schema.CustomValidator{
										Imports: []code.Import{
											{
												Path: "github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator",
											},
										},
										SchemaDefinition: "stringvalidator.UTF8LengthAtLeast(3)",
									},
								},
							},
						},
					},
					ComputedOptionalRequired: schema.ComputedOptional,
				},
			},
		},
		"allOf with one element - items are composed, not replaced": {
			schemaProxy: base.CreateSchemaProxy(&base.Schema{
				Type: []string{"object"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"refined_list": base.CreateSchemaProxy(&base.Schema{
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
									"from_composer": base.CreateSchemaProxy(&base.Schema{
										Type: []string{"boolean"},
									}),
								}),
							}),
						},
						AllOf: []*base.SchemaProxy{
							base.CreateSchemaProxy(&base.Schema{
								Type: []string{"array"},
								Items: &base.DynamicValue[*base.SchemaProxy, bool]{
									A: base.CreateSchemaProxy(&base.Schema{
										Type: []string{"object"},
										Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
											"from_target": base.CreateSchemaProxy(&base.Schema{
												Type: []string{"string"},
											}),
										}),
									}),
								},
							}),
						},
					}),
				}),
			}),
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceListNestedAttribute{
					Name: "refined_list",
					NestedObject: attrmapper.ResourceNestedAttributeObject{
						Attributes: attrmapper.ResourceAttributes{
							&attrmapper.ResourceBoolAttribute{
								Name:                     "from_composer",
								ComputedOptionalRequired: schema.ComputedOptional,
							},
							&attrmapper.ResourceStringAttribute{
								Name:                     "from_target",
								ComputedOptionalRequired: schema.ComputedOptional,
							},
						},
					},
					ComputedOptionalRequired: schema.ComputedOptional,
				},
			},
		},
		"allOf with one element - subschema type wins, composer type only fills a gap": {
			schemaProxy: base.CreateSchemaProxy(&base.Schema{
				Type: []string{"object"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					// The composer's "object" must not turn this into a nested attribute.
					"subschema_type_wins": base.CreateSchemaProxy(&base.Schema{
						Type: []string{"object"},
						AllOf: []*base.SchemaProxy{
							base.CreateSchemaProxy(&base.Schema{
								Type: []string{"string"},
							}),
						},
					}),
					// The subschema has no type at all, so the composer's fills the gap.
					"composer_type_fills_gap": base.CreateSchemaProxy(&base.Schema{
						Type: []string{"string"},
						AllOf: []*base.SchemaProxy{
							base.CreateSchemaProxy(&base.Schema{
								Description: "hey there! I have no type.",
							}),
						},
					}),
				}),
			}),
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceStringAttribute{
					Name:                     "composer_type_fills_gap",
					ComputedOptionalRequired: schema.ComputedOptional,
					Description:              new("hey there! I have no type."),
				},
				&attrmapper.ResourceStringAttribute{
					Name:                     "subschema_type_wins",
					ComputedOptionalRequired: schema.ComputedOptional,
				},
			},
		},
		"allOf with one element - shared subschema is not mutated": {
			schemaProxy: base.CreateSchemaProxy(&base.Schema{
				Type: []string{"object"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"with_siblings": base.CreateSchemaProxy(&base.Schema{
						Deprecated:  new(true),
						Description: "hey there! I override the shared description.",
						AllOf:       []*base.SchemaProxy{sharedTarget},
					}),
					"without_siblings": base.CreateSchemaProxy(&base.Schema{
						AllOf: []*base.SchemaProxy{sharedTarget},
					}),
				}),
			}),
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceStringAttribute{
					Name:                     "with_siblings",
					ComputedOptionalRequired: schema.ComputedOptional,
					Description:              new("hey there! I override the shared description."),
					DeprecationMessage:       new("This attribute is deprecated."),
				},
				&attrmapper.ResourceStringAttribute{
					Name:                     "without_siblings",
					ComputedOptionalRequired: schema.ComputedOptional,
					Description:              new("hey there! I'm the shared $ref target."),
				},
			},
		},
		"allOf with one element - shared subschema's required and properties are not mutated": {
			schemaProxy: base.CreateSchemaProxy(&base.Schema{
				Type: []string{"object"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"with_siblings": base.CreateSchemaProxy(&base.Schema{
						Required: []string{"from_composer"},
						Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
							"from_composer": base.CreateSchemaProxy(&base.Schema{
								Type: []string{"string"},
							}),
						}),
						AllOf: []*base.SchemaProxy{sharedObjectTarget},
					}),
					"without_siblings": base.CreateSchemaProxy(&base.Schema{
						AllOf: []*base.SchemaProxy{sharedObjectTarget},
					}),
				}),
			}),
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceSingleNestedAttribute{
					Name: "with_siblings",
					Attributes: attrmapper.ResourceAttributes{
						&attrmapper.ResourceStringAttribute{
							Name:                     "from_composer",
							ComputedOptionalRequired: schema.Required,
						},
						&attrmapper.ResourceStringAttribute{
							Name:                     "from_target",
							ComputedOptionalRequired: schema.Required,
						},
					},
					ComputedOptionalRequired: schema.ComputedOptional,
				},
				&attrmapper.ResourceSingleNestedAttribute{
					Name: "without_siblings",
					Attributes: attrmapper.ResourceAttributes{
						&attrmapper.ResourceStringAttribute{
							Name:                     "from_target",
							ComputedOptionalRequired: schema.Required,
						},
					},
					ComputedOptionalRequired: schema.ComputedOptional,
				},
			},
		},
		"allOf with one element - nested chain composes overlays": {
			schemaProxy: base.CreateSchemaProxy(&base.Schema{
				Type: []string{"object"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"nested_object": base.CreateSchemaProxy(&base.Schema{
						// Outermost composer supplies the description.
						Description: "hey there! I'm the outermost description.",
						AllOf: []*base.SchemaProxy{
							base.CreateSchemaProxy(&base.Schema{
								// Middle composer supplies the deprecation and one required name.
								Deprecated: new(true),
								Required:   []string{"from_middle"},
								AllOf: []*base.SchemaProxy{
									base.CreateSchemaProxy(&base.Schema{
										// Innermost supplies the type and properties.
										Type:        []string{"object"},
										Description: "hey there! I'm the innermost description.",
										Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
											"from_middle": base.CreateSchemaProxy(&base.Schema{
												Type: []string{"string"},
											}),
										}),
									}),
								},
							}),
						},
					}),
				}),
			}),
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceSingleNestedAttribute{
					Name: "nested_object",
					Attributes: attrmapper.ResourceAttributes{
						&attrmapper.ResourceStringAttribute{
							Name:                     "from_middle",
							ComputedOptionalRequired: schema.Required,
						},
					},
					ComputedOptionalRequired: schema.ComputedOptional,
					Description:              new("hey there! I'm the outermost description."),
					DeprecationMessage:       new("This attribute is deprecated."),
				},
			},
		},
	}

	for name, testCase := range testCases {

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			schema, err := oas.BuildSchema(testCase.schemaProxy, oas.SchemaOpts{}, oas.GlobalSchemaOpts{})
			if err != nil {
				t.Fatalf("unexpected error: %s", err)
			}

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

func TestBuildSchema_AllOfNumericBounds(t *testing.T) {
	t.Parallel()

	float64Import := []code.Import{{Path: "github.com/hashicorp/terraform-plugin-framework-validators/float64validator"}}
	int64Import := []code.Import{{Path: "github.com/hashicorp/terraform-plugin-framework-validators/int64validator"}}

	float64Validators := func(defs ...string) []schema.Float64Validator {
		res := make([]schema.Float64Validator, 0, len(defs))
		for _, def := range defs {
			res = append(res, schema.Float64Validator{
				Custom: &schema.CustomValidator{
					Imports:          float64Import,
					SchemaDefinition: def,
				},
			})
		}
		return res
	}

	int64Validators := func(defs ...string) []schema.Int64Validator {
		res := make([]schema.Int64Validator, 0, len(defs))
		for _, def := range defs {
			res = append(res, schema.Int64Validator{
				Custom: &schema.CustomValidator{
					Imports:          int64Import,
					SchemaDefinition: def,
				},
			})
		}
		return res
	}

	wrapBounds := func(typ, format string, target, sibling *base.Schema) *base.SchemaProxy {
		tCopy := *target
		tCopy.Type = []string{typ}
		tCopy.Format = format

		sCopy := *sibling
		sCopy.AllOf = []*base.SchemaProxy{base.CreateSchemaProxy(&tCopy)}

		return base.CreateSchemaProxy(&base.Schema{
			Type: []string{"object"},
			Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
				"value": base.CreateSchemaProxy(&sCopy),
			}),
		})
	}

	testCases := map[string]struct {
		target      *base.Schema
		sibling     *base.Schema
		float64Defs []string
		int64Defs   []string
	}{
		"OAS 3.0 target exclusive lower + sibling stricter inclusive lower": {
			target: &base.Schema{
				Minimum:          new(float64(1)),
				ExclusiveMinimum: &base.DynamicValue[bool, float64]{N: 0, A: true},
			},
			sibling: &base.Schema{
				Minimum: new(float64(2)),
			},
			float64Defs: []string{"float64validator.AtLeast(2)"},
			int64Defs:   []string{"int64validator.AtLeast(2)"},
		},
		"OAS 3.0 target exclusive upper + sibling stricter inclusive upper": {
			target: &base.Schema{
				Maximum:          new(float64(10)),
				ExclusiveMaximum: &base.DynamicValue[bool, float64]{N: 0, A: true},
			},
			sibling: &base.Schema{
				Maximum: new(float64(9)),
			},
			float64Defs: []string{"float64validator.AtMost(9)"},
			int64Defs:   []string{"int64validator.AtMost(9)"},
		},
		"OAS 3.0 target stricter inclusive lower + sibling looser exclusive lower": {
			target: &base.Schema{
				Minimum: new(float64(2)),
			},
			sibling: &base.Schema{
				Minimum:          new(float64(1)),
				ExclusiveMinimum: &base.DynamicValue[bool, float64]{N: 0, A: true},
			},
			float64Defs: []string{"float64validator.AtLeast(2)"},
			int64Defs:   []string{"int64validator.AtLeast(2)"},
		},
		"OAS 3.0 target stricter inclusive upper + sibling looser exclusive upper": {
			target: &base.Schema{
				Maximum: new(float64(5)),
			},
			sibling: &base.Schema{
				Maximum:          new(float64(10)),
				ExclusiveMaximum: &base.DynamicValue[bool, float64]{N: 0, A: true},
			},
			float64Defs: []string{"float64validator.AtMost(5)"},
			int64Defs:   []string{"int64validator.AtMost(5)"},
		},
		"OAS 3.0 equal lower with target exclusive and sibling implicit inclusive": {
			target: &base.Schema{
				Minimum:          new(float64(1)),
				ExclusiveMinimum: &base.DynamicValue[bool, float64]{N: 0, A: true},
			},
			sibling: &base.Schema{
				Minimum: new(float64(1)),
			},
			float64Defs: []string{"float64validator.AtLeast(1)", "float64validator.NoneOf(\n1,\n)"},
			int64Defs:   []string{"int64validator.AtLeast(2)"},
		},
		"OAS 3.0 equal lower with target exclusive and sibling explicit false": {
			target: &base.Schema{
				Minimum:          new(float64(1)),
				ExclusiveMinimum: &base.DynamicValue[bool, float64]{N: 0, A: true},
			},
			sibling: &base.Schema{
				Minimum:          new(float64(1)),
				ExclusiveMinimum: &base.DynamicValue[bool, float64]{N: 0, A: false},
			},
			float64Defs: []string{"float64validator.AtLeast(1)", "float64validator.NoneOf(\n1,\n)"},
			int64Defs:   []string{"int64validator.AtLeast(2)"},
		},
		"OAS 3.0 equal lower with target inclusive and sibling exclusive": {
			target: &base.Schema{
				Minimum: new(float64(1)),
			},
			sibling: &base.Schema{
				Minimum:          new(float64(1)),
				ExclusiveMinimum: &base.DynamicValue[bool, float64]{N: 0, A: true},
			},
			float64Defs: []string{"float64validator.AtLeast(1)", "float64validator.NoneOf(\n1,\n)"},
			int64Defs:   []string{"int64validator.AtLeast(2)"},
		},
		"OAS 3.0 unpaired boolean exclusive on sibling does not alter target minimum": {
			target: &base.Schema{
				Minimum: new(float64(1)),
			},
			sibling: &base.Schema{
				ExclusiveMinimum: &base.DynamicValue[bool, float64]{N: 0, A: true},
			},
			float64Defs: []string{"float64validator.AtLeast(1)"},
			int64Defs:   []string{"int64validator.AtLeast(1)"},
		},
		"OAS 3.1 target exclusive lower + sibling stricter inclusive lower": {
			target: &base.Schema{
				ExclusiveMinimum: &base.DynamicValue[bool, float64]{N: 1, B: 1},
			},
			sibling: &base.Schema{
				Minimum: new(float64(2)),
			},
			float64Defs: []string{"float64validator.AtLeast(2)"},
			int64Defs:   []string{"int64validator.AtLeast(2)"},
		},
		"OAS 3.1 target inclusive lower + sibling stricter exclusive lower": {
			target: &base.Schema{
				Minimum: new(float64(1)),
			},
			sibling: &base.Schema{
				ExclusiveMinimum: &base.DynamicValue[bool, float64]{N: 1, B: 2},
			},
			float64Defs: []string{"float64validator.AtLeast(2)", "float64validator.NoneOf(\n2,\n)"},
			int64Defs:   []string{"int64validator.AtLeast(3)"},
		},
		"OAS 3.1 target stricter exclusive lower + sibling looser inclusive lower": {
			target: &base.Schema{
				ExclusiveMinimum: &base.DynamicValue[bool, float64]{N: 1, B: 5},
			},
			sibling: &base.Schema{
				Minimum: new(float64(2)),
			},
			float64Defs: []string{"float64validator.AtLeast(5)", "float64validator.NoneOf(\n5,\n)"},
			int64Defs:   []string{"int64validator.AtLeast(6)"},
		},
		"OAS 3.1 equal lower with target inclusive and sibling exclusive": {
			target: &base.Schema{
				Minimum: new(float64(2)),
			},
			sibling: &base.Schema{
				ExclusiveMinimum: &base.DynamicValue[bool, float64]{N: 1, B: 2},
			},
			float64Defs: []string{"float64validator.AtLeast(2)", "float64validator.NoneOf(\n2,\n)"},
			int64Defs:   []string{"int64validator.AtLeast(3)"},
		},
		"OAS 3.1 target stricter exclusive upper + sibling looser exclusive upper": {
			target: &base.Schema{
				ExclusiveMaximum: &base.DynamicValue[bool, float64]{N: 1, B: 5},
			},
			sibling: &base.Schema{
				ExclusiveMaximum: &base.DynamicValue[bool, float64]{N: 1, B: 10},
			},
			float64Defs: []string{"float64validator.AtMost(5)", "float64validator.NoneOf(\n5,\n)"},
			int64Defs:   []string{"int64validator.AtMost(4)"},
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			t.Run("number double", func(t *testing.T) {
				t.Parallel()

				builtSchema, err := oas.BuildSchema(wrapBounds("number", "double", testCase.target, testCase.sibling), oas.SchemaOpts{}, oas.GlobalSchemaOpts{})
				if err != nil {
					t.Fatalf("unexpected error: %s", err)
				}

				attributes, err := builtSchema.BuildResourceAttributes()
				if err != nil {
					t.Fatalf("unexpected error: %s", err)
				}

				expected := attrmapper.ResourceAttributes{
					&attrmapper.ResourceFloat64Attribute{
						Name:                     "value",
						ComputedOptionalRequired: schema.ComputedOptional,
						Validators:               float64Validators(testCase.float64Defs...),
					},
				}

				if diff := cmp.Diff(attributes, expected); diff != "" {
					t.Errorf("unexpected difference: %s", diff)
				}
			})

			t.Run("integer", func(t *testing.T) {
				t.Parallel()

				builtSchema, err := oas.BuildSchema(wrapBounds("integer", "", testCase.target, testCase.sibling), oas.SchemaOpts{}, oas.GlobalSchemaOpts{})
				if err != nil {
					t.Fatalf("unexpected error: %s", err)
				}

				attributes, err := builtSchema.BuildResourceAttributes()
				if err != nil {
					t.Fatalf("unexpected error: %s", err)
				}

				expected := attrmapper.ResourceAttributes{
					&attrmapper.ResourceInt64Attribute{
						Name:                     "value",
						ComputedOptionalRequired: schema.ComputedOptional,
						Validators:               int64Validators(testCase.int64Defs...),
					},
				}

				if diff := cmp.Diff(attributes, expected); diff != "" {
					t.Errorf("unexpected difference: %s", diff)
				}
			})
		})
	}

	t.Run("shared target and sibling schemas are not mutated", func(t *testing.T) {
		t.Parallel()

		targetSchema := &base.Schema{
			Type:             []string{"number"},
			Format:           "double",
			Minimum:          new(float64(1)),
			ExclusiveMinimum: &base.DynamicValue[bool, float64]{N: 0, A: true},
			Maximum:          new(float64(10)),
			ExclusiveMaximum: &base.DynamicValue[bool, float64]{N: 0, A: true},
		}
		siblingSchema := &base.Schema{
			Minimum: new(float64(2)),
			Maximum: new(float64(9)),
			AllOf:   []*base.SchemaProxy{base.CreateSchemaProxy(targetSchema)},
		}

		rootProxy := base.CreateSchemaProxy(&base.Schema{
			Type: []string{"object"},
			Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
				"constrained": base.CreateSchemaProxy(siblingSchema),
			}),
		})

		builtSchema, err := oas.BuildSchema(rootProxy, oas.SchemaOpts{}, oas.GlobalSchemaOpts{})
		if err != nil {
			t.Fatalf("unexpected error: %s", err)
		}

		if _, err := builtSchema.BuildResourceAttributes(); err != nil {
			t.Fatalf("unexpected error: %s", err)
		}

		if diff := cmp.Diff(targetSchema.Minimum, new(float64(1))); diff != "" {
			t.Errorf("targetSchema.Minimum mutated: %s", diff)
		}
		if targetSchema.ExclusiveMinimum == nil || !targetSchema.ExclusiveMinimum.IsA() || !targetSchema.ExclusiveMinimum.A {
			t.Errorf("targetSchema.ExclusiveMinimum mutated: %+v", targetSchema.ExclusiveMinimum)
		}
		if diff := cmp.Diff(targetSchema.Maximum, new(float64(10))); diff != "" {
			t.Errorf("targetSchema.Maximum mutated: %s", diff)
		}
		if targetSchema.ExclusiveMaximum == nil || !targetSchema.ExclusiveMaximum.IsA() || !targetSchema.ExclusiveMaximum.A {
			t.Errorf("targetSchema.ExclusiveMaximum mutated: %+v", targetSchema.ExclusiveMaximum)
		}
		if diff := cmp.Diff(siblingSchema.Minimum, new(float64(2))); diff != "" {
			t.Errorf("siblingSchema.Minimum mutated: %s", diff)
		}
		if siblingSchema.ExclusiveMinimum != nil {
			t.Errorf("siblingSchema.ExclusiveMinimum mutated: %+v", siblingSchema.ExclusiveMinimum)
		}
		if diff := cmp.Diff(siblingSchema.Maximum, new(float64(9))); diff != "" {
			t.Errorf("siblingSchema.Maximum mutated: %s", diff)
		}
		if siblingSchema.ExclusiveMaximum != nil {
			t.Errorf("siblingSchema.ExclusiveMaximum mutated: %+v", siblingSchema.ExclusiveMaximum)
		}
	})
}

// TestBuildSchema_MultiTypeSiblingKeywords covers keywords set alongside a two-element oneOf/anyOf. The branch that
// gets selected is the one described by the composition, so annotations and constraints on the composing schema have
// to survive the selection -- but `type` and `format` there describe the union rather than the selected branch, and
// must not.
func TestBuildSchema_MultiTypeSiblingKeywords(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		schemaProxy        *base.SchemaProxy
		expectedAttributes attrmapper.ResourceAttributes
	}{
		"oneOf with two elements - description and deprecated siblings": {
			schemaProxy: base.CreateSchemaProxy(&base.Schema{
				Type: []string{"object"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"nullable_string": base.CreateSchemaProxy(&base.Schema{
						Description: "hey there! I'm the composing schema's description.",
						Deprecated:  new(true),
						OneOf: []*base.SchemaProxy{
							base.CreateSchemaProxy(&base.Schema{
								Type: []string{"null"},
							}),
							base.CreateSchemaProxy(&base.Schema{
								Type:        []string{"string"},
								Description: "hey there! I'm the subschema's description.",
							}),
						},
					}),
				}),
			}),
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceStringAttribute{
					Name:                     "nullable_string",
					ComputedOptionalRequired: schema.ComputedOptional,
					Description:              new("hey there! I'm the composing schema's description."),
					DeprecationMessage:       new("This attribute is deprecated."),
				},
			},
		},
		"anyOf with two elements - description and deprecated siblings": {
			schemaProxy: base.CreateSchemaProxy(&base.Schema{
				Type: []string{"object"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"nullable_bool": base.CreateSchemaProxy(&base.Schema{
						Description: "hey there! I'm the composing schema's description.",
						Deprecated:  new(true),
						AnyOf: []*base.SchemaProxy{
							base.CreateSchemaProxy(&base.Schema{
								Type: []string{"boolean"},
							}),
							base.CreateSchemaProxy(&base.Schema{
								Type: []string{"null"},
							}),
						},
					}),
				}),
			}),
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceBoolAttribute{
					Name:                     "nullable_bool",
					ComputedOptionalRequired: schema.ComputedOptional,
					Description:              new("hey there! I'm the composing schema's description."),
					DeprecationMessage:       new("This attribute is deprecated."),
				},
			},
		},
		"oneOf with two elements - stringable pair carries siblings": {
			schemaProxy: base.CreateSchemaProxy(&base.Schema{
				Type: []string{"object"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"stringable_number": base.CreateSchemaProxy(&base.Schema{
						Description: "hey there! I'm the composing schema's description.",
						Deprecated:  new(true),
						MinLength:   new(int64(1)),
						Pattern:     "^[a-z]+$",
						Enum: []*yaml.Node{
							{Kind: yaml.ScalarNode, Value: "auto"},
							{Kind: yaml.ScalarNode, Value: "42"},
						},
						OneOf: []*base.SchemaProxy{
							base.CreateSchemaProxy(&base.Schema{
								Type: []string{"string"},
							}),
							base.CreateSchemaProxy(&base.Schema{
								Type: []string{"number"},
							}),
						},
					}),
				}),
			}),
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceStringAttribute{
					Name:                     "stringable_number",
					ComputedOptionalRequired: schema.ComputedOptional,
					Description:              new("hey there! I'm the composing schema's description."),
					DeprecationMessage:       new("This attribute is deprecated."),
					Validators: []schema.StringValidator{
						{
							Custom: &schema.CustomValidator{
								Imports: []code.Import{
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator",
									},
								},
								SchemaDefinition: "stringvalidator.OneOf(\n\"auto\",\n\"42\",\n)",
							},
						},
					},
				},
			},
		},
		"type array stringable pair - skips string-only pattern and length while keeping enum": {
			schemaProxy: base.CreateSchemaProxy(&base.Schema{
				Type: []string{"object"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"mixed_type_enum": base.CreateSchemaProxy(&base.Schema{
						Type:      []string{"string", "integer"},
						MinLength: new(int64(3)),
						MaxLength: new(int64(10)),
						Pattern:   "^[a-z]+$",
						Enum: []*yaml.Node{
							{Kind: yaml.ScalarNode, Value: "auto"},
							{Kind: yaml.ScalarNode, Value: "42"},
						},
					}),
					"mixed_type_pattern_only": base.CreateSchemaProxy(&base.Schema{
						Type:      []string{"string", "integer"},
						MinLength: new(int64(3)),
						Pattern:   "^[a-z]+$",
					}),
					"nullable_string_keeps_pattern": base.CreateSchemaProxy(&base.Schema{
						Type:      []string{"string", "null"},
						MinLength: new(int64(3)),
						Pattern:   "^[a-z]+$",
					}),
				}),
			}),
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceStringAttribute{
					Name:                     "mixed_type_enum",
					ComputedOptionalRequired: schema.ComputedOptional,
					Validators: []schema.StringValidator{
						{
							Custom: &schema.CustomValidator{
								Imports: []code.Import{
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator",
									},
								},
								SchemaDefinition: "stringvalidator.OneOf(\n\"auto\",\n\"42\",\n)",
							},
						},
					},
				},
				&attrmapper.ResourceStringAttribute{
					Name:                     "mixed_type_pattern_only",
					ComputedOptionalRequired: schema.ComputedOptional,
				},
				&attrmapper.ResourceStringAttribute{
					Name:                     "nullable_string_keeps_pattern",
					ComputedOptionalRequired: schema.ComputedOptional,
					Validators: []schema.StringValidator{
						{
							Custom: &schema.CustomValidator{
								Imports: []code.Import{
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator",
									},
								},
								SchemaDefinition: "stringvalidator.UTF8LengthAtLeast(3)",
							},
						},
						{
							Custom: &schema.CustomValidator{
								Imports: []code.Import{
									{
										Path: "regexp",
									},
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator",
									},
								},
								SchemaDefinition: "stringvalidator.RegexMatches(regexp.MustCompile(\"^[a-z]+$\"), \"\")",
							},
						},
					},
				},
			},
		},
		"oneOf with two elements - composing type and format are ignored": {
			schemaProxy: base.CreateSchemaProxy(&base.Schema{
				Type: []string{"object"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					// Modelled on kubernetes' intstr.IntOrString. Overlaying either the union type or the
					// "int-or-string" format would undo the branch selection getMultiTypeSchema just made.
					"int_or_string": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"object"},
						Format:      "int-or-string",
						Description: "hey there! I'm an int or a string.",
						OneOf: []*base.SchemaProxy{
							base.CreateSchemaProxy(&base.Schema{
								Type: []string{"integer"},
							}),
							base.CreateSchemaProxy(&base.Schema{
								Type: []string{"string"},
							}),
						},
					}),
				}),
			}),
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceStringAttribute{
					Name:                     "int_or_string",
					ComputedOptionalRequired: schema.ComputedOptional,
					Description:              new("hey there! I'm an int or a string."),
				},
			},
		},
		"anyOf with stringable pair - omits branch-specific string validators": {
			schemaProxy: base.CreateSchemaProxy(&base.Schema{
				Type: []string{"object"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"mode": base.CreateSchemaProxy(&base.Schema{
						AnyOf: []*base.SchemaProxy{
							base.CreateSchemaProxy(&base.Schema{
								Type:      []string{"string"},
								MinLength: new(int64(4)),
								Pattern:   "^[a-z]+$",
								Enum: []*yaml.Node{
									{Kind: yaml.ScalarNode, Value: "auto"},
								},
							}),
							base.CreateSchemaProxy(&base.Schema{
								Type: []string{"integer"},
							}),
						},
					}),
				}),
			}),
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceStringAttribute{
					Name:                     "mode",
					ComputedOptionalRequired: schema.ComputedOptional,
				},
			},
		},
		"anyOf with nullable string branch - preserves branch string validators": {
			schemaProxy: base.CreateSchemaProxy(&base.Schema{
				Type: []string{"object"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"nullable_mode": base.CreateSchemaProxy(&base.Schema{
						AnyOf: []*base.SchemaProxy{
							base.CreateSchemaProxy(&base.Schema{
								Type: []string{"string"},
								Enum: []*yaml.Node{
									{Kind: yaml.ScalarNode, Value: "auto"},
								},
							}),
							base.CreateSchemaProxy(&base.Schema{
								Type: []string{"null"},
							}),
						},
					}),
				}),
			}),
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceStringAttribute{
					Name:                     "nullable_mode",
					ComputedOptionalRequired: schema.ComputedOptional,
					Validators: []schema.StringValidator{
						{
							Custom: &schema.CustomValidator{
								Imports: []code.Import{
									{
										Path: "github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator",
									},
								},
								SchemaDefinition: "stringvalidator.OneOf(\n\"auto\",\n)",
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

			schema, err := oas.BuildSchema(testCase.schemaProxy, oas.SchemaOpts{}, oas.GlobalSchemaOpts{})
			if err != nil {
				t.Fatalf("unexpected error: %s", err)
			}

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

func TestBuildSchema_NullableStringableUnion(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		schemaProxy        *base.SchemaProxy
		expectedAttributes attrmapper.ResourceAttributes
	}{
		"outer anyOf [null, anyOf(string, integer)] with sibling pattern, lengths, and enum": {
			schemaProxy: base.CreateSchemaProxy(&base.Schema{
				Type: []string{"object"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"val": base.CreateSchemaProxy(&base.Schema{
						Pattern:   "^[a-z]+$",
						MinLength: new(int64(2)),
						MaxLength: new(int64(5)),
						Enum: []*yaml.Node{
							{Kind: yaml.ScalarNode, Value: "ab"},
							{Kind: yaml.ScalarNode, Value: "42"},
							{Kind: yaml.ScalarNode, Tag: "!!null", Value: "null"},
						},
						AnyOf: []*base.SchemaProxy{
							base.CreateSchemaProxy(&base.Schema{
								Type: []string{"null"},
							}),
							base.CreateSchemaProxy(&base.Schema{
								AnyOf: []*base.SchemaProxy{
									base.CreateSchemaProxy(&base.Schema{Type: []string{"string"}}),
									base.CreateSchemaProxy(&base.Schema{Type: []string{"integer"}}),
								},
							}),
						},
					}),
				}),
			}),
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceStringAttribute{
					Name:                     "val",
					ComputedOptionalRequired: schema.ComputedOptional,
					Validators: []schema.StringValidator{
						{
							Custom: &schema.CustomValidator{
								Imports: []code.Import{
									{Path: "github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"},
								},
								SchemaDefinition: "stringvalidator.OneOf(\n\"ab\",\n\"42\",\n)",
							},
						},
					},
				},
			},
		},
		"outer anyOf [anyOf(string, integer), null] with sibling pattern": {
			schemaProxy: base.CreateSchemaProxy(&base.Schema{
				Type: []string{"object"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"val": base.CreateSchemaProxy(&base.Schema{
						Pattern: "^[a-z]+$",
						AnyOf: []*base.SchemaProxy{
							base.CreateSchemaProxy(&base.Schema{
								AnyOf: []*base.SchemaProxy{
									base.CreateSchemaProxy(&base.Schema{Type: []string{"string"}}),
									base.CreateSchemaProxy(&base.Schema{Type: []string{"integer"}}),
								},
							}),
							base.CreateSchemaProxy(&base.Schema{
								Type: []string{"null"},
							}),
						},
					}),
				}),
			}),
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceStringAttribute{
					Name:                     "val",
					ComputedOptionalRequired: schema.ComputedOptional,
				},
			},
		},
		"outer oneOf [null, {type: [string, integer]}] with sibling pattern": {
			schemaProxy: base.CreateSchemaProxy(&base.Schema{
				Type: []string{"object"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"val": base.CreateSchemaProxy(&base.Schema{
						Pattern: "^[a-z]+$",
						OneOf: []*base.SchemaProxy{
							base.CreateSchemaProxy(&base.Schema{
								Type: []string{"null"},
							}),
							base.CreateSchemaProxy(&base.Schema{
								Type: []string{"string", "integer"},
							}),
						},
					}),
				}),
			}),
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceStringAttribute{
					Name:                     "val",
					ComputedOptionalRequired: schema.ComputedOptional,
				},
			},
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			built, err := oas.BuildSchema(testCase.schemaProxy, oas.SchemaOpts{}, oas.GlobalSchemaOpts{})
			if err != nil {
				t.Fatalf("unexpected error: %s", err)
			}

			attributes, err := built.BuildResourceAttributes()
			if err != nil {
				t.Fatalf("unexpected error: %s", err)
			}

			if diff := cmp.Diff(attributes, testCase.expectedAttributes); diff != "" {
				t.Errorf("unexpected difference: %s", diff)
			}
		})
	}
}

func TestBuildSchema_ComposeProxiesStringableUnion(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		schemaProxy        *base.SchemaProxy
		expectedAttributes attrmapper.ResourceAttributes
	}{
		"allOf array with stringable union items and sibling pattern and minLength": {
			schemaProxy: base.CreateSchemaProxy(&base.Schema{
				Type: []string{"object"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"values": base.CreateSchemaProxy(&base.Schema{
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Pattern:   "^[a-z]+$",
								MinLength: new(int64(2)),
							}),
						},
						AllOf: []*base.SchemaProxy{
							base.CreateSchemaProxy(&base.Schema{
								Type: []string{"array"},
								Items: &base.DynamicValue[*base.SchemaProxy, bool]{
									A: base.CreateSchemaProxy(&base.Schema{
										AnyOf: []*base.SchemaProxy{
											base.CreateSchemaProxy(&base.Schema{Type: []string{"string"}}),
											base.CreateSchemaProxy(&base.Schema{Type: []string{"integer"}}),
										},
									}),
								},
							}),
						},
					}),
				}),
			}),
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceListAttribute{
					Name:                     "values",
					ComputedOptionalRequired: schema.ComputedOptional,
					ElementType: schema.ElementType{
						String: &schema.StringType{},
					},
				},
			},
		},
		"allOf array with stringable union items and sibling enum plus pattern": {
			schemaProxy: base.CreateSchemaProxy(&base.Schema{
				Type: []string{"object"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"values": base.CreateSchemaProxy(&base.Schema{
						Items: &base.DynamicValue[*base.SchemaProxy, bool]{
							A: base.CreateSchemaProxy(&base.Schema{
								Pattern: "^[a-z]+$",
								Enum: []*yaml.Node{
									{Kind: yaml.ScalarNode, Value: "ab"},
									{Kind: yaml.ScalarNode, Value: "42"},
								},
							}),
						},
						AllOf: []*base.SchemaProxy{
							base.CreateSchemaProxy(&base.Schema{
								Type: []string{"array"},
								Items: &base.DynamicValue[*base.SchemaProxy, bool]{
									A: base.CreateSchemaProxy(&base.Schema{
										AnyOf: []*base.SchemaProxy{
											base.CreateSchemaProxy(&base.Schema{Type: []string{"string"}}),
											base.CreateSchemaProxy(&base.Schema{Type: []string{"integer"}}),
										},
									}),
								},
							}),
						},
					}),
				}),
			}),
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceListAttribute{
					Name:                     "values",
					ComputedOptionalRequired: schema.ComputedOptional,
					ElementType: schema.ElementType{
						String: &schema.StringType{},
					},
					Validators: []schema.ListValidator{
						{
							Custom: &schema.CustomValidator{
								Imports: []code.Import{
									{Path: "github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"},
									{Path: "github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"},
								},
								SchemaDefinition: "listvalidator.ValueStringsAre(\nstringvalidator.OneOf(\n\"ab\",\n\"42\",\n),\n)",
							},
						},
					},
				},
			},
		},
		"allOf object with colliding stringable union property and sibling pattern": {
			schemaProxy: base.CreateSchemaProxy(&base.Schema{
				Type: []string{"object"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"val": base.CreateSchemaProxy(&base.Schema{
						Pattern: "^[a-z]+$",
					}),
				}),
				AllOf: []*base.SchemaProxy{
					base.CreateSchemaProxy(&base.Schema{
						Type: []string{"object"},
						Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
							"val": base.CreateSchemaProxy(&base.Schema{
								AnyOf: []*base.SchemaProxy{
									base.CreateSchemaProxy(&base.Schema{Type: []string{"string"}}),
									base.CreateSchemaProxy(&base.Schema{Type: []string{"integer"}}),
								},
							}),
						}),
					}),
				},
			}),
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceStringAttribute{
					Name:                     "val",
					ComputedOptionalRequired: schema.ComputedOptional,
				},
			},
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			built, err := oas.BuildSchema(testCase.schemaProxy, oas.SchemaOpts{}, oas.GlobalSchemaOpts{})
			if err != nil {
				t.Fatalf("unexpected error: %s", err)
			}

			attributes, err := built.BuildResourceAttributes()
			if err != nil {
				t.Fatalf("unexpected error: %s", err)
			}

			if diff := cmp.Diff(attributes, testCase.expectedAttributes); diff != "" {
				t.Errorf("unexpected difference: %s", diff)
			}
		})
	}
}

func TestBuildSchema_Errors(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		schemaProxy      *base.SchemaProxy
		expectedErrRegex string
	}{
		"no type or schema composition": {
			schemaProxy: base.CreateSchemaProxy(&base.Schema{
				Type: []string{},
			}),
			expectedErrRegex: `no 'type' array or supported allOf, oneOf, anyOf constraint - attribute cannot be created`,
		},
		"unsupported multi-type array": {
			schemaProxy: base.CreateSchemaProxy(&base.Schema{
				Type: []string{"string", "object"},
			}),
			expectedErrRegex: `\[string object\] - unsupported multi-type, attribute cannot be created`,
		},
		"unsupported multi-type oneOf": {
			schemaProxy: base.CreateSchemaProxy(&base.Schema{
				OneOf: []*base.SchemaProxy{
					base.CreateSchemaProxy(&base.Schema{
						Type: []string{"string"},
					}),
					base.CreateSchemaProxy(&base.Schema{
						Type: []string{"object"},
					}),
				},
			}),
			expectedErrRegex: `\[string object\] - unsupported multi-type, attribute cannot be created`,
		},
		"unsupported multi-type anyOf": {
			schemaProxy: base.CreateSchemaProxy(&base.Schema{
				OneOf: []*base.SchemaProxy{
					base.CreateSchemaProxy(&base.Schema{
						Type: []string{"object"},
					}),
					base.CreateSchemaProxy(&base.Schema{
						Type: []string{"string"},
					}),
				},
			}),
			expectedErrRegex: `\[object string\] - unsupported multi-type, attribute cannot be created`,
		},
		"too many allOf": {
			schemaProxy: base.CreateSchemaProxy(&base.Schema{
				AllOf: []*base.SchemaProxy{
					base.CreateSchemaProxy(&base.Schema{
						Type: []string{"null"},
					}),
					base.CreateSchemaProxy(&base.Schema{
						Type: []string{"string"},
					}),
				},
			}),
			expectedErrRegex: `found 2 allOf subschema\(s\), schema composition is currently not supported`,
		},
		"too many anyOf": {
			schemaProxy: base.CreateSchemaProxy(&base.Schema{
				AnyOf: []*base.SchemaProxy{
					base.CreateSchemaProxy(&base.Schema{
						Type: []string{"null"},
					}),
					base.CreateSchemaProxy(&base.Schema{
						Type: []string{"string"},
					}),
					base.CreateSchemaProxy(&base.Schema{
						Type: []string{"integer"},
					}),
				},
			}),
			expectedErrRegex: `found 3 anyOf subschema\(s\), schema composition is currently not supported`,
		},
		"too many oneOf": {
			schemaProxy: base.CreateSchemaProxy(&base.Schema{
				OneOf: []*base.SchemaProxy{
					base.CreateSchemaProxy(&base.Schema{
						Type: []string{"null"},
					}),
					base.CreateSchemaProxy(&base.Schema{
						Type: []string{"string"},
					}),
					base.CreateSchemaProxy(&base.Schema{
						Type: []string{"integer"},
					}),
					base.CreateSchemaProxy(&base.Schema{
						Type: []string{"number"},
					}),
				},
			}),
			expectedErrRegex: `found 4 oneOf subschema\(s\), schema composition is currently not supported`,
		},
	}

	for name, testCase := range testCases {

		errRegex := regexp.MustCompile(testCase.expectedErrRegex)

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, err := oas.BuildSchema(testCase.schemaProxy, oas.SchemaOpts{}, oas.GlobalSchemaOpts{})
			if err == nil {
				t.Fatalf("Expected err to match %q, got nil", testCase.expectedErrRegex)
			}

			if !errRegex.Match([]byte(err.Error())) {
				t.Errorf("Expected error to match %q, got %q", testCase.expectedErrRegex, err.Error())
			}
		})
	}
}

func TestBuildSchema_EdgeCases(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		schemaProxy        *base.SchemaProxy
		expectedAttributes attrmapper.ResourceAttributes
	}{
		"no type with properties - defaults to object": {
			schemaProxy: base.CreateSchemaProxy(&base.Schema{
				Type:     []string{},
				Required: []string{"string", "object"},
				Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
					"string": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{"string"},
						Description: "hey there! I'm a string type, required.",
					}),
					"object": base.CreateSchemaProxy(&base.Schema{
						Type:        []string{},
						Required:    []string{"bool"},
						Description: "hey there! I'm an object type, required.",
						Properties: orderedmap.ToOrderedMap(map[string]*base.SchemaProxy{
							"bool": base.CreateSchemaProxy(&base.Schema{
								Type:        []string{"boolean"},
								Description: "hey there! I'm a bool type, required.",
							}),
						}),
					}),
				}),
			}),
			expectedAttributes: attrmapper.ResourceAttributes{
				&attrmapper.ResourceSingleNestedAttribute{
					Name: "object",
					Attributes: attrmapper.ResourceAttributes{
						&attrmapper.ResourceBoolAttribute{
							Name:                     "bool",
							ComputedOptionalRequired: schema.Required,
							Description:              new("hey there! I'm a bool type, required."),
						},
					},
					ComputedOptionalRequired: schema.Required,
					Description:              new("hey there! I'm an object type, required."),
				},
				&attrmapper.ResourceStringAttribute{
					Name:                     "string",
					ComputedOptionalRequired: schema.Required,
					Description:              new("hey there! I'm a string type, required."),
				},
			},
		},
	}

	for name, testCase := range testCases {

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			schema, err := oas.BuildSchema(testCase.schemaProxy, oas.SchemaOpts{}, oas.GlobalSchemaOpts{})
			if err != nil {
				t.Fatalf("unexpected error: %s", err)
			}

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
