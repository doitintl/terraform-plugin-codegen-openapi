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

func TestSetValidatorSizeAtLeast(t *testing.T) {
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
						Path: "github.com/hashicorp/terraform-plugin-framework-validators/setvalidator",
					},
				},
				SchemaDefinition: "setvalidator.SizeAtLeast(123)",
			},
		},
	}

	for name, testCase := range testCases {

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := frameworkvalidators.SetValidatorSizeAtLeast(testCase.min)

			if diff := cmp.Diff(got, testCase.expected); diff != "" {
				t.Errorf("unexpected difference: %s", diff)
			}
		})
	}
}

func TestSetValidatorSizeAtMost(t *testing.T) {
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
						Path: "github.com/hashicorp/terraform-plugin-framework-validators/setvalidator",
					},
				},
				SchemaDefinition: "setvalidator.SizeAtMost(123)",
			},
		},
	}

	for name, testCase := range testCases {

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := frameworkvalidators.SetValidatorSizeAtMost(testCase.max)

			if diff := cmp.Diff(got, testCase.expected); diff != "" {
				t.Errorf("unexpected difference: %s", diff)
			}
		})
	}
}

func TestSetValidatorSizeBetween(t *testing.T) {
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
						Path: "github.com/hashicorp/terraform-plugin-framework-validators/setvalidator",
					},
				},
				SchemaDefinition: "setvalidator.SizeBetween(123, 456)",
			},
		},
	}

	for name, testCase := range testCases {

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := frameworkvalidators.SetValidatorSizeBetween(testCase.min, testCase.max)

			if diff := cmp.Diff(got, testCase.expected); diff != "" {
				t.Errorf("unexpected difference: %s", diff)
			}
		})
	}
}

func TestSetValidatorValueAre(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		got      *schema.CustomValidator
		expected *schema.CustomValidator
	}{
		"nil": {
			got:      frameworkvalidators.SetValidatorValueStringsAre(),
			expected: nil,
		},
		"strings": {
			got: frameworkvalidators.SetValidatorValueStringsAre(
				frameworkvalidators.StringValidatorUTF8LengthAtLeast(2),
				frameworkvalidators.StringValidatorRegexMatches("^[a-z]+$", ""),
			),
			expected: &schema.CustomValidator{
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
				SchemaDefinition: "setvalidator.ValueStringsAre(\nstringvalidator.UTF8LengthAtLeast(2),\nstringvalidator.RegexMatches(regexp.MustCompile(\"^[a-z]+$\"), \"\"),\n)",
			},
		},
		"int64s": {
			got: frameworkvalidators.SetValidatorValueInt64sAre(
				frameworkvalidators.Int64ValidatorAtLeast(1),
			),
			expected: &schema.CustomValidator{
				Imports: []code.Import{
					{
						Path: "github.com/hashicorp/terraform-plugin-framework-validators/setvalidator",
					},
					{
						Path: "github.com/hashicorp/terraform-plugin-framework-validators/int64validator",
					},
				},
				SchemaDefinition: "setvalidator.ValueInt64sAre(\nint64validator.AtLeast(1),\n)",
			},
		},
		"float64s": {
			got: frameworkvalidators.SetValidatorValueFloat64sAre(
				frameworkvalidators.Float64ValidatorOneOf([]float64{1.25}),
			),
			expected: &schema.CustomValidator{
				Imports: []code.Import{
					{
						Path: "github.com/hashicorp/terraform-plugin-framework-validators/setvalidator",
					},
					{
						Path: "github.com/hashicorp/terraform-plugin-framework-validators/float64validator",
					},
				},
				SchemaDefinition: "setvalidator.ValueFloat64sAre(\nfloat64validator.OneOf(\n1.25,\n),\n)",
			},
		},
		"lists": {
			got: frameworkvalidators.SetValidatorValueListsAre(
				frameworkvalidators.ListValidatorUniqueValues(),
			),
			expected: &schema.CustomValidator{
				Imports: []code.Import{
					{
						Path: "github.com/hashicorp/terraform-plugin-framework-validators/setvalidator",
					},
					{
						Path: "github.com/hashicorp/terraform-plugin-framework-validators/listvalidator",
					},
				},
				SchemaDefinition: "setvalidator.ValueListsAre(\nlistvalidator.UniqueValues(),\n)",
			},
		},
		"sets deduplicates setvalidator import": {
			got: frameworkvalidators.SetValidatorValueSetsAre(
				frameworkvalidators.SetValidatorSizeAtMost(3),
			),
			expected: &schema.CustomValidator{
				Imports: []code.Import{
					{
						Path: "github.com/hashicorp/terraform-plugin-framework-validators/setvalidator",
					},
				},
				SchemaDefinition: "setvalidator.ValueSetsAre(\nsetvalidator.SizeAtMost(3),\n)",
			},
		},
		"maps": {
			got: frameworkvalidators.SetValidatorValueMapsAre(
				frameworkvalidators.MapValidatorSizeAtLeast(1),
			),
			expected: &schema.CustomValidator{
				Imports: []code.Import{
					{
						Path: "github.com/hashicorp/terraform-plugin-framework-validators/setvalidator",
					},
					{
						Path: "github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator",
					},
				},
				SchemaDefinition: "setvalidator.ValueMapsAre(\nmapvalidator.SizeAtLeast(1),\n)",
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
