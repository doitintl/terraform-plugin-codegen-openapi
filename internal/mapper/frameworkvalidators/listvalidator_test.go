// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package frameworkvalidators_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-codegen-spec/code"
	"github.com/hashicorp/terraform-plugin-codegen-spec/schema"

	"github.com/doitintl/terraform-plugin-codegen-openapi/internal/mapper/frameworkvalidators"
)

func TestListValidatorSizeAtLeast(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		min      int64
		expected *schema.CustomValidator
	}{
		"test": {
			min: 123,
			expected: &schema.CustomValidator{
				Imports: []code.Import{
					{
						Path: "github.com/hashicorp/terraform-plugin-framework-validators/listvalidator",
					},
				},
				SchemaDefinition: "listvalidator.SizeAtLeast(123)",
			},
		},
	}

	for name, testCase := range testCases {

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := frameworkvalidators.ListValidatorSizeAtLeast(testCase.min)

			if diff := cmp.Diff(got, testCase.expected); diff != "" {
				t.Errorf("unexpected difference: %s", diff)
			}
		})
	}
}

func TestListValidatorSizeAtMost(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		max      int64
		expected *schema.CustomValidator
	}{
		"test": {
			max: 123,
			expected: &schema.CustomValidator{
				Imports: []code.Import{
					{
						Path: "github.com/hashicorp/terraform-plugin-framework-validators/listvalidator",
					},
				},
				SchemaDefinition: "listvalidator.SizeAtMost(123)",
			},
		},
	}

	for name, testCase := range testCases {

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := frameworkvalidators.ListValidatorSizeAtMost(testCase.max)

			if diff := cmp.Diff(got, testCase.expected); diff != "" {
				t.Errorf("unexpected difference: %s", diff)
			}
		})
	}
}

func TestListValidatorSizeBetween(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		min      int64
		max      int64
		expected *schema.CustomValidator
	}{
		"test": {
			min: 123,
			max: 456,
			expected: &schema.CustomValidator{
				Imports: []code.Import{
					{
						Path: "github.com/hashicorp/terraform-plugin-framework-validators/listvalidator",
					},
				},
				SchemaDefinition: "listvalidator.SizeBetween(123, 456)",
			},
		},
	}

	for name, testCase := range testCases {

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := frameworkvalidators.ListValidatorSizeBetween(testCase.min, testCase.max)

			if diff := cmp.Diff(got, testCase.expected); diff != "" {
				t.Errorf("unexpected difference: %s", diff)
			}
		})
	}
}

func TestListValidatorUniqueValues(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		expected *schema.CustomValidator
	}{
		"test": {
			expected: &schema.CustomValidator{
				Imports: []code.Import{
					{
						Path: "github.com/hashicorp/terraform-plugin-framework-validators/listvalidator",
					},
				},
				SchemaDefinition: "listvalidator.UniqueValues()",
			},
		},
	}

	for name, testCase := range testCases {

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := frameworkvalidators.ListValidatorUniqueValues()

			if diff := cmp.Diff(got, testCase.expected); diff != "" {
				t.Errorf("unexpected difference: %s", diff)
			}
		})
	}
}

func TestListValidatorValueStringsAre(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		elementValidators []*schema.CustomValidator
		expected          *schema.CustomValidator
	}{
		"nil": {
			elementValidators: nil,
			expected:          nil,
		},
		"empty": {
			elementValidators: []*schema.CustomValidator{},
			expected:          nil,
		},
		"nil and empty entries only": {
			elementValidators: []*schema.CustomValidator{
				nil,
				{SchemaDefinition: ""},
			},
			expected: nil,
		},
		"single": {
			elementValidators: []*schema.CustomValidator{
				frameworkvalidators.StringValidatorOneOf([]string{"monday", "tuesday"}),
			},
			expected: &schema.CustomValidator{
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
		"multiple with transitive regexp import deduplication": {
			elementValidators: []*schema.CustomValidator{
				frameworkvalidators.StringValidatorUTF8LengthBetween(1, 10),
				frameworkvalidators.StringValidatorRegexMatches("^[a-z]+$", ""),
			},
			expected: &schema.CustomValidator{
				Imports: []code.Import{
					{
						Path: "github.com/hashicorp/terraform-plugin-framework-validators/listvalidator",
					},
					{
						Path: "github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator",
					},
					{
						Path: "regexp",
					},
				},
				SchemaDefinition: "listvalidator.ValueStringsAre(\nstringvalidator.UTF8LengthBetween(1, 10),\nstringvalidator.RegexMatches(regexp.MustCompile(\"^[a-z]+$\"), \"\"),\n)",
			},
		},
	}

	for name, testCase := range testCases {

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := frameworkvalidators.ListValidatorValueStringsAre(testCase.elementValidators...)

			if diff := cmp.Diff(got, testCase.expected); diff != "" {
				t.Errorf("unexpected difference: %s", diff)
			}
		})
	}
}

