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

// Use real 3.1 references so libopenapi's handling of $ref siblings is exercised.
func TestWriteOnlyRequestCompositions(t *testing.T) {
	t.Parallel()
	const document = `openapi: 3.1.0
info: {title: Test, version: "1"}
paths:
  /connections:
    post:
      requestBody:
        content:
          application/json:
            schema: CREATE
      responses:
        "201": {description: Created}
  /connections/{id}:
    get:
      responses:
        "200": {description: Found}
    patch:
      requestBody:
        content:
          application/merge-patch+json:
            schema: PATCH
      responses:
        "200": {description: Updated}
components:
  schemas:
    Text: {type: string}
    Secret: {type: string, writeOnly: true}
    Patch: {type: object, properties: {token: {$ref: "#/components/schemas/Secret"}}}
`
	token := func(property string) string {
		return `{type: object, properties: {token: ` + property + `}}`
	}
	ref := func(siblings string) string {
		return token(`{$ref: "#/components/schemas/Text", ` + siblings + `}`)
	}
	plain := token(`{type: string}`)
	const patch = `{$ref: "#/components/schemas/Patch"}`
	const badRoot = `{allOf: [{type: object}, {type: object}]}`
	const badPatch = `{allOf: [{type: object}, ` + patch + `]}`
	const withBadField = `{type: object, properties: {bad: {allOf: [{type: string}, {type: string}]}, token: {type: string}}}`
	for name, tc := range map[string]struct {
		create, update string
		wantVersion    string // Empty means generation must fail without replacing the output.
	}{
		"unsupported PATCH property":                 {plain, token(`{oneOf: [{type: object}, {$ref: "#/components/schemas/Secret"}]}`), ""},
		"unsupported PATCH root":                     {plain, badPatch, ""},
		"unsupported create field with PATCH secret": {withBadField, patch, ""},
		"unsupported create root with PATCH secret":  {badRoot, patch, ""},
		"unsupported create root with create secret": {badPatch, plain, ""},
		"ref sibling allOf":                          {plain, ref(`allOf: [{type: string, writeOnly: true}]`), "0.2"},
		"ref sibling oneOf":                          {plain, ref(`oneOf: [{type: string, writeOnly: true}, {type: "null"}]`), "0.2"},
		"ref sibling anyOf":                          {plain, ref(`anyOf: [{type: "null"}, {type: string, writeOnly: true}]`), "0.2"},
		"unsupported ref sibling":                    {plain, ref(`allOf: [{type: string}, {type: string, writeOnly: true}]`), ""},
		"mixed ref compositions":                     {plain, ref(`allOf: [{type: string, writeOnly: true}], anyOf: [{type: string}, {type: "null"}]`), ""},
		"unsupported siblings of secret reference":   {plain, token(`{$ref: "#/components/schemas/Secret", allOf: [{type: string}, {type: string}]}`), ""},
		"ordinary unsupported PATCH":                 {plain, badRoot, "0.1"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			input, output := path.Join(dir, "input.yml"), path.Join(dir, "result.json")
			content := strings.NewReplacer("CREATE", tc.create, "PATCH", tc.update).Replace(document)
			if err := os.WriteFile(input, []byte(content), 0600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(output, []byte("existing output"), 0600); err != nil {
				t.Fatal(err)
			}
			command := cmd.GenerateCommand{UI: cli.NewMockUi()}
			code := command.Run([]string{"--config", "testdata/writeonly/generator_config.yml", "--output", output, input})
			data, err := os.ReadFile(output)
			if err != nil {
				t.Fatal(err)
			}
			if tc.wantVersion == "" {
				if code == 0 || string(data) != "existing output" {
					t.Errorf("expected failure and unchanged output, got exit %d and %s", code, data)
				}
				return
			}
			got, err := spec.Parse(t.Context(), data)
			if code != 0 || err != nil || got.Version != tc.wantVersion || len(got.Resources) != 1 {
				t.Fatalf("expected valid IR %s, got exit %d, %v, %s", tc.wantVersion, code, err, data)
			}
			attrs := got.Resources[0].Schema.Attributes
			if len(attrs) == 0 || attrs[0].Name != "token" || attrs[0].IsWriteOnly() != (tc.wantVersion == "0.2") {
				t.Fatalf("unexpected token mapping: %s", data)
			}
			if tc.wantVersion == "0.2" && (len(attrs) != 2 || attrs[1].Name != "token_version") {
				t.Errorf("missing version companion: %s", data)
			}
		})
	}
}
