// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package cmd_test

import (
	"os"
	"path"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/cli"

	"github.com/doitintl/terraform-plugin-codegen-openapi/internal/cmd"
	"github.com/doitintl/terraform-plugin-codegen-spec/spec"
)

func TestGenerate_WithConfig(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		oasSpecPath    string
		configPath     string
		goldenFilePath string
	}{
		"Write-only credentials": {
			oasSpecPath:    "testdata/writeonly/openapi_spec.yml",
			configPath:     "testdata/writeonly/generator_config.yml",
			goldenFilePath: "testdata/writeonly/provider_code_spec.json",
		},
		"GitHub v3 REST API": {
			oasSpecPath:    "testdata/github/openapi_spec.json",
			configPath:     "testdata/github/generator_config.yml",
			goldenFilePath: "testdata/github/provider_code_spec.json",
		},
		"Swagger Petstore - OpenAPI 3.0": {
			oasSpecPath:    "testdata/petstore3/openapi_spec.json",
			configPath:     "testdata/petstore3/generator_config.yml",
			goldenFilePath: "testdata/petstore3/provider_code_spec.json",
		},
		"Scaleway - Instance API": {
			oasSpecPath:    "testdata/scaleway/openapi_spec.yml",
			configPath:     "testdata/scaleway/generator_config.yml",
			goldenFilePath: "testdata/scaleway/provider_code_spec.json",
		},
		"EdgeCase API": {
			oasSpecPath:    "testdata/edgecase/openapi_spec.yml",
			configPath:     "testdata/edgecase/generator_config.yml",
			goldenFilePath: "testdata/edgecase/provider_code_spec.json",
		},
		"Kubernetes API": {
			oasSpecPath:    "testdata/kubernetes/openapi_spec.json",
			configPath:     "testdata/kubernetes/generator_config.yml",
			goldenFilePath: "testdata/kubernetes/provider_code_spec.json",
		},
	}
	for name, testCase := range testCases {

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			tempProviderSpecPath := path.Join(t.TempDir(), "provider_code_spec.json")

			mockUi := cli.NewMockUi()
			c := cmd.GenerateCommand{UI: mockUi}
			args := []string{
				"--config", testCase.configPath,
				"--output", tempProviderSpecPath,
				testCase.oasSpecPath,
			}

			exitCode := c.Run(args)
			if exitCode != 0 {
				t.Fatalf("unexpected error running generate cmd: %s", mockUi.ErrorWriter.String())
			}

			goldenFileBytes, err := os.ReadFile(testCase.goldenFilePath)
			if err != nil {
				t.Fatal(err)
			}

			tempProviderSpecBytes, err := os.ReadFile(tempProviderSpecPath)
			if err != nil {
				t.Fatal(err)
			}

			if _, err := spec.Parse(t.Context(), tempProviderSpecBytes); err != nil {
				t.Fatalf("invalid generated IR: %v", err)
			}
			if diff := cmp.Diff(tempProviderSpecBytes, goldenFileBytes); diff != "" {
				t.Errorf("unexpected difference: %s", diff)
			}
		})
	}
}

func TestGenerateWriteOnlyFailureLeavesOutputUntouched(t *testing.T) {
	t.Parallel()
	original, err := os.ReadFile("testdata/writeonly/openapi_spec.yml")
	if err != nil {
		t.Fatal(err)
	}
	for name, tc := range map[string]struct{ from, to string }{
		"mixed object":         {"key: {type: string, minLength: 1, format: password, writeOnly: true}", "key: {type: string}"},
		"normalized collision": {"providerId: {type: string}", "credentialsVersion: {type: integer}"},
		"write-only set":       {"providerId: {type: string}", "providerId: {type: array, format: set, writeOnly: true, items: {type: string}}"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			input, output := path.Join(dir, "input.yml"), path.Join(dir, "result.json")
			changed := strings.Replace(string(original), tc.from, tc.to, 1)
			if err := os.WriteFile(input, []byte(changed), 0600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(output, []byte("existing output"), 0600); err != nil {
				t.Fatal(err)
			}
			command := cmd.GenerateCommand{UI: cli.NewMockUi()}
			if command.Run([]string{"--config", "testdata/writeonly/generator_config.yml", "--output", output, input}) == 0 {
				t.Fatal("invalid mapping succeeded")
			}
			if data, err := os.ReadFile(output); err != nil || string(data) != "existing output" {
				t.Fatalf("output changed: %s, %v", data, err)
			}
		})
	}
}