func TestListValidatorValueInt64sAre(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		elementValidators []*schema.CustomValidator
		expected          *schema.CustomValidator
	}{
		"single": {
			elementValidators: []*schema.CustomValidator{
				frameworkvalidators.Int64ValidatorOneOf([]int64{1, 2}),
			},
			expected: &schema.CustomValidator{
				Imports: []code.Import{
					{
						Path: "github.com/hashicorp/terraform-plugin-framework-validators/listvalidator",
					},
					{
						Path: "github.com/hashicorp/terraform-plugin-framework-validators/int64validator",
					},
				},
				SchemaDefinition: "listvalidator.ValueInt64sAre(\nint64validator.OneOf(\n1,\n2,\n),\n)",
			},
		},
	}

	for name, testCase := range testCases {

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := frameworkvalidators.ListValidatorValueInt64sAre(testCase.elementValidators...)

			if diff := cmp.Diff(got, testCase.expected); diff != "" {
				t.Errorf("unexpected difference: %s", diff)
			}
		})
	}
}

func TestListValidatorValueFloat64sAre(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		elementValidators []*schema.CustomValidator
		expected          *schema.CustomValidator
	}{
		"single": {
			elementValidators: []*schema.CustomValidator{
				frameworkvalidators.Float64ValidatorOneOf([]float64{1.5, 2.5}),
			},
			expected: &schema.CustomValidator{
				Imports: []code.Import{
					{
						Path: "github.com/hashicorp/terraform-plugin-framework-validators/listvalidator",
					},
					{
						Path: "github.com/hashicorp/terraform-plugin-framework-validators/float64validator",
					},
				},
				SchemaDefinition: "listvalidator.ValueFloat64sAre(\nfloat64validator.OneOf(\n1.5,\n2.5,\n),\n)",
			},
		},
	}

	for name, testCase := range testCases {

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := frameworkvalidators.ListValidatorValueFloat64sAre(testCase.elementValidators...)

			if diff := cmp.Diff(got, testCase.expected); diff != "" {
				t.Errorf("unexpected difference: %s", diff)
			}
		})
	}
}

func TestListValidatorValueCollectionsAre(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		got      *schema.CustomValidator
		expected *schema.CustomValidator
	}{
		"nested list deduplicates listvalidator import": {
			got: frameworkvalidators.ListValidatorValueListsAre(
				frameworkvalidators.ListValidatorValueStringsAre(
					frameworkvalidators.StringValidatorOneOf([]string{"a", "b"}),
				),
			),
			expected: &schema.CustomValidator{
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
		"nested set": {
			got: frameworkvalidators.ListValidatorValueSetsAre(
				frameworkvalidators.SetValidatorSizeAtLeast(1),
			),
			expected: &schema.CustomValidator{
				Imports: []code.Import{
					{
						Path: "github.com/hashicorp/terraform-plugin-framework-validators/listvalidator",
					},
					{
						Path: "github.com/hashicorp/terraform-plugin-framework-validators/setvalidator",
					},
				},
				SchemaDefinition: "listvalidator.ValueSetsAre(\nsetvalidator.SizeAtLeast(1),\n)",
			},
		},
		"nested map": {
			got: frameworkvalidators.ListValidatorValueMapsAre(
				frameworkvalidators.MapValidatorSizeAtLeast(1),
			),
			expected: &schema.CustomValidator{
				Imports: []code.Import{
					{
						Path: "github.com/hashicorp/terraform-plugin-framework-validators/listvalidator",
					},
					{
						Path: "github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator",
					},
				},
				SchemaDefinition: "listvalidator.ValueMapsAre(\nmapvalidator.SizeAtLeast(1),\n)",
			},
		},
	}

	for name, testCase := range testCases {

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if diff := cmp.Diff(testCase.got, testCase.expected); diff != "" {
				t.Errorf("unexpected difference: %s", diff)
			}
		})
	}
}
