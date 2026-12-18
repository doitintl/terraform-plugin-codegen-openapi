// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package cmd_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/doitintl/terraform-plugin-codegen-openapi/internal/cmd"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/cli"
)

func TestGenerate_ReferenceParameterDescription(t *testing.T) {
	t.Parallel()

	const config = `provider:
  name: example
data_sources:
  widgets:
    read: {path: /widgets, method: GET}
resources:
  widget:
    create: {path: /widgets, method: POST}
    read: {path: /widgets, method: GET}
`
	const openAPI = `
info: {title: Example, version: 1.0.0}
paths:
  /widgets:
    parameters:
      - $ref: '#/components/parameters/Region'
        description: Region for this path.
    get:
      parameters:
        - $ref: '#/components/parameters/Filter'
          description: Filter for this operation.
        - $ref: '#/components/parameters/Order'
        - name: limit
          in: query
          description: Maximum number of widgets.
          schema: {type: string}
      responses:
        '200':
          description: A widget.
          content:
            application/json:
              schema: {type: object, properties: {id: {type: string}}}
    post:
      requestBody:
        content:
          application/json:
            schema: {type: object, properties: {name: {type: string}}}
      responses:
        '201': {description: Created.}
components:
  parameters:
    Filter:
      name: filter
      in: query
      description: Generic filter.
      schema: {type: string}
    Region:
      name: region
      in: query
      description: Generic region.
      schema: {type: string}
    Order:
      name: order
      in: query
      description: Generic order.
      schema: {type: string}
`
	for _, tc := range []struct {
		version string
		filter  string
		region  string
	}{
		{version: "3.1.0", filter: "Filter for this operation.", region: "Region for this path."},
		{version: "3.0.3", filter: "Generic filter.", region: "Generic region."},
	} {
		t.Run(tc.version, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			configPath := filepath.Join(dir, "config.yaml")
			inputPath := filepath.Join(dir, "openapi.yaml")
			outputPath := filepath.Join(dir, "output.json")
			for name, content := range map[string]string{configPath: config, inputPath: "openapi: " + tc.version + openAPI} {
				if err := os.WriteFile(name, []byte(content), 0600); err != nil {
					t.Fatal(err)
				}
			}

			ui := cli.NewMockUi()
			generate := cmd.GenerateCommand{UI: ui}
			if result := generate.Run([]string{"--config", configPath, "--output", outputPath, inputPath}); result != 0 {
				t.Fatalf("generate failed: %s", ui.ErrorWriter.String())
			}
			result, err := os.ReadFile(outputPath)
			if err != nil {
				t.Fatal(err)
			}

			type entry struct {
				Schema struct {
					Attributes []struct {
						Name   string `json:"name"`
						String struct {
							Description string `json:"description"`
						} `json:"string"`
					} `json:"attributes"`
				} `json:"schema"`
			}
			var spec struct {
				DataSources []entry `json:"datasources"`
				Resources   []entry `json:"resources"`
			}
			if err := json.Unmarshal(result, &spec); err != nil {
				t.Fatal(err)
			}
			want := map[string]string{
				"filter": tc.filter,
				"region": tc.region,
				"order":  "Generic order.",
				"limit":  "Maximum number of widgets.",
			}
			for kind, entries := range map[string][]entry{"datasource": spec.DataSources, "resource": spec.Resources} {
				if len(entries) != 1 {
					t.Fatalf("%s count = %d, want 1", kind, len(entries))
				}
				got := map[string]string{}
				for _, attr := range entries[0].Schema.Attributes {
					if _, ok := want[attr.Name]; ok {
						got[attr.Name] = attr.String.Description
					}
				}
				if diff := cmp.Diff(want, got); diff != "" {
					t.Errorf("%s parameter descriptions (-want +got):\n%s", kind, diff)
				}
			}
		})
	}
}
