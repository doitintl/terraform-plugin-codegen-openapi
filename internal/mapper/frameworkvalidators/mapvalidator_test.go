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

func TestMapValidatorSizeAtLeast(t *testing.T) {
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
						Path: "github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator",
					},
				},
				SchemaDefinition: "mapvalidator.SizeAtLeast(123)",
			},
		},
	}

	for name, testCase := range testCases {

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := frameworkvalidators.MapValidatorSizeAtLeast(testCase.min)

			if diff := cmp.Diff(got, testCase.expected); diff != "" {
				t.Errorf("unexpected difference: %s", diff)
			}
		})
	}
}

func TestMapValidatorSizeAtMost(t *testing.T) {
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
						Path: "github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator",
					},
				},
				SchemaDefinition: "mapvalidator.SizeAtMost(123)",
			},
		},
	}

	for name, testCase := range testCases {

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := frameworkvalidators.MapValidatorSizeAtMost(testCase.max)

			if diff := cmp.Diff(got, testCase.expected); diff != "" {
				t.Errorf("unexpected difference: %s", diff)
			}
		})
	}
}

func TestMapValidatorSizeBetween(t *testing.T) {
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
						Path: "github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator",
					},
				},
				SchemaDefinition: "mapvalidator.SizeBetween(123, 456)",
			},
		},
	}

	for name, testCase := range testCases {

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := frameworkvalidators.MapValidatorSizeBetween(testCase.min, testCase.max)

			if diff := cmp.Diff(got, testCase.expected); diff != "" {
				t.Errorf("unexpected difference: %s", diff)
			}
		})
	}
}

func TestMapValidatorValueAre(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		got      *schema.CustomValidator
		expected *schema.CustomValidator
	}{
		"nil": {
			got:      frameworkvalidators.MapValidatorValueStringsAre(),
			expected: nil,
		},
		"strings": {
			got: frameworkvalidators.MapValidatorValueStringsAre(
				frameworkvalidators.StringValidatorOneOf([]string{"a", "b"}),
			),
			expected: &schema.CustomValidator{
				Imports: []code.Import{
					{
						Path: "github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator",
					},
					{
						Path: "github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator",
					},
				},
				SchemaDefinition: "mapvalidator.ValueStringsAre(\nstringvalidator.OneOf(\n\"a\",\n\"b\",\n),\n)",
			},
		},
		"int64s": {
			got: frameworkvalidators.MapValidatorValueInt64sAre(
				frameworkvalidators.Int64ValidatorBetween(1, 10),
			),
			expected: &schema.CustomValidator{
				Imports: []code.Import{
					{
						Path: "github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator",
					},
					{
						Path: "github.com/hashicorp/terraform-plugin-framework-validators/int64validator",
					},
				},
				SchemaDefinition: "mapvalidator.ValueInt64sAre(\nint64validator.Between(1, 10),\n)",
			},
		},
		"float64s": {
			got: frameworkvalidators.MapValidatorValueFloat64sAre(
				frameworkvalidators.Float64ValidatorOneOf([]float64{0.5}),
			),
			expected: &schema.CustomValidator{
				Imports: []code.Import{
					{
						Path: "github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator",
					},
					{
						Path: "github.com/hashicorp/terraform-plugin-framework-validators/float64validator",
					},
				},
				SchemaDefinition: "mapvalidator.ValueFloat64sAre(\nfloat64validator.OneOf(\n0.5,\n),\n)",
			},
		},
		"lists": {
			got: frameworkvalidators.MapValidatorValueListsAre(
				frameworkvalidators.ListValidatorSizeAtLeast(1),
			),
			expected: &schema.CustomValidator{
				Imports: []code.Import{
					{
						Path: "github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator",
					},
					{
						Path: "github.com/hashicorp/terraform-plugin-framework-validators/listvalidator",
					},
				},
				SchemaDefinition: "mapvalidator.ValueListsAre(\nlistvalidator.SizeAtLeast(1),\n)",
			},
		},
		"sets": {
			got: frameworkvalidators.MapValidatorValueSetsAre(
				frameworkvalidators.SetValidatorSizeAtLeast(1),
			),
			expected: &schema.CustomValidator{
				Imports: []code.Import{
					{
						Path: "github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator",
					},
					{
						Path: "github.com/hashicorp/terraform-plugin-framework-validators/setvalidator",
					},
				},
				SchemaDefinition: "mapvalidator.ValueSetsAre(\nsetvalidator.SizeAtLeast(1),\n)",
			},
		},
		"maps deduplicates mapvalidator import": {
			got: frameworkvalidators.MapValidatorValueMapsAre(
				frameworkvalidators.MapValidatorSizeAtMost(5),
			),
			expected: &schema.CustomValidator{
				Imports: []code.Import{
					{
						Path: "github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator",
					},
				},
				SchemaDefinition: "mapvalidator.ValueMapsAre(\nmapvalidator.SizeAtMost(5),\n)",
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
