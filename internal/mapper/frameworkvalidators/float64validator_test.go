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

func TestFloat64ValidatorOneOf(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		values   []float64
		expected *schema.CustomValidator
	}{
		"nil": {
			values:   nil,
			expected: nil,
		},
		"empty": {
			values:   []float64{},
			expected: nil,
		},
		"one": {
			values: []float64{1.2},
			expected: &schema.CustomValidator{
				Imports: []code.Import{
					{
						Path: "github.com/hashicorp/terraform-plugin-framework-validators/float64validator",
					},
				},
				SchemaDefinition: "float64validator.OneOf(\n1.2,\n)",
			},
		},
		"multiple": {
			values: []float64{1.2, 2.3},
			expected: &schema.CustomValidator{
				Imports: []code.Import{
					{
						Path: "github.com/hashicorp/terraform-plugin-framework-validators/float64validator",
					},
				},
				SchemaDefinition: "float64validator.OneOf(\n1.2,\n2.3,\n)",
			},
		},
	}

	for name, testCase := range testCases {

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := frameworkvalidators.Float64ValidatorOneOf(testCase.values)

			if diff := cmp.Diff(got, testCase.expected); diff != "" {
				t.Errorf("unexpected difference: %s", diff)
			}
		})
	}
}

func TestFloat64ValidatorAtLeast(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		min      float64
		expected *schema.CustomValidator
	}{
		"test": {
			min: 0.5,
			expected: &schema.CustomValidator{
				Imports: []code.Import{
					{
						Path: "github.com/hashicorp/terraform-plugin-framework-validators/float64validator",
					},
				},
				SchemaDefinition: "float64validator.AtLeast(0.5)",
			},
		},
	}

	for name, testCase := range testCases {

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := frameworkvalidators.Float64ValidatorAtLeast(testCase.min)

			if diff := cmp.Diff(got, testCase.expected); diff != "" {
				t.Errorf("unexpected difference: %s", diff)
			}
		})
	}
}

func TestFloat64ValidatorAtMost(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		max      float64
		expected *schema.CustomValidator
	}{
		"test": {
			max: 9.5,
			expected: &schema.CustomValidator{
				Imports: []code.Import{
					{
						Path: "github.com/hashicorp/terraform-plugin-framework-validators/float64validator",
					},
				},
				SchemaDefinition: "float64validator.AtMost(9.5)",
			},
		},
	}

	for name, testCase := range testCases {

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := frameworkvalidators.Float64ValidatorAtMost(testCase.max)

			if diff := cmp.Diff(got, testCase.expected); diff != "" {
				t.Errorf("unexpected difference: %s", diff)
			}
		})
	}
}

func TestFloat64ValidatorBetween(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		min      float64
		max      float64
		expected *schema.CustomValidator
	}{
		"test": {
			min: 0.5,
			max: 9.5,
			expected: &schema.CustomValidator{
				Imports: []code.Import{
					{
						Path: "github.com/hashicorp/terraform-plugin-framework-validators/float64validator",
					},
				},
				SchemaDefinition: "float64validator.Between(0.5, 9.5)",
			},
		},
	}

	for name, testCase := range testCases {

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := frameworkvalidators.Float64ValidatorBetween(testCase.min, testCase.max)

			if diff := cmp.Diff(got, testCase.expected); diff != "" {
				t.Errorf("unexpected difference: %s", diff)
			}
		})
	}
}

func TestFloat64ValidatorNoneOf(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		values   []float64
		expected *schema.CustomValidator
	}{
		"nil": {
			values:   nil,
			expected: nil,
		},
		"empty": {
			values:   []float64{},
			expected: nil,
		},
		"one": {
			values: []float64{1.2},
			expected: &schema.CustomValidator{
				Imports: []code.Import{
					{
						Path: "github.com/hashicorp/terraform-plugin-framework-validators/float64validator",
					},
				},
				SchemaDefinition: "float64validator.NoneOf(\n1.2,\n)",
			},
		},
		"multiple": {
			values: []float64{1.2, 2.3},
			expected: &schema.CustomValidator{
				Imports: []code.Import{
					{
						Path: "github.com/hashicorp/terraform-plugin-framework-validators/float64validator",
					},
				},
				SchemaDefinition: "float64validator.NoneOf(\n1.2,\n2.3,\n)",
			},
		},
	}

	for name, testCase := range testCases {

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := frameworkvalidators.Float64ValidatorNoneOf(testCase.values)

			if diff := cmp.Diff(got, testCase.expected); diff != "" {
				t.Errorf("unexpected difference: %s", diff)
			}
		})
	}
}
